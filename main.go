package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"image/png"
	"io"
	"log"
	_ "modernc.org/sqlite"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
	graph "wolf.local/lab/packages/wolf-graph"
)

type lab struct {
	db        *sql.DB
	engine    *graph.Engine
	auth      *auth
	path      string
	adminMu   sync.Mutex
	collectMu sync.Mutex
	workers   sync.WaitGroup
	stopFeeds context.CancelFunc
	feedCtx   context.Context
}

func open(path string, a *auth) (*lab, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`PRAGMA journal_mode=WAL;PRAGMA foreign_keys=ON;PRAGMA trusted_schema=OFF;PRAGMA busy_timeout=3000;
 CREATE TABLE IF NOT EXISTS revisions(id TEXT NOT NULL,rev INTEGER NOT NULL,actor TEXT NOT NULL,at TEXT DEFAULT CURRENT_TIMESTAMP,doc TEXT NOT NULL CHECK(json_valid(doc)),PRIMARY KEY(id,rev));
 CREATE TABLE IF NOT EXISTS comments(id TEXT,rev INTEGER,actor TEXT,at TEXT DEFAULT CURRENT_TIMESTAMP,body TEXT,FOREIGN KEY (id,rev) REFERENCES revisions(id,rev));`)
	if err != nil {
		db.Close()
		return nil, err
	}
	engine, err := graph.New(context.Background())
	if err != nil {
		db.Close()
		return nil, err
	}
	l := &lab{db: db, engine: engine, auth: a, path: path}
	if err := l.openManagement(); err != nil {
		l.close()
		return nil, err
	}
	if err := l.openIntel(); err != nil {
		l.close()
		return nil, err
	}
	return l, nil
}
func (l *lab) close() {
	if l.stopFeeds != nil {
		l.stopFeeds()
		l.workers.Wait()
	}
	l.engine.Close()
	l.db.Close()
}
func send(w http.ResponseWriter, status int, x any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(x)
}
func fail(w http.ResponseWriter, n int, msg string) { send(w, n, map[string]string{"error": msg}) }
func internal(w http.ResponseWriter, err error)     { log.Print(err); fail(w, 500, "internal error") }
func (l *lab) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", l.auth.home)
	if l.auth.oauth.ClientID != "" {
		mux.HandleFunc("GET /auth/login", l.auth.login)
		mux.HandleFunc("GET /auth/callback", l.auth.callback)
	}
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) { send(w, 200, "ok") })
	api := http.NewServeMux()
	api.Handle("/api/v1/admin/", l.management())
	api.HandleFunc("GET /api/v1/automation", l.automation)
	api.HandleFunc("POST /api/v1/automation", l.automation)
	api.HandleFunc("GET /api/v1/automation/checks/{id}", l.autoHistory)
	api.HandleFunc("GET /api/v1/intel", l.inbox)
	api.HandleFunc("GET /api/v1/intel/articles/{doc}", l.article)
	api.HandleFunc("POST /api/v1/intel/articles/{doc}/case", l.article)
	api.HandleFunc("GET /api/v1/intel/files/{hash}", l.artifact)
	api.HandleFunc("POST /api/v1/intel/import", l.importIntel)
	api.HandleFunc("GET /api/v1/intel/analysis/{id}", l.analysis)
	api.HandleFunc("POST /api/v1/intel/review/{id}", l.review)
	api.HandleFunc("GET /api/v1/stats", l.stats)
	api.HandleFunc("GET /api/v1/workspace", l.workspace)
	api.HandleFunc("GET /api/v1/me", func(w http.ResponseWriter, r *http.Request) { send(w, 200, l.auth.identity(r)) })
	api.HandleFunc("POST /api/v1/logout", func(w http.ResponseWriter, r *http.Request) {
		l.auth.mu.Lock()
		delete(l.auth.sessions, readCookie(r, "session"))
		l.auth.mu.Unlock()
		cookie(w, "session", "", -1)
		w.WriteHeader(204)
	})
	api.HandleFunc("GET /api/v1/wolf.wasm", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/wasm")
		w.Write(graph.WASM)
	})
	api.HandleFunc("GET /api/v1/cases", l.list)
	api.HandleFunc("GET /api/v1/cases/{id}", l.get)
	api.HandleFunc("GET /api/v1/cases/{id}/{view}", l.get)
	api.HandleFunc("PUT /api/v1/cases/{id}", l.save)
	api.HandleFunc("POST /api/v1/cases/{id}/comments", l.save)
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		u := l.auth.identity(r)
		if u.ID == "" {
			fail(w, 401, "authentication required")
			return
		}
		if r.Method != "GET" && r.Method != "HEAD" {
			if l.auth.oauth.ClientID != "" && r.Header.Get("Origin") != "" && r.Header.Get("Origin") != strings.TrimSuffix(l.auth.oauth.RedirectURL, "/auth/callback") {
				fail(w, 403, "unexpected origin")
				return
			}
			if r.Header.Get("X-Wolf") != "1" || u.Role == "viewer" && r.URL.Path != "/api/v1/logout" {
				fail(w, 403, "write denied")
				return
			}
		}
		r.Body = http.MaxBytesReader(w, r.Body, 8<<20)
		api.ServeHTTP(w, r)
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", labCSP)
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		if l.auth.desktop != "" && !directDesktop(r) {
			fail(w, 403, "desktop mode is loopback only")
			return
		}
		mux.ServeHTTP(w, r)
	})
}
func (l *lab) save(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	tag := r.Header.Get("If-Match")
	old, e := strconv.Atoi(strings.Trim(tag, "\""))
	if e != nil || old < 0 || tag != fmt.Sprintf("%q", strconv.Itoa(old)) {
		fail(w, 428, "send If-Match with quoted revision, 0 for new")
		return
	}
	actor := l.auth.identity(r).ID
	if actor == "" {
		fail(w, 401, "session expired")
		return
	}
	if r.Method == "POST" {
		b, e := io.ReadAll(io.LimitReader(r.Body, 8193))
		if e != nil || len(b) > 8192 || blank(string(b)) {
			fail(w, 400, "invalid comment")
			return
		}
		res, err := l.db.Exec("INSERT INTO comments(id,rev,actor,body) SELECT ?,?,?,? WHERE ?=(SELECT max(rev) FROM revisions WHERE id=?)", id, old, actor, string(b), old, id)
		if err != nil {
			internal(w, err)
			return
		}
		if n, _ := res.RowsAffected(); n == 0 {
			fail(w, 412, "stale revision")
			return
		}
		w.WriteHeader(204)
		return
	}
	var c Case
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if dec.Decode(&c) != nil || dec.Decode(new(any)) != io.EOF || c.ID != id {
		fail(w, 400, "invalid JSON, unknown fields, size or ID")
		return
	}
	if err := c.validate(); err != nil {
		fail(w, 422, err.Error())
		return
	}
	b, _ := json.Marshal(c)
	tx, err := l.db.BeginTx(r.Context(), nil)
	if err != nil {
		internal(w, err)
		return
	}
	defer tx.Rollback()
	res, err := tx.Exec("INSERT INTO revisions(id,rev,actor,doc) SELECT ?,?,?,? WHERE ?=coalesce((SELECT max(rev) FROM revisions WHERE id=?),0)", id, old+1, actor, string(b), old, id)
	if err != nil {
		internal(w, err)
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		fail(w, 412, "stale revision")
		return
	}
	if err = onCaseSaved(tx, c, old+1); err != nil {
		internal(w, err)
		return
	}
	if err = tx.Commit(); err != nil {
		internal(w, err)
		return
	}
	w.Header().Set("ETag", fmt.Sprintf("\"%d\"", old+1))
	send(w, 200, map[string]int{"revision": old + 1})
}

type record struct {
	ID              string
	Rev             int
	Actor, At, Text string
}

func (l *lab) list(w http.ResponseWriter, r *http.Request) {
	q := `SELECT id,rev,actor,at,json_extract(doc,'$.Title') FROM revisions x WHERE rev=(SELECT max(rev) FROM revisions WHERE id=x.id) AND instr(lower(doc),lower(?))>0 ORDER BY at DESC,id`
	param := r.URL.Query().Get("q")
	switch r.PathValue("view") {
	case "history":
		q = "SELECT id,rev,actor,at,json_extract(doc,'$.Title') FROM revisions WHERE id=? ORDER BY rev DESC"
		param = r.PathValue("id")
	case "comments":
		q = "SELECT id,rev,actor,at,body FROM comments WHERE id=? ORDER BY rowid"
		param = r.PathValue("id")
	}
	rows, err := l.db.QueryContext(r.Context(), q, param)
	if err != nil {
		internal(w, err)
		return
	}
	defer rows.Close()
	out := []record{}
	for rows.Next() {
		var x record
		if err := rows.Scan(&x.ID, &x.Rev, &x.Actor, &x.At, &x.Text); err != nil {
			internal(w, err)
			return
		}
		out = append(out, x)
	}
	if rows.Err() != nil {
		internal(w, rows.Err())
		return
	}
	send(w, 200, out)
}
func (l *lab) get(w http.ResponseWriter, r *http.Request) {
	view := r.PathValue("view")
	if view == "comments" || view == "history" {
		l.list(w, r)
		return
	}
	var rev int
	var doc string
	v := r.URL.Query().Get("rev")
	err := l.db.QueryRow("SELECT rev,doc FROM revisions WHERE id=? AND (?='' OR rev=?) ORDER BY rev DESC LIMIT 1", r.PathValue("id"), v, v).Scan(&rev, &doc)
	if err == sql.ErrNoRows {
		fail(w, 404, "revision not found")
		return
	}
	if err != nil {
		internal(w, err)
		return
	}
	w.Header().Set("ETag", fmt.Sprintf("\"%d\"", rev))
	if view == "" {
		send(w, 200, json.RawMessage(doc))
		return
	}
	var c Case
	if err := json.Unmarshal([]byte(doc), &c); err != nil {
		internal(w, err)
		return
	}
	if view == "inference" {
		inferHTTP(w, r, c, rev)
		return
	}
	if view == "entities.csv" {
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		wr := csv.NewWriter(w)
		wr.Write([]string{"ID", "Kind", "Name"})
		for _, x := range c.Entities {
			wr.Write([]string{x.ID, safeCell(x.Kind), safeCell(x.Name)})
		}
		wr.Flush()
		return
	}
	g, ok := c.graph(r.URL.Query().Get("event"))
	if !ok {
		fail(w, 404, "unknown event")
		return
	}
	switch view {
	case "graph":
		send(w, 200, g)
	case "graph.png":
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		img, err := l.engine.Render(ctx, g)
		if err != nil {
			internal(w, err)
			return
		}
		var b bytes.Buffer
		if err := png.Encode(&b, img); err != nil {
			internal(w, err)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		w.Write(b.Bytes())
	default:
		fail(w, 404, "no such view")
	}
}
func safeCell(v string) string {
	if s := strings.TrimSpace(v); s != "" && strings.ContainsAny(s[:1], "=+-@") {
		return "'" + v
	}
	return v
}
func main() {
	if len(os.Args) > 1 {
		if len(os.Args) != 4 || os.Args[1] != "backup" {
			log.Fatal("usage: wolf-lab backup source.db new.db")
		}
		if err := backup(os.Args[2], os.Args[3]); err != nil {
			log.Fatal(err)
		}
		return
	}
	a, err := newAuth()
	if err != nil {
		log.Fatal(err)
	}
	path := os.Getenv("WOLF_DB")
	if path == "" {
		path = "wolf.db"
	}
	l, err := open(path, a)
	if err != nil {
		log.Fatal(err)
	}
	defer l.close()
	l.workers.Go(func() {
		if err := l.refreshDrafts(); err != nil && l.feedCtx.Err() == nil {
			log.Print("article draft refresh failed: ", err)
		}
	})
	l.scheduleFeeds()
	s := http.Server{Addr: "127.0.0.1:8787", Handler: l.handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 20 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second}
	log.Println("WOLF CTI Lab http://127.0.0.1:8787")
	log.Print(s.ListenAndServe())
}
