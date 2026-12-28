package main

import (
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"time"
)

type storageStats struct {
	Articles, ArticleBytes                                          int64
	Documents, DocumentBytes, Files, FileBytes                      int64
	Logical, FreePages, Database, WAL, SHM                          int64
	Cases, Past, Comments, CurrentBytes, HistoryBytes, CommentBytes int64
	ReviewVersions, ReviewComments                                  int64
}

func (l *lab) storageStats(p reviewPolicy) (storageStats, error) {
	var s storageStats
	err := l.db.QueryRow(`
 WITH latest AS (SELECT id,max(rev) AS rev FROM revisions GROUP BY id),
 sizes AS (SELECT r.rev=l.rev AS current_rev, length(CAST(r.doc AS BLOB)) AS bytes,r.at FROM revisions r JOIN latest l ON l.id=r.id)
 SELECT (SELECT page_count*page_size FROM pragma_page_count,pragma_page_size),
        (SELECT freelist_count*page_size FROM pragma_freelist_count,pragma_page_size),
        count(*) FILTER (WHERE current_rev),count(*) FILTER(WHERE NOT current_rev),
        (SELECT count(*) FROM comments),
        coalesce(sum(bytes) FILTER (WHERE current_rev),0),
        coalesce(sum(bytes) FILTER (WHERE NOT current_rev),0),
        (SELECT coalesce(sum(length(CAST(body AS BLOB))),0) FROM comments),
        count(*) FILTER(WHERE NOT current_rev AND ?1>0 AND at<=datetime('now','-'||?1||' days')),
        (SELECT count(*) FROM comments WHERE ?2>0 AND at<=datetime('now','-'||?2||' days'))
 FROM sizes`, p.Versions, p.Comments).Scan(&s.Logical, &s.FreePages, &s.Cases, &s.Past, &s.Comments, &s.CurrentBytes, &s.HistoryBytes, &s.CommentBytes, &s.ReviewVersions, &s.ReviewComments)
	if err != nil {
		return s, err
	}
	if err = l.db.QueryRow("SELECT count(*),coalesce(sum(size),0) FROM intel_docs").Scan(&s.Documents, &s.DocumentBytes); err != nil {
		return s, err
	}
	if err = l.db.QueryRow("SELECT count(*),coalesce(sum(length(body)),0) FROM intel_blobs").Scan(&s.Files, &s.FileBytes); err != nil {
		return s, err
	}
	if err = l.db.QueryRow("SELECT count(*),coalesce(sum(length(cast(body AS blob))+length(cast(draft AS blob))),0) FROM intel_articles WHERE digest!=''").Scan(&s.Articles, &s.ArticleBytes); err != nil {
		return s, err
	}
	for suffix, dst := range map[string]*int64{"": &s.Database, "-wal": &s.WAL, "-shm": &s.SHM} {
		info, err := os.Stat(l.path + suffix)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			return s, err
		}
		*dst = info.Size()
	}
	return s, nil
}

type snapshotFile struct {
	Name, Kind string
	Bytes      int64
	Created    time.Time
}

var snapshotPattern = regexp.MustCompile(`^wolf-(backup|restore)-[0-9]{8}-[0-9]{6}-[0-9a-f]{12}\.db$`)

func (l *lab) backupDir() string { return l.path + ".backups" }
func (l *lab) backupFiles() ([]snapshotFile, error) {
	out := []snapshotFile{}
	dir := l.backupDir()
	info, err := os.Lstat(dir)
	if errors.Is(err, os.ErrNotExist) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return nil, errors.New("invalid backup directory")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		parts := snapshotPattern.FindStringSubmatch(entry.Name())
		if parts == nil || !entry.Type().IsRegular() {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			return nil, err
		}
		if info.Mode().IsRegular() {
			out = append(out, snapshotFile{entry.Name(), parts[1], info.Size(), info.ModTime().UTC()})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Created.After(out[j].Created) })
	return out, nil
}

func verifySnapshot(path string) error {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return err
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if _, err = db.Exec("PRAGMA query_only=ON;PRAGMA trusted_schema=OFF"); err != nil {
		return err
	}
	var result string
	if err = db.QueryRow("PRAGMA integrity_check").Scan(&result); err != nil {
		return err
	}
	if result != "ok" {
		return errors.New("backup integrity check failed")
	}
	var count int
	return db.QueryRow("SELECT count(*) FROM sqlite_schema WHERE type='table' AND name IN ('comments','revisions') HAVING count(*)=2").Scan(&count)
}

func (l *lab) manageBackup(w http.ResponseWriter, r *http.Request) {
	var x struct{ Action, Name string }
	if !input(w, r, &x) {
		return
	}
	actor := l.auth.identity(r).ID
	dir := l.backupDir()
	files, err := l.backupFiles()
	if err != nil {
		internal(w, err)
		return
	}
	name := x.Name
	source := l.path
	switch x.Action {
	case "create":
		if name != "" {
			fail(w, 400, "Do not specify a destination")
			return
		}
	case "restore", "verify", "download":
		exists := false
		for _, f := range files {
			if f.Name == name {
				exists = true
				break
			}
		}
		if !exists {
			fail(w, 404, "Snapshot not found")
			return
		}
		source = filepath.Join(dir, name)
		if err := verifySnapshot(source); err != nil {
			_, _ = l.db.Exec(auditInsert, actor, "backup.invalid", name, "Integrity check failed")
			fail(w, 422, "整合性検査に失敗しました。")
			return
		}
	default:
		fail(w, 400, "Unknown snapshot action")
		return
	}
	detail := "Integrity check passed"
	if x.Action == "create" || x.Action == "restore" {
		if err := os.MkdirAll(dir, 0700); err != nil {
			internal(w, err)
			return
		}
		kind := "backup"
		if x.Action == "restore" {
			kind = "restore"
			detail = "Copy of " + name
		}
		var b [6]byte
		rand.Read(b[:])
		name = fmt.Sprintf("wolf-%s-%s-%x.db", kind, time.Now().UTC().Format("20060102-150405"), b)
		dst := filepath.Join(dir, name)
		// Never replace a database. Incomplete copies stay out of the list.
		tmp := dst + ".partial"
		if err := backup(source, tmp); err != nil {
			if !errors.Is(err, os.ErrExist) {
				os.Remove(tmp)
			}
			internal(w, err)
			return
		}
		if err := os.Rename(tmp, dst); err != nil {
			os.Remove(tmp)
			internal(w, err)
			return
		}
	}
	if _, err := l.db.Exec(auditInsert, actor, "backup."+x.Action, name, detail); err != nil {
		internal(w, err)
		return
	}
	if x.Action == "download" {
		f, err := os.Open(source)
		if err != nil {
			internal(w, err)
			return
		}
		defer f.Close()
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Disposition", "attachment; filename="+name)
		http.ServeContent(w, r, name, time.Time{}, f)
		return
	}
	send(w, 200, map[string]string{"Name": name, "Folder": filepath.Base(dir)})
}
