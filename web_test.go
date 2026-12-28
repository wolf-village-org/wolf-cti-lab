package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDesktop(t *testing.T) {
	t.Setenv("WOLF_DESKTOP", "1")
	t.Setenv("GITHUB_CLIENT_ID", "")
	t.Setenv("WOLF_ORIGIN", "")
	t.Setenv("WOLF_TOKEN", strings.Repeat("b", 40))
	a, err := newAuth()
	if err != nil {
		t.Fatal(err)
	}
	l, err := open(filepath.Join(t.TempDir(), "web.db"), a)
	if err != nil {
		t.Fatal(err)
	}
	defer l.close()
	h := l.handler()
	var session *http.Cookie
	do := func(method, path string, body []byte, changes ...func(*http.Request)) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "http://127.0.0.1:8787"+path, bytes.NewReader(body))
		r.RemoteAddr = "127.0.0.1:23456"
		if session != nil {
			r.AddCookie(session)
		}
		for _, f := range changes {
			f(r)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	if w := do("GET", "/api/v1/workspace", nil); w.Code != 401 {
		t.Fatal("anonymous API")
	}
	home := do("GET", "/", nil)
	if home.Code != 200 || !bytes.Contains(home.Body.Bytes(), []byte("WOLF CTI Lab")) || strings.Contains(home.Body.String(), a.local) {
		t.Fatal("invalid desktop page")
	}
	session = home.Result().Cookies()[0]
	if !session.HttpOnly || session.SameSite != http.SameSiteStrictMode || session.Value == a.local {
		t.Fatal("invalid local cookie")
	}
	for _, change := range []func(*http.Request){
		func(r *http.Request) { r.Host = "other.example" },
		func(r *http.Request) { r.RemoteAddr = "192.0.2.1:4444" },
		func(r *http.Request) { r.Header.Set("CF-Connecting-IP", "192.0.2.1") },
		func(r *http.Request) { r.Header.Set("X-Forwarded-For", "192.0.2.1") },
		func(r *http.Request) { r.Header.Set("Origin", "https://other.example") },
		func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "cross-site") },
	} {
		for _, path := range []string{"/", "/api/v1/workspace"} {
			if w := do("GET", path, nil, change); w.Code != 403 {
				t.Fatalf("unexpected status %s %d", path, w.Code)
			}
		}
	}
	b, err := os.ReadFile("examples/tutorial.json")
	if err != nil {
		t.Fatal(err)
	}
	if w := do("PUT", "/api/v1/cases/training", b); w.Code != 403 {
		t.Fatal("accepted missing marker")
	}
	if w := do("PUT", "/api/v1/cases/training", b, func(r *http.Request) {
		r.Header.Set("X-Wolf", "1")
		r.Header.Set("If-Match", `"0"`)
	}); w.Code != 200 {
		t.Fatal(w.Body.String())
	}
	w := do("GET", "/api/v1/workspace", nil)
	var data struct {
		Cases []struct {
			Doc Case
			Rev int
		}
		Me user
	}
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &data) != nil || data.Me.ID != "local" || len(data.Cases) != 1 || data.Cases[0].Rev != 1 || len(data.Cases[0].Doc.Events) != 2 {
		t.Fatal("workspace")
	}
	t.Setenv("WOLF_ORIGIN", "https://test.invalid")
	if _, err := newAuth(); err == nil {
		t.Fatal("desktop on public origin")
	}
	a.desktop = ""
	if w := do("GET", "/", nil); w.Code != 401 {
		t.Fatal("desktop session used after disabling")
	}
	a.oauth.ClientID = "example"
	if w := do("GET", "/", nil); w.Code != 302 || w.Header().Get("Location") != "/auth/login" {
		t.Fatal("missing sign-in redirect")
	}
}
