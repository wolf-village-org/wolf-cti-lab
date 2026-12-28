package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

type member struct {
	ID, Label, Role, Status, Source string
	Version                         int
	Online                          bool
}
type reviewPolicy struct{ Versions, Comments, Backups, Version int }
type logEntry struct{ At, Actor, Action, Target, Detail string }

func (l *lab) openManagement() error {
	_, err := l.db.Exec(`
 CREATE TABLE IF NOT EXISTS lab_members (
 id TEXT PRIMARY KEY, label TEXT NOT NULL, role TEXT NOT NULL CHECK(role IN ('admin','analyst','viewer')),
 status TEXT NOT NULL CHECK(status IN ('active','pending','suspended')),client TEXT NOT NULL,version INTEGER NOT NULL);
 CREATE TABLE IF NOT EXISTS lab_policy (
 id INTEGER PRIMARY KEY CHECK(id=1),versions INTEGER NOT NULL,comments INTEGER NOT NULL,backups INTEGER NOT NULL,version INTEGER NOT NULL);
 INSERT OR IGNORE INTO lab_policy VALUES(1,0,0,30,1);
 CREATE TABLE IF NOT EXISTS lab_audit (
 seq INTEGER PRIMARY KEY, at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP, actor TEXT NOT NULL,
 action TEXT NOT NULL,target TEXT NOT NULL,detail TEXT NOT NULL);`)
	if err != nil {
		return err
	}
	l.auth.managed = map[string]string{}
	if l.auth.oauth.ClientID == "" {
		return nil
	}
	rows, err := l.db.Query("SELECT id,role FROM lab_members WHERE status='active' AND client=?", l.auth.oauth.ClientID)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id, role string
		if err := rows.Scan(&id, &role); err != nil {
			return err
		}
		l.auth.managed[id] = role
	}
	return rows.Err()
}

// This handler runs inside the authenticated API, including its write marker
// check. Re-evaluate the session after waiting for any preceding role change.
func (l *lab) management() http.Handler {
	routes := http.NewServeMux()
	routes.HandleFunc("GET /api/v1/admin/feeds", l.feeds)
	routes.HandleFunc("PUT /api/v1/admin/feeds/{source}", l.configureFeed)
	routes.HandleFunc("POST /api/v1/admin/feeds/{source}", l.runFeed)
	routes.HandleFunc("GET /api/v1/admin/overview", l.overview)
	routes.HandleFunc("PUT /api/v1/admin/members/{id}", l.changeMember)
	routes.HandleFunc("PUT /api/v1/admin/policy", l.changePolicy)
	routes.HandleFunc("POST /api/v1/admin/backup", l.manageBackup)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		l.adminMu.Lock()
		defer l.adminMu.Unlock()
		if l.auth.identity(r).Role != "admin" {
			fail(w, 403, "Administrator access required")
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 4096)
		routes.ServeHTTP(w, r)
	})
}

func input(w http.ResponseWriter, r *http.Request, v any) bool {
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if d.Decode(v) != nil || d.Decode(new(any)) != io.EOF {
		fail(w, 400, "Invalid request")
		return false
	}
	return true
}
func (l *lab) listMembers() ([]member, error) {
	var out []member
	if l.auth.local != "" {
		out = append(out, member{ID: "local", Label: "Local user", Role: "admin", Status: "active", Source: "Local"})
	}
	for id, role := range l.auth.roles {
		out = append(out, member{ID: id, Role: role, Status: "active", Source: "Environment"})
	}
	rows, err := l.db.Query("SELECT id,label,role,status,client,version FROM lab_members")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var m member
		var client string
		if err := rows.Scan(&m.ID, &m.Label, &m.Role, &m.Status, &client, &m.Version); err != nil {
			return nil, err
		}
		if l.auth.roles[m.ID] != "" {
			continue
		}
		if m.Status == "active" && (client != l.auth.oauth.ClientID || client == "") {
			m.Status = "pending"
		}
		m.Source = "Lab"
		out = append(out, m)
	}
	l.auth.mu.Lock()
	defer l.auth.mu.Unlock()
	for i := range out {
		for _, s := range l.auth.sessions {
			if s.ID == out[i].ID && time.Now().Before(s.expires) {
				out[i].Online = true
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, rows.Err()
}

// Settings and their event are one transaction. Optimistic version checks
// prevent a stale tab from undoing another administrator's decision.
func (l *lab) applyAdmin(w http.ResponseWriter, entry logEntry, query string, args ...any) bool {
	tx, err := l.db.Begin()
	if err != nil {
		internal(w, err)
		return false
	}
	defer tx.Rollback()
	res, err := tx.Exec(query, args...)
	if err != nil {
		internal(w, err)
		return false
	}
	n, err := res.RowsAffected()
	if err != nil {
		internal(w, err)
		return false
	}
	if n != 1 {
		fail(w, 409, "別の管理者が更新しました。Refresh で最新の状態を確認してください。")
		return false
	}
	if _, err = tx.Exec(auditInsert, entry.Actor, entry.Action, entry.Target, entry.Detail); err != nil {
		internal(w, err)
		return false
	}
	if err := tx.Commit(); err != nil {
		internal(w, err)
		return false
	}
	return true
}

const auditInsert = "INSERT INTO lab_audit(actor,action,target,detail) VALUES (?,?,?,?)"

func (l *lab) changeMember(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	actor := l.auth.identity(r)
	if id == actor.ID || id == "local" || l.auth.roles[id] != "" {
		fail(w, 403, "Protected account")
		return
	}
	n, e := strconv.ParseInt(id, 10, 64)
	if e != nil || n <= 0 || strconv.FormatInt(n, 10) != id {
		fail(w, 422, "GitHub の数値IDを指定してください。")
		return
	}
	var x struct {
		Label, Role, Status string
		Version             int
	}
	if !input(w, r, &x) {
		return
	}
	x.Label = strings.TrimSpace(x.Label)
	if utf8.RuneCountInString(x.Label) > 50 || x.Version < 0 ||
		(x.Role != "viewer" && x.Role != "analyst" && x.Role != "admin") ||
		(x.Status != "active" && x.Status != "pending" && x.Status != "suspended") ||
		(x.Version == 0 && x.Status != "pending") {
		fail(w, 422, "Invalid member settings")
		return
	}
	client := ""
	if x.Status == "active" {
		client = l.auth.oauth.ClientID
		if client == "" || actor.ID == "local" {
			fail(w, 403, "GitHub 管理者の承認が必要です。")
			return
		}
	}
	entry := logEntry{Actor: actor.ID, Target: id, Action: "member.updated", Detail: x.Role + " / " + x.Status}
	var ok bool
	if x.Version == 0 {
		entry.Action = "member.added"
		ok = l.applyAdmin(w, entry, "INSERT INTO lab_members VALUES(?,?,?,?,?,1) ON CONFLICT(id) DO NOTHING", id, x.Label, x.Role, x.Status, client)
	} else {
		ok = l.applyAdmin(w, entry, "UPDATE lab_members SET label=?,role=?,status=?,client=?,version=version+1 WHERE id=? AND version=?", x.Label, x.Role, x.Status, client, id, x.Version)
	}
	if !ok {
		return
	}
	a := l.auth
	a.mu.Lock()
	delete(a.managed, id)
	if x.Status == "active" {
		a.managed[id] = x.Role
	}
	for key, s := range a.sessions {
		if s.ID == id {
			delete(a.sessions, key)
		}
	}
	a.mu.Unlock()
	w.WriteHeader(204)
}

func (l *lab) changePolicy(w http.ResponseWriter, r *http.Request) {
	var p reviewPolicy
	if !input(w, r, &p) {
		return
	}
	for _, v := range []int{p.Versions, p.Comments, p.Backups} {
		if v < 0 || v > 3650 {
			fail(w, 422, "日数は0から3650の範囲で指定してください。")
			return
		}
	}
	entry := logEntry{Actor: l.auth.identity(r).ID, Action: "policy.updated", Target: "Review intervals", Detail: fmt.Sprintf("Versions %d · Comments %d · Backups %d days", p.Versions, p.Comments, p.Backups)}
	if l.applyAdmin(w, entry, "UPDATE lab_policy SET versions=?,comments=?,backups=?,version=version+1 WHERE id=1 AND version=?", p.Versions, p.Comments, p.Backups, p.Version) {
		w.WriteHeader(204)
	}
}

func (l *lab) auditLog() ([]logEntry, error) {
	rows, err := l.db.Query(`SELECT at,actor,action,target,detail FROM (
 SELECT at,actor,action,target,detail,seq AS ordinal FROM lab_audit
 UNION ALL SELECT at,actor,CASE WHEN rev=1 THEN 'case.created' ELSE 'case.updated' END,id,'Revision '||rev,rowid FROM revisions
 UNION ALL SELECT at,actor,'comment.added',id,'Revision '||rev,rowid FROM comments
 ) ORDER BY at DESC,ordinal DESC LIMIT 500`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []logEntry{}
	for rows.Next() {
		var v logEntry
		if err := rows.Scan(&v.At, &v.Actor, &v.Action, &v.Target, &v.Detail); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

type overview struct {
	Members []member
	GitHub  bool
	Desktop bool
	Policy  reviewPolicy
	Storage storageStats
	Backups []snapshotFile
	Logs    []logEntry
}

func (l *lab) overview(w http.ResponseWriter, r *http.Request) {
	var o overview
	o.GitHub = l.auth.oauth.ClientID != ""
	o.Desktop = l.auth.desktop != ""
	var err error
	if o.Members, err = l.listMembers(); err != nil {
		internal(w, err)
		return
	}
	if o.Logs, err = l.auditLog(); err != nil {
		internal(w, err)
		return
	}
	if o.Backups, err = l.backupFiles(); err != nil {
		internal(w, err)
		return
	}
	p := &o.Policy
	if err = l.db.QueryRow("SELECT versions,comments,backups,version FROM lab_policy WHERE id=1").Scan(&p.Versions, &p.Comments, &p.Backups, &p.Version); err != nil {
		internal(w, err)
		return
	}
	if o.Storage, err = l.storageStats(o.Policy); err != nil {
		internal(w, err)
		return
	}
	send(w, 200, o)
}
