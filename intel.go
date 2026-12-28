package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

func (l *lab) openIntel() error {
	l.feedCtx, l.stopFeeds = context.WithCancel(context.Background())
	tx, err := l.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	_, err = tx.Exec(`
 CREATE TABLE IF NOT EXISTS intel_blobs(hash TEXT PRIMARY KEY,body BLOB NOT NULL);
 CREATE TABLE IF NOT EXISTS intel_docs(
 id INTEGER PRIMARY KEY, provider TEXT NOT NULL, origin TEXT NOT NULL,
 digest TEXT NOT NULL, acquired TEXT NOT NULL, published TEXT NOT NULL, data TEXT NOT NULL CHECK(json_valid(data)),
 actor TEXT NOT NULL, size INTEGER NOT NULL);
 CREATE INDEX IF NOT EXISTS intel_versions ON intel_docs(provider,origin,id);
 CREATE TABLE IF NOT EXISTS intel_articles(
 doc INTEGER PRIMARY KEY REFERENCES intel_docs, body TEXT NOT NULL,digest TEXT NOT NULL,
 fetched TEXT NOT NULL, status TEXT NOT NULL, draft TEXT NOT NULL CHECK(json_valid(draft)), rules TEXT NOT NULL);
 CREATE TABLE IF NOT EXISTS intel_terms(term TEXT NOT NULL,doc INTEGER REFERENCES intel_docs,PRIMARY KEY(term,doc));
 CREATE TABLE IF NOT EXISTS intel_reviews(
 case_id TEXT NOT NULL, candidate TEXT NOT NULL, decision TEXT NOT NULL, actor TEXT NOT NULL,
 at TEXT NOT NULL, rev INTEGER NOT NULL, evidence TEXT NOT NULL, reason TEXT NOT NULL,
 PRIMARY KEY(case_id,candidate), FOREIGN KEY(case_id,rev) REFERENCES revisions(id,rev));
 CREATE TABLE IF NOT EXISTS intel_feeds(
 id TEXT PRIMARY KEY, enabled INTEGER NOT NULL, minutes INTEGER NOT NULL, due INTEGER NOT NULL,version INTEGER NOT NULL);
 CREATE TABLE IF NOT EXISTS intel_jobs(
 id INTEGER PRIMARY KEY,source TEXT NOT NULL,actor TEXT NOT NULL,started TEXT DEFAULT CURRENT_TIMESTAMP,
 finished TEXT DEFAULT '', status TEXT DEFAULT 'running', seen INTEGER DEFAULT 0, added INTEGER DEFAULT 0, message TEXT DEFAULT '');
 UPDATE intel_jobs SET status='interrupted',finished=CURRENT_TIMESTAMP WHERE status='running';`)
	if err != nil {
		return err
	}
	if _, err = tx.Exec(autoSchema); err != nil {
		return err
	}
	for id, s := range feedDefs {
		if _, err = tx.Exec("INSERT OR IGNORE INTO intel_feeds VALUES(?,0,?,0,1)", id, s.Minutes); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// Immutable document revisions. The SQLite row id identifies the exact version
// cited by a review, even when a provider later corrects the same URL.
type intelDoc struct {
	body, bodyStatus                       string
	Title, Source, URL, Published, Summary string
	Terms                                  []string
	File                                   string   `json:",omitempty"`
	Related                                []string `json:",omitempty"`
}
type intelItem struct {
	ID                                int64
	Provider, Digest, Acquired, Actor string
	Screening                         string `json:",omitempty"`
	intelDoc
}

func hashBytes(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
func utcNow() string            { return time.Now().UTC().Format(time.RFC3339) }
func cleanText(s string) string { return strings.Join(strings.Fields(s), " ") }
func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}
func norm(s string) string { return strings.TrimSuffix(strings.ToLower(cleanText(s)), ".") }

var identifiers = regexp.MustCompile("(?i)\\b(?:CVE-[0-9]{4}-[0-9]{4,12}|[TGSC][0-9]{4}(?:\\.[0-9]{3})?|[a-f0-9]{64}|(?:[a-z0-9-]+\\.)+[a-z]{2,24}|(?:[0-9]{1,3}\\.){3}[0-9]{1,3})\\b")

func canonicalDate(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", nil
	}
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04Z07:00", "2006-01-02", time.RFC1123Z, time.RFC1123, time.RFC822Z, "Mon, 2 Jan 2006 15:04:05 -0700", "Mon, 2 Jan 2006 15:04:05 MST", "2006-01-02T15:04:05-0700"} {
		if v, err := time.Parse(layout, s); err == nil {
			return v.UTC().Format(time.RFC3339), nil
		}
	}
	return "", errors.New("invalid publication date")
}
func (d *intelDoc) normalize() error {
	d.Title = cleanText(d.Title)
	d.Source = cleanText(d.Source)
	d.Summary = strings.TrimSpace(d.Summary)
	if d.Title == "" || d.Source == "" || len(d.Title) > 1024 || len(d.Source) > 512 || len(d.Summary) > 32768 || len(d.URL) > 4096 || len(d.Terms) > 256 {
		return errors.New("check title, source, summary or term limits")
	}
	date, e := canonicalDate(d.Published)
	if e != nil {
		return e
	}
	d.Published = date
	if d.URL != "" {
		u, e := url.Parse(strings.TrimSpace(d.URL))
		if e != nil || u.Hostname() == "" || u.User != nil || (u.Scheme != "http" && u.Scheme != "https") {
			return errors.New("invalid source URL")
		}
		u.Host = strings.ToLower(u.Host)
		for key := range u.Query() {
			if strings.HasPrefix(strings.ToLower(key), "utm_") {
				q := u.Query()
				q.Del(key)
				u.RawQuery = q.Encode()
			}
		}
		d.URL = u.String()
	}
	vals := append(slices.Clone(d.Terms), identifiers.FindAllString(d.Title+" "+d.Summary, 100)...)
	d.Terms = []string{}
	for _, v := range vals {
		if k := norm(v); k != "" {
			if len(k) > 320 {
				return errors.New("term too long")
			}
			d.Terms = append(d.Terms, k)
		}
	}
	slices.Sort(d.Terms)
	d.Terms = slices.Compact(d.Terms)
	slices.Sort(d.Related)
	d.Related = slices.Compact(d.Related)
	return nil
}

func saveDocs(tx *sql.Tx, provider, actor string, docs []intelDoc) (int, error) {
	when := utcNow()
	added := 0
	for i, d := range docs {
		if err := d.normalize(); err != nil {
			return 0, fmt.Errorf("row %d: %w", i+1, err)
		}
		identity := d.URL
		if provider == "epss" {
			// Keep older scores available as past versions, one series per CVE.
			identity, _, _ = strings.Cut(identity, "&date=")
		}
		if identity == "" {
			identity = norm(d.Title)
		}
		origin := hashBytes([]byte(norm(d.Source) + "\n" + identity))
		b, err := json.Marshal(d)
		if err != nil {
			return 0, err
		}
		digest := hashBytes(b)
		var prev, oldBody string
		var oldID int64
		err = tx.QueryRow("SELECT d.id,d.digest,coalesce(a.digest,'') FROM intel_docs d LEFT JOIN intel_articles a ON a.doc=d.id WHERE provider=? AND origin=? ORDER BY d.id DESC LIMIT 1", provider, origin).Scan(&oldID, &prev, &oldBody)
		if err != nil && err != sql.ErrNoRows {
			return 0, err
		}
		if prev == digest && (oldBody == "" || d.body == "" || oldBody == hashBytes([]byte(d.body))) {
			if oldBody == "" && d.bodyStatus != "" {
				if err = saveArticle(tx, oldID, d, when); err != nil {
					return 0, err
				}
			}
			continue
		}
		res, err := tx.Exec("INSERT INTO intel_docs(provider,origin,digest,acquired,published,data,actor,size) VALUES(?,?,?,?,?,?,?,?)", provider, origin, digest, when, d.Published, string(b), actor, len(b))
		if err != nil {
			return 0, err
		}
		id, err := res.LastInsertId()
		if err != nil {
			return 0, err
		}
		for _, v := range d.Terms {
			if _, err = tx.Exec("INSERT INTO intel_terms VALUES(?,?)", v, id); err != nil {
				return 0, err
			}
		}
		if d.bodyStatus != "" {
			if err = saveArticle(tx, id, d, when); err != nil {
				return 0, err
			}
		}
		added++
	}
	return added, nil
}
func (l *lab) artifact(w http.ResponseWriter, r *http.Request) {
	var b []byte
	hash := r.PathValue("hash")
	e := l.db.QueryRow("SELECT body FROM intel_blobs WHERE hash=?", hash).Scan(&b)
	if e == sql.ErrNoRows {
		fail(w, 404, "file missing")
		return
	}
	if e != nil {
		internal(w, e)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", `attachment; filename="wolf-`+hash+`.pdf"`)
	w.Write(b)
}
func (l *lab) importIntel(w http.ResponseWriter, r *http.Request) {
	var docs []intelDoc
	var pdf []byte
	switch r.URL.Query().Get("format") {
	case "csv":
		reader := csv.NewReader(r.Body)
		h, e := reader.Read()
		if e != nil || strings.TrimPrefix(strings.ToLower(strings.Join(h, ",")), "\ufeff") != "title,source,url,published,summary,terms" {
			fail(w, 400, "CSV header: Title,Source,URL,Published,Summary,Terms")
			return
		}
		for len(docs) <= 500 {
			a, e := reader.Read()
			if e == io.EOF {
				break
			}
			if e != nil || len(a) != 6 {
				fail(w, 400, "invalid CSV")
				return
			}
			docs = append(docs, intelDoc{Title: a[0], Source: a[1], URL: a[2], Published: a[3], Summary: a[4], Terms: strings.Split(a[5], "|")})
		}
	case "pdf":
		var in struct {
			Doc intelDoc
			PDF []byte
		}
		if !input(w, r, &in) {
			return
		}
		pdf = in.PDF
		if !bytes.HasPrefix(pdf, []byte("%PDF-")) || len(pdf) > 5<<20 {
			fail(w, 400, "PDF up to 5 MiB")
			return
		}
		docs = []intelDoc{in.Doc}
	case "", "json":
		if !input(w, r, &docs) {
			return
		}
	default:
		fail(w, 400, "unknown format")
		return
	}
	if len(docs) == 0 || len(docs) > 500 {
		fail(w, 422, "import 1–500 documents")
		return
	}
	for i := range docs {
		if docs[i].File != "" || len(docs[i].Related) != 0 {
			fail(w, 422, "File and Related are reserved")
			return
		}
	}
	actor := l.auth.identity(r).ID
	tx, e := l.db.BeginTx(r.Context(), nil)
	if e != nil {
		internal(w, e)
		return
	}
	defer tx.Rollback()
	if pdf != nil {
		docs[0].File = hashBytes(pdf)
		if _, e = tx.Exec("INSERT OR IGNORE INTO intel_blobs VALUES(?,?)", docs[0].File, pdf); e != nil {
			internal(w, e)
			return
		}
	}
	n, e := saveDocs(tx, "manual", actor, docs)
	if e != nil {
		fail(w, 422, e.Error())
		return
	}
	if _, e = tx.Exec(auditInsert, actor, "intel.import", "manual", fmt.Sprintf("%d / %d", n, len(docs))); e != nil {
		internal(w, e)
		return
	}
	if e = tx.Commit(); e != nil {
		internal(w, e)
		return
	}
	send(w, 200, map[string]int{"Added": n, "Seen": len(docs)})
}

const docFields = "d.id,d.provider,d.digest,d.acquired,d.actor,d.data,coalesce((SELECT json_extract(a.draft,'$.Screening') FROM intel_articles a WHERE a.doc=d.id),'')"

func scanItem(rows interface{ Scan(...any) error }) (d intelItem, e error) {
	var data []byte
	if e = rows.Scan(&d.ID, &d.Provider, &d.Digest, &d.Acquired, &d.Actor, &data, &d.Screening); e == nil {
		e = json.Unmarshal(data, &d.intelDoc)
	}
	return
}
func (l *lab) inbox(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	off, _ := strconv.Atoi(q.Get("offset"))
	term := strings.TrimSpace(q.Get("q"))
	provider := q.Get("provider")
	if len(term) > 320 {
		fail(w, 400, "search too long")
		return
	}
	clause := ` FROM intel_docs d WHERE (?='' OR d.provider=?) AND (?='' OR instr(lower(d.data),lower(?))>0 OR EXISTS(SELECT 1 FROM intel_articles a WHERE a.doc=d.id AND instr(lower(a.body),lower(?))>0))`
	if q.Get("versions") != "all" {
		clause += ` AND NOT EXISTS(SELECT 1 FROM intel_docs v WHERE v.provider=d.provider AND v.origin=d.origin AND v.id>d.id)`
	}
	args := []any{provider, provider, term, term, term}
	if kind := q.Get("screening"); kind != "" {
		if !slices.Contains([]string{"draft", "partial", "no_method", "no_signal"}, kind) {
			fail(w, 400, "invalid screening filter")
			return
		}
		clause += ` AND d.id IN (SELECT doc FROM intel_articles WHERE json_extract(draft,'$.Screening')=?)`
		args = append(args, kind)
	}
	out := struct {
		Total int
		Items []intelItem
	}{Items: []intelItem{}}
	if err := l.db.QueryRowContext(r.Context(), "SELECT count(*)"+clause, args...).Scan(&out.Total); err != nil {
		internal(w, err)
		return
	}
	rows, e := l.db.QueryContext(r.Context(), "SELECT "+docFields+clause+" ORDER BY d.id DESC LIMIT 25 OFFSET ?", append(args, max(0, off))...)
	if e != nil {
		internal(w, e)
		return
	}
	defer rows.Close()
	for rows.Next() {
		d, e := scanItem(rows)
		if e != nil {
			internal(w, e)
			return
		}
		out.Items = append(out.Items, d)
	}
	if e = rows.Err(); e != nil {
		internal(w, e)
		return
	}
	send(w, 200, out)
}
