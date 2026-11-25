// daikin-inspect prints a value-redacted API schema or compares it to a baseline.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"sort"
	"time"

	"github.com/geekdave/daikin-otel-agent/internal/config"
	"github.com/geekdave/daikin-otel-agent/internal/model"
	"github.com/geekdave/daikin-otel-agent/internal/poller"
)

func main() {
	input := flag.String("input", "", "offline deviceData JSON; omitted fetches once")
	baseline := flag.String("baseline", "", "previous redacted schema JSON")
	flag.Parse()
	r, e := read(*input)
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
	schema := schemaOf(r.Parsed)
	if *baseline != "" {
		b, e := os.ReadFile(*baseline)
		if e != nil {
			fail(e)
		}
		old := map[string]string{}
		if e = json.Unmarshal(b, &old); e != nil {
			fail(e)
		}
		changes := []string{}
		for k, v := range schema {
			if old[k] != v {
				changes = append(changes, k+": "+old[k]+" -> "+v)
			}
		}
		for k := range old {
			if _, ok := schema[k]; !ok {
				changes = append(changes, k+": removed")
			}
		}
		sort.Strings(changes)
		for _, v := range changes {
			fmt.Println(v)
		}
		return
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if e = enc.Encode(schema); e != nil {
		fail(e)
	}
}
func fail(e error) { fmt.Fprintln(os.Stderr, e); os.Exit(1) }
func read(path string) (model.RawSnapshot, error) {
	if path != "" {
		b, e := os.ReadFile(path)
		if e != nil {
			return model.RawSnapshot{}, e
		}
		return poller.DecodeRawSnapshot(b)
	}
	cfg, e := config.Load()
	if e != nil {
		return model.RawSnapshot{}, e
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	token := poller.NewTokenSource(cfg.AuthBaseURL, cfg.Email, cfg.Password, cfg.RefreshToken, cfg.AuthToken, 20*time.Second)
	return poller.NewClient(cfg.BaseURL, cfg.DeviceID, token, 20*time.Second).FetchSnapshot(ctx)
}

func schemaOf(p map[string]any) map[string]string {
	s := map[string]string{}
	for k, v := range p {
		s[k] = fmt.Sprintf("%T", v)
	}
	return s
}
