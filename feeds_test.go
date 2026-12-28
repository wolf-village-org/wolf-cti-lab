package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func testIntel(t *testing.T) *lab {
	t.Helper()
	dir, e := os.MkdirTemp(t.TempDir(), "wolf-test-")
	if e != nil {
		t.Fatal(e)
	}
	l, e := open(filepath.Join(dir, "check.db"), &auth{local: strings.Repeat("a", 40), sessions: map[string]session{"viewer": {user{"1", "viewer"}, time.Now().Add(time.Hour)}, "analyst": {user{"2", "analyst"}, time.Now().Add(time.Hour)}}})
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(l.close)
	return l
}
func TestLiveCollectors(t *testing.T) {
	if os.Getenv("WOLF_LIVE_TEST") != "1" {
		t.Skip("opt in to public feed downloads")
	}
	l := testIntel(t)
	for id, s := range feedDefs {
		t.Run(id, func(t *testing.T) {
			docs, e := fetchFeed(t.Context(), id, s, map[string]bool{"CVE-2021-44228": true})
			if e != nil || len(docs) == 0 {
				t.Fatalf("fetch %d %v", len(docs), e)
			}
			tx, e := l.db.Begin()
			if e != nil {
				t.Fatal(e)
			}
			defer tx.Rollback()
			n, e := saveDocs(tx, id, "test", docs)
			if e != nil {
				t.Fatal(e)
			}
			t.Log(id, len(docs), n)
			if id == "google" || id == "jpcert" {
				var rows, bodies, events int
				if e = tx.QueryRow("SELECT count(*),sum(body<>''),coalesce(sum(json_array_length(draft,'$.Doc.Events')),0) FROM intel_articles").Scan(&rows, &bodies, &events); e != nil {
					t.Fatal(e)
				}
				t.Logf("%d articles / %d bodies / %d draft events", rows, bodies, events)
				if rows != n || bodies == 0 {
					t.Fatal("missing article text")
				}
				for _, d := range docs {
					if strings.HasSuffix(d.URL, "#1") {
						t.Log("weekly item", d.bodyStatus, len(d.body))
					}
					if strings.HasPrefix(d.Title, "COLD RELIC") {
						s := derive(1, d, "test")
						for _, v := range s.Doc.Entities {
							t.Log(v.ID, v.Name)
						}
					}
				}
			}
		})
	}
}
