package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// A site can repeat the key in its own reason; cardtry must not print it.
func TestSiteReasonHidesTheKey(t *testing.T) {
	const key = "s3cret-key"
	if addr := os.Getenv("CARDTRY_TEST_DIR"); addr != "" {
		srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte(`{"error":"key ` + r.Header.Get("Authorization") + ` is not valid"}`))
		}))
		client.Transport = srv.Client().Transport
		os.Chdir(addr)
		os.WriteFile("indexers/x/card.json", []byte(`{"format":2,"id":"x","name":"X","about":"x","languages":["en"],"kinds":["music"],"private":true,"addresses":["`+srv.URL+`"],"sign_in":{"type":"key"},"pacing":{"gap_ms":500,"per_hour":1,"timeout_ms":5000},"maintainers":["t"],"search":{"path":"/a?q={text}","headers":{"Authorization":"{key}"}},"reader":{"type":"json","items":"r","error_from":"error","fields":{"title":"t","link":"u"}}}`), 0o644)
		os.Args = []string{"cardtry", "-q", "a", "indexers/x"}
		main()
		return
	}
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "indexers", "x"), 0o755)
	os.MkdirAll(filepath.Join(dir, ".github", "worker"), 0o755)
	os.WriteFile(filepath.Join(dir, ".github", "worker", "builtin.json"), []byte(`[]`), 0o644)
	cmd := exec.Command(os.Args[0], "-test.run=^TestSiteReasonHidesTheKey$")
	cmd.Env = append(os.Environ(), "CARDTRY_TEST_DIR="+dir, "HOLYARRS_CARD_SECRET="+key)
	out, _ := cmd.CombinedOutput()
	if !strings.Contains(string(out), "the site says: key ••• is not valid") || strings.Contains(string(out), key) {
		t.Fatalf("got %s", out)
	}
}
