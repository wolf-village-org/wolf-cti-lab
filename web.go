package main

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"net"
	"net/http"
)

//go:embed docs/WOLF-CTI-Lab.html
var webApp []byte

// Hash the precompiled UI once. No inline handlers or runtime template eval.
var labCSP = func() string {
	_, rest, ok := bytes.Cut(webApp, []byte("<script>"))
	js, _, closed := bytes.Cut(rest, []byte("</script>"))
	if !ok || !closed {
		panic("missing compiled frontend")
	}
	hash := sha256.Sum256(bytes.ReplaceAll(js, []byte("\r\n"), []byte("\n")))
	return "default-src 'none'; script-src 'sha256-" + base64.StdEncoding.EncodeToString(hash[:]) + "'; style-src 'unsafe-inline'; img-src data:; font-src data:; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'; object-src 'none'"
}()

// Only the personal launcher opts into passwordless access on this computer.
// Reject proxy traffic and foreign hosts even when the peer is on loopback.
func directDesktop(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil || !net.ParseIP(host).IsLoopback() || r.Host != "127.0.0.1:8787" {
		return false
	}
	for _, key := range []string{"Forwarded", "X-Forwarded-For", "X-Forwarded-Proto", "X-Forwarded-Host", "X-Real-IP", "CF-Connecting-IP", "CF-Ray"} {
		if r.Header.Get(key) != "" {
			return false
		}
	}
	if origin := r.Header.Get("Origin"); origin != "" && origin != "http://"+r.Host {
		return false
	}
	site := r.Header.Get("Sec-Fetch-Site")
	return site == "" || site == "same-origin" || site == "none" || r.URL.Path == "/" && r.Header.Get("Sec-Fetch-Mode") == "navigate"
}

func (a *auth) home(w http.ResponseWriter, r *http.Request) {
	if a.desktop != "" && directDesktop(r) {
		http.SetCookie(w, &http.Cookie{Name: "wolf-desktop", Value: a.desktop, Path: "/api/", HttpOnly: true, SameSite: http.SameSiteStrictMode})
	} else if a.identity(r).ID == "" {
		if a.oauth.ClientID != "" {
			http.Redirect(w, r, "/auth/login", http.StatusFound)
		} else {
			fail(w, 401, "start with start.ps1 for browser access or configure GitHub login")
		}
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(webApp)
}

// Fetch the small lab in a single read transaction, including the exact
// revision used for each subsequent conditional write.
func (l *lab) workspace(w http.ResponseWriter, r *http.Request) {
	type snapshot struct {
		ID, At string
		Rev    int
		Doc    json.RawMessage
	}
	out := struct {
		Me                 user
		Members            map[string]string
		Cases              []snapshot
		Activity, Comments []record
	}{Me: l.auth.identity(r), Members: l.auth.team(), Cases: []snapshot{}, Activity: []record{}, Comments: []record{}}
	tx, err := l.db.BeginTx(r.Context(), nil)
	if err != nil {
		internal(w, err)
		return
	}
	defer tx.Rollback()
	rows, err := tx.Query(`SELECT id,at,rev,doc FROM revisions x WHERE rev=(SELECT max(rev) FROM revisions WHERE id=x.id) ORDER BY at DESC,rowid DESC`)
	if err != nil {
		internal(w, err)
		return
	}
	for rows.Next() {
		var s snapshot
		var doc string
		if err := rows.Scan(&s.ID, &s.At, &s.Rev, &doc); err != nil {
			rows.Close()
			internal(w, err)
			return
		}
		s.Doc = json.RawMessage(doc)
		out.Cases = append(out.Cases, s)
	}
	if err := rows.Err(); err != nil {
		internal(w, err)
		return
	}
	for _, q := range []struct {
		query string
		dest  *[]record
	}{
		{`SELECT id,rev,actor,at,'' FROM revisions ORDER BY rowid DESC LIMIT 250`, &out.Activity},
		{`SELECT id,rev,actor,at,body FROM comments ORDER BY rowid DESC`, &out.Comments},
	} {
		rows, err := tx.Query(q.query)
		if err != nil {
			internal(w, err)
			return
		}
		for rows.Next() {
			var x record
			if err := rows.Scan(&x.ID, &x.Rev, &x.Actor, &x.At, &x.Text); err != nil {
				rows.Close()
				internal(w, err)
				return
			}
			*q.dest = append(*q.dest, x)
		}
		if err := rows.Err(); err != nil {
			internal(w, err)
			return
		}
	}
	if err := tx.Commit(); err != nil {
		internal(w, err)
		return
	}
	send(w, 200, out)
}
