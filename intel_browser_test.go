package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Exercise the real HTTP handlers with Chrome on an ephemeral loopback port
// without interrupting a desktop workspace already in use.
func TestIntelBrowser(t *testing.T) {
	if os.Getenv("WOLF_BROWSER_TEST") != "1" {
		t.Skip("requires Chrome and Node")
	}
	l := testIntel(t)
	b, e := os.ReadFile("examples/tutorial.json")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = l.db.Exec("INSERT INTO revisions(id,rev,actor,doc) VALUES('training',1,'local',?)", string(b)); e != nil {
		t.Fatal(e)
	}
	l.auth.desktop = strings.Repeat("c", 48)
	h := l.handler()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != r.Context().Value(http.LocalAddrContextKey).(interface{ String() string }).String() {
			http.Error(w, "invalid host", 403)
			return
		}
		if r.Header.Get("Origin") == "http://"+r.Host {
			r.Header.Set("Origin", "http://127.0.0.1:8787")
		}
		r.Host = "127.0.0.1:8787"
		h.ServeHTTP(w, r)
	}))
	defer srv.Close()
	addr, _ := url.Parse(srv.URL)
	for _, script := range []string{"test-inference.cjs", "test-intel.cjs", "test-live.cjs", "test-article.cjs", "test-automation.cjs"} {
		if script == "test-article.cjs" {
			fixtureArticle(t, l, "")
		}
		if script == "test-automation.cjs" {
			if e = l.finishFeed(0, "google", "test", []intelDoc{autoExample("dual-incident", actorCases), autoExample("unattributed", "A hospital was targeted by ransomware.")}); e != nil {
				t.Fatal(e)
			}
		}
		cmd := exec.CommandContext(t.Context(), "node", filepath.Join("docs", "mock-src", script))
		cmd.Env = append(os.Environ(), "WOLF_TEST_PORT="+addr.Port(), "WOLF_DB="+l.path)
		if out, e := cmd.CombinedOutput(); e != nil {
			t.Fatalf("%s: %v\n%s", script, e, out)
		} else {
			t.Log(string(out))
		}
	}
}
