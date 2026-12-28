package main

import (
	"bytes"
	"encoding/json"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestCases(t *testing.T) {
	b, err := os.ReadFile("examples/case.json")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "lab.db")
	a := &auth{local: strings.Repeat("a", 40), sessions: map[string]session{"reader": {user{"1", "viewer"}, time.Now().Add(time.Minute)}}}
	l, err := open(path, a)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { l.close() }()
	h := l.handler()
	req := func(method, path, role, version string, body []byte) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "/api/v1/cases/demo"+path, bytes.NewReader(body))
		if role == "admin" {
			r.Header.Set("Authorization", "Bearer "+a.local)
		}
		if role == "viewer" {
			r.AddCookie(&http.Cookie{Name: "__Host-wolf-session", Value: "reader"})
		}
		r.Header.Set("X-Wolf", "1")
		r.Header.Set("If-Match", version)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	check := func(w *httptest.ResponseRecorder, n int) {
		t.Helper()
		if w.Code != n {
			t.Fatalf("got %d want %d %s", w.Code, n, w.Body.String())
		}
	}
	check(req("GET", "", "", "", nil), 401)
	check(req("PUT", "", "viewer", "\"0\"", b), 403)
	check(req("PUT", "", "admin", "", b), 428)
	check(req("PUT", "", "admin", "\"0\"", b), 200)
	check(req("GET", "", "viewer", "", nil), 200)
	check(req("PUT", "", "admin", "\"0\"", b), 412)
	check(req("POST", "/comments", "viewer", "\"1\"", []byte("test")), 403)
	check(req("POST", "/comments", "admin", "\"1\"", []byte("test")), 204)
	for _, pair := range [][2]string{{"85", "101"}, {"\"To\": \"url\"", "\"To\": \"missing\""}, {"\"ID\": \"org\"", "\"ID\": \"cap\""}, {"\"Source\": \"架空の受信記録 §1\"", "\"Source\": \"\""}} {
		bad := bytes.Replace(b, []byte(pair[0]), []byte(pair[1]), 1)
		check(req("PUT", "", "admin", "\"1\"", bad), 422)
	}
	check(req("GET", "/graph?event=unknown", "admin", "", nil), 404)
	w := req("GET", "/graph?event=e1", "admin", "", nil)
	check(w, 200)
	var g struct {
		Nodes []any
		Edges []any
	}
	if json.Unmarshal(w.Body.Bytes(), &g) != nil || len(g.Nodes) != 4 || len(g.Edges) != 5 {
		t.Fatal(w.Body.String())
	}
	w = req("GET", "/graph.png?event=e1", "admin", "", nil)
	check(w, 200)
	img, err := png.Decode(w.Body)
	if err != nil {
		t.Fatal(err)
	}
	if r, _, _, _ := img.At(512, 288).RGBA(); r>>8 != 0x6c {
		t.Fatal("edge not drawn")
	}
	answers := make(chan int, 5)
	for i := 0; i < 5; i++ {
		go func() { answers <- req("PUT", "", "admin", "\"1\"", b).Code }()
	}
	var codes []int
	for i := 0; i < 5; i++ {
		codes = append(codes, <-answers)
	}
	slices.Sort(codes)
	if !slices.Equal(codes, []int{200, 412, 412, 412, 412}) {
		t.Fatal(codes)
	}
	l.close()
	l, err = open(path, a)
	if err != nil {
		t.Fatal(err)
	}
	h = l.handler()
	for _, view := range []string{"?rev=1", "/history", "/comments", "/entities.csv", "/graph.png"} {
		check(req("GET", view, "admin", "", nil), 200)
	}
	if req("GET", "", "admin", "", nil).Header().Get("ETag") != "\"2\"" {
		t.Fatal("lost revision")
	}
}
func TestAuth(t *testing.T) {
	t.Setenv("WOLF_TOKEN", "")
	t.Setenv("GITHUB_CLIENT_ID", "")
	if _, err := newAuth(); err == nil {
		t.Fatal("must fail closed")
	}
	t.Setenv("GITHUB_CLIENT_ID", "demo")
	t.Setenv("GITHUB_CLIENT_SECRET", "demo")
	t.Setenv("WOLF_ORIGIN", "https://test.invalid")
	t.Setenv("WOLF_USERS", "123:analyst")
	a, err := newAuth()
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	a.login(w, httptest.NewRequest("GET", "/auth/login", nil))
	if !strings.Contains(w.Header().Get("Location"), "code_challenge_method=S256") {
		t.Fatal("missing PKCE")
	}
	w = httptest.NewRecorder()
	a.callback(w, httptest.NewRequest("GET", "/auth/callback?state=forged", nil))
	if w.Code != 403 {
		t.Fatal("invalid state accepted")
	}
}
