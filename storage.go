package main

import (
	"database/sql"
	"fmt"
	"net/http"
	"os"
)

func backup(src, dst string) error {
	if _, err := os.Stat(src); err != nil {
		return err
	}
	f, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	f.Close()
	db, err := sql.Open("sqlite", src)
	if err != nil {
		return err
	}
	defer db.Close()
	if _, err = db.Exec("VACUUM INTO ?", dst); err != nil {
		return err
	}
	copyDB, err := sql.Open("sqlite", dst)
	if err != nil {
		return err
	}
	defer copyDB.Close()
	var result string
	if err = copyDB.QueryRow("PRAGMA integrity_check").Scan(&result); err != nil {
		return err
	}
	if result != "ok" {
		return fmt.Errorf("backup integrity check: %s", result)
	}
	return nil
}
func (l *lab) stats(w http.ResponseWriter, r *http.Request) {
	var totals struct{ Cases, Entities, Relationships, Events, Threads, Groups, Hypotheses int }
	err := l.db.QueryRowContext(r.Context(), `SELECT count(*),
 coalesce(sum(json_array_length(doc,'$.Entities')),0),
 coalesce(sum(json_array_length(doc,'$.Relationships')),0),
 coalesce(sum(json_array_length(doc,'$.Events')),0),
 coalesce(sum(json_array_length(doc,'$.Threads')),0),
 coalesce(sum(json_array_length(doc,'$.Groups')),0),
 coalesce(sum(json_array_length(doc,'$.Hypotheses')),0)
 FROM revisions x WHERE rev=(SELECT max(rev) FROM revisions WHERE id=x.id)`).Scan(&totals.Cases, &totals.Entities, &totals.Relationships, &totals.Events, &totals.Threads, &totals.Groups, &totals.Hypotheses)
	if err != nil {
		internal(w, err)
		return
	}
	send(w, 200, totals)
}
