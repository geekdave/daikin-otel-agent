package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestOfflineRead(t *testing.T) {
	s, e := read("../../testdata/heat.json")
	if e != nil {
		t.Fatal(e)
	}
	if len(s.Parsed) == 0 {
		t.Fatal("empty schema")
	}
	if _, e := read("missing-file"); e == nil {
		t.Fatal("missing input accepted")
	}
	p := filepath.Join(t.TempDir(), "bad.json")
	if e = os.WriteFile(p, []byte(`{"message":"offline"}`), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e := read(p); e == nil {
		t.Fatal("error payload accepted")
	}
	b, e := json.Marshal(schemaOf(s.Parsed))
	if e != nil {
		t.Fatal(e)
	}
	if string(b) == "{}" {
		t.Fatal("empty schema")
	}
}
func TestSchemaRedactsValues(t *testing.T) {
	s := schemaOf(map[string]any{"password": "secret", "serial": "private", "tempIndoor": json.Number("19")})
	if s["password"] != "string" || s["serial"] != "string" || s["tempIndoor"] != "json.Number" {
		t.Fatalf("unexpected schema %v", s)
	}
}
