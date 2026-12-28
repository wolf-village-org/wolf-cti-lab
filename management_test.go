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
	"time"
)

func TestManagement(t *testing.T) {
	file := filepath.Join(t.TempDir(), "demo.db")
	a := &auth{local: strings.Repeat("k", 40), roles: map[string]string{}, sessions: map[string]session{
		"analyst": {user{"11", "analyst"}, time.Now().Add(time.Hour)},
		"viewer":  {user{"12", "viewer"}, time.Now().Add(time.Hour)},
	}}
	lab, err := open(file, a)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { lab.close() }()
	h := lab.handler()
	req := func(session, method, path, body string, want int) []byte {
		t.Helper()
		r := httptest.NewRequest(method, "/api/v1/admin/"+path, strings.NewReader(body))
		if session == "local" {
			r.Header.Set("Authorization", "Bearer "+a.local)
		} else {
			r.AddCookie(&http.Cookie{Name: "__Host-wolf-session", Value: session})
		}
		if method != "PATCH" {
			r.Header.Set("X-Wolf", "1")
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s %s got %d want %d %.150s", method, path, w.Code, want, w.Body)
		}
		return w.Body.Bytes()
	}
	get := func() overview {
		t.Helper()
		var o overview
		if err := json.Unmarshal(req("local", "GET", "overview", "", 200), &o); err != nil {
			t.Fatal(err)
		}
		return o
	}
	req("", "GET", "overview", "", 401)
	for _, id := range []string{"viewer", "analyst"} {
		req(id, "GET", "overview", "", 403)
		req(id, "POST", "backup", `{"Action":"create"}`, 403)
		req(id, "PUT", "members/123", `{}`, 403)
	}
	if o := get(); o.Storage.Logical <= 0 || o.Storage.Cases != 0 || o.Policy.Backups != 30 || len(o.Members) != 1 || o.GitHub {
		t.Fatal(o)
	}
	req("local", "PUT", "members/01", "{}", 422)
	req("local", "PUT", "members/local", "{}", 403)
	add := `{"Label":"研究者","Role":"viewer","Status":"pending","Version":0}`
	req("local", "PUT", "members/123", add, 204)
	req("local", "PUT", "members/123", add, 409)
	enable := `{"Label":"研究者","Role":"analyst","Status":"active","Version":1}`
	req("local", "PUT", "members/123", enable, 403)
	if a.signIn("123") != "" {
		t.Fatal("pending account signed in")
	}
	a.oauth.ClientID = "app-1"
	a.roles["21"] = "admin"
	admin := a.signIn("21")
	if admin == "" {
		t.Fatal("no admin")
	}
	req(admin, "PUT", "members/21", enable, 403)
	req(admin, "PUT", "members/123", enable, 204)
	if a.team()["123"] != "analyst" {
		t.Fatal("no analyst")
	}
	key := a.signIn("123")
	if key == "" {
		t.Fatal("no managed session")
	}
	req(key, "GET", "overview", "", 403)
	req(admin, "PUT", "members/123", `{"Role":"viewer","Status":"active","Version":2}`, 204)
	if _, ok := a.sessions[key]; ok {
		t.Fatal("role change did not expire session")
	}
	key = a.signIn("123")
	req(admin, "PUT", "members/123", `{"Role":"viewer","Status":"suspended","Version":3}`, 204)
	if _, ok := a.sessions[key]; ok || a.signIn("123") != "" {
		t.Fatal("suspended")
	}
	req(admin, "PUT", "members/123", `{"Role":"viewer","Status":"active","Version":4}`, 204)
	req(admin, "PUT", "policy", `{"Versions":-1,"Version":1}`, 422)
	policy := `{"Versions":7,"Comments":30,"Backups":90,"Version":1}`
	req(admin, "PUT", "policy", policy, 204)
	req(admin, "PUT", "policy", policy, 409)
	_, err = lab.db.Exec(`INSERT INTO revisions VALUES('x',1,'local','2000-01-01','{}'),('x',2,'local','2000-01-02','{}');INSERT INTO comments VALUES('x',1,'local','2000-01-01','確認');`)
	if err != nil {
		t.Fatal(err)
	}
	o := get()
	s := o.Storage
	if s.Past != 1 || s.CurrentBytes != 2 || s.HistoryBytes != 2 || s.ReviewVersions != 1 || s.ReviewComments != 1 || s.CommentBytes != 6 || o.Policy.Version != 2 {
		t.Fatal(o)
	}
	req(admin, "POST", "backup", `{"Action":"verify","Name":"../demo.db"}`, 404)
	req(admin, "POST", "backup", `{"Action":"create"}`, 200)
	o = get()
	if len(o.Backups) != 1 || o.Backups[0].Bytes == 0 {
		t.Fatal(o)
	}
	name := o.Backups[0].Name
	for _, action := range []string{"verify", "download", "restore"} {
		data := req(admin, "POST", "backup", `{"Action":"`+action+`","Name":"`+name+`"}`, 200)
		if action == "download" && !bytes.HasPrefix(data, []byte("SQLite format 3")) {
			t.Fatal("expected SQLite download")
		}
	}
	if o = get(); len(o.Backups) != 2 || len(o.Logs) < 10 || o.Storage.Past != 1 {
		t.Fatal(o)
	}
	for _, f := range o.Backups {
		if err := verifySnapshot(filepath.Join(lab.backupDir(), f.Name)); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(lab.backupDir(), name), []byte("invalid"), 0600); err != nil {
		t.Fatal(err)
	}
	req(admin, "POST", "backup", `{"Action":"restore","Name":"`+name+`"}`, 422)
	lab.close()
	lab, err = open(file, a)
	if err != nil {
		t.Fatal(err)
	}
	h = lab.handler()
	if a.signIn("123") == "" || get().Policy.Backups != 90 {
		t.Fatal("failed to persist")
	}
	lab.close()
	a.oauth.ClientID = "other"
	lab, err = open(file, a)
	if err != nil {
		t.Fatal(err)
	}
	if a.signIn("123") != "" {
		t.Fatal("approval crossed OAuth apps")
	}
}
