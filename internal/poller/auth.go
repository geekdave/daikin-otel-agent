package poller

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
)

const tokenExpirySkew = 60 * time.Second

// TokenSource provides access tokens for API requests.
type TokenSource interface {
	AccessToken(ctx context.Context) (string, error)
}

// StaticTokenSource always returns the same access token.
type StaticTokenSource struct {
	Token string
}

// AccessToken returns the configured static token.
func (s StaticTokenSource) AccessToken(_ context.Context) (string, error) {
	if strings.TrimSpace(s.Token) == "" {
		return "", errors.New("access token is empty")
	}
	return s.Token, nil
}

// TokenManager handles login + refresh flows for Skyport.
type TokenManager struct {
	authBaseURL string
	email       string
	password    string
	refresh     string

	httpClient *http.Client
	mu         sync.Mutex
	token      Token
}

// Token represents an access token with expiry metadata.
type Token struct {
	AccessToken  string
	RefreshToken string
	TokenType    string
	ExpiresAt    time.Time
}

// NewTokenManager constructs a manager for Skyport auth flows.
func NewTokenManager(authBaseURL, email, password, refreshToken string, timeout time.Duration) *TokenManager {
	return &TokenManager{
		authBaseURL: strings.TrimRight(authBaseURL, "/"),
		email:       strings.TrimSpace(email),
		password:    password,
		refresh:     strings.TrimSpace(refreshToken),
		httpClient:  newHTTPClient(timeout),
	}
}

// AccessToken returns a valid access token, refreshing or logging in as needed.
func (m *TokenManager) AccessToken(ctx context.Context) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	now := time.Now()
	if m.token.AccessToken != "" && now.Add(tokenExpirySkew).Before(m.token.ExpiresAt) {
		return m.token.AccessToken, nil
	}

	if m.refresh != "" {
		log.Printf("auth: refreshing access token")
		if err := m.refreshToken(ctx); err == nil {
			return m.token.AccessToken, nil
		}
		log.Printf("auth: refresh failed; falling back to login")
	}

	if m.email == "" || m.password == "" {
		return "", errors.New("no valid access token; set email/password or refresh token")
	}

	log.Printf("auth: logging in with email/password")
	if err := m.login(ctx); err != nil {
		return "", err
	}
	return m.token.AccessToken, nil
}

func (m *TokenManager) login(ctx context.Context) error {
	payload := map[string]string{
		"email":    m.email,
		"password": m.password,
	}

	resp, err := m.doJSON(ctx, m.authBaseURL+"/users/auth/login", payload)
	if err != nil {
		return fmt.Errorf("login failed: %w", err)
	}

	log.Printf("auth: login succeeded, access token expires at %s", resp.ExpiresAt.Format(time.RFC3339))
	m.token = resp
	if resp.RefreshToken != "" {
		m.refresh = resp.RefreshToken
	}
	return nil
}

func (m *TokenManager) refreshToken(ctx context.Context) error {
	if m.email == "" {
		return errors.New("refresh requires email")
	}

	payload := map[string]string{
		"email":        m.email,
		"refreshToken": m.refresh,
	}

	resp, err := m.doJSON(ctx, m.authBaseURL+"/users/auth/token", payload)
	if err != nil {
		return fmt.Errorf("refresh failed: %w", err)
	}

	log.Printf("auth: refresh succeeded, access token expires at %s", resp.ExpiresAt.Format(time.RFC3339))
	m.token = resp
	if resp.RefreshToken != "" {
		m.refresh = resp.RefreshToken
	}
	return nil
}

func (m *TokenManager) doJSON(ctx context.Context, url string, payload map[string]string) (Token, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return Token{}, fmt.Errorf("encode auth payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return Token{}, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")

	resp, err := m.httpClient.Do(req)
	if err != nil {
		return Token{}, fmt.Errorf("http request: %w", transportError(err))
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return Token{}, &HTTPError{Status: resp.StatusCode, RetryAfter: parseRetryAfter(resp.Header.Get("Retry-After"), time.Now())}
	}

	var parsed struct {
		AccessToken          string `json:"accessToken"`
		AccessTokenExpiresIn int    `json:"accessTokenExpiresIn"`
		RefreshToken         string `json:"refreshToken"`
		TokenType            string `json:"tokenType"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&parsed); err != nil {
		return Token{}, fmt.Errorf("decode auth response: %w", err)
	}

	if parsed.AccessToken == "" || parsed.AccessTokenExpiresIn <= 0 {
		return Token{}, errors.New("auth response missing access token")
	}

	expiresAt := time.Now().Add(time.Duration(parsed.AccessTokenExpiresIn) * time.Second)
	return Token{
		AccessToken:  parsed.AccessToken,
		RefreshToken: parsed.RefreshToken,
		TokenType:    parsed.TokenType,
		ExpiresAt:    expiresAt,
	}, nil
}

// Invalidate clears only the token that was rejected by the API.
func (m *TokenManager) Invalidate(rejected string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.token.AccessToken == rejected {
		m.token = Token{}
	}
}

// NewTokenSource gives an explicit static token precedence over ambient credentials.
func NewTokenSource(base, email, password, refresh, token string, timeout time.Duration) TokenSource {
	if token != "" {
		return StaticTokenSource{Token: token}
	}
	return NewTokenManager(base, email, password, refresh, timeout)
}
