package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func intelRequest(t *testing.T, l *lab, role, method, path, body string, rev, status int) []byte {
	t.Helper()
	r := httptest.NewRequest(method, "/api/v1/"+path, strings.NewReader(body))
	if role == "admin" {
		r.Header.Set("Authorization", "Bearer "+l.auth.local)
	} else if role != "" {
		r.AddCookie(&http.Cookie{Name: "__Host-wolf-session", Value: role})
	}
	if rev >= 0 {
		r.Header.Set("If-Match", fmt.Sprintf("\"%d\"", rev))
	}
	r.Header.Set("X-Wolf", "1")
	w := httptest.NewRecorder()
	l.handler().ServeHTTP(w, r)
	if w.Code != status {
		t.Fatalf("%s %s want %d got %d %s", method, path, status, w.Code, truncate(w.Body.String(), 400))
	}
	return w.Body.Bytes()
}
func TestIntelAuthorizationAndVersions(t *testing.T) {
	l := testIntel(t)
	req := func(role, method, path, b string, want int) []byte {
		return intelRequest(t, l, role, method, path, b, -1, want)
	}
	req("", "GET", "intel", "", 401)
	req("viewer", "POST", "intel/import", "[]", 403)
	req("analyst", "GET", "admin/feeds", "", 403)
	req("analyst", "POST", "admin/feeds/google", "", 403)
	req("admin", "POST", "admin/feeds/unknown", "", 404)
	cfg := `{"Enabled":true,"Minutes":120,"Version":1}`
	req("admin", "PUT", "admin/feeds/kev", cfg, 204)
	req("admin", "PUT", "admin/feeds/kev", cfg, 409)
	req("admin", "PUT", "admin/feeds/kev", `{"Enabled":true,"Minutes":1,"Version":2}`, 422)
	c := `Title,Source,URL,Published,Summary,Terms
Research,Example,https://EXAMPLE.org/report?utm_medium=x,2025-01-02,Alpha,BILLING.EXAMPLE.ORG.|Sample
`
	req("analyst", "POST", "intel/import?format=csv", c+",broken", 400)
	req("analyst", "POST", "intel/import", `[{"Title":"One","Source":"AA"},{"Title":"Two","Source":"BB","URL":"javascript:foo"}]`, 422)
	req("analyst", "POST", "intel/import", `[{"Title":"One","Source":"AA","File":"bogus"}]`, 422)
	if !bytes.Contains(req("viewer", "GET", "intel", "", 200), []byte(`"Total":0`)) {
		t.Fatal("partial import")
	}
	req("analyst", "POST", "intel/import?format=csv", c, 200)
	again := req("analyst", "POST", "intel/import", `[{"Title":"Research","Source":"Example","Published":"2025-01-02","URL":"https://example.org/report","Summary":"Alpha","Terms":["sample","billing.example.org"]}]`, 200)
	if !bytes.Contains(again, []byte(`"Added":0`)) {
		t.Fatalf("dedup %s", again)
	}
	req("analyst", "POST", "intel/import?format=csv", strings.Replace(c, "Alpha", "Beta", 1), 200)
	for path, want := range map[string]int{"intel": 1, "intel?versions=all": 2, "intel?q=alpha": 0, "intel?q=BETA&provider=manual": 1} {
		var got struct{ Total int }
		json.Unmarshal(req("viewer", "GET", path, "", 200), &got)
		if got.Total != want {
			t.Errorf("%s total %d", path, got.Total)
		}
	}
	pdf := []byte("%PDF-1.4\n%%EOF")
	f := fmt.Sprintf(`{"Doc":{"Title":"Example","Source":"Lab"},"PDF":"%s"}`, base64.StdEncoding.EncodeToString(pdf))
	req("analyst", "POST", "intel/import?format=pdf", f, 200)
	req("analyst", "POST", "intel/import?format=pdf", f, 200)
	req("", "GET", "intel/files/"+hashBytes(pdf), "", 401)
	if !bytes.Equal(req("viewer", "GET", "intel/files/"+hashBytes(pdf), "", 200), pdf) {
		t.Fatal("PDF mismatch")
	}
}
func TestCitationDoesNotSeedUnrelatedMatches(t *testing.T) {
	l := testIntel(t)
	seed := `{"ID":"example","Title":"Alias test","Status":"review","Entities":[{"ID":"name","Name":"Group A","Kind":"threat-actor","Aliases":["Example alias"]}]}`
	intelRequest(t, l, "analyst", "PUT", "cases/example", seed, 0, 200)
	imported := `[{"Title":"Group","Source":"Reference","Terms":["example alias"],"Summary":"[Group](https://reference.example/groups/one) mentions T1234."},{"Title":"Unrelated","Source":"Reference","Summary":"[Other](https://reference.example/groups/two) T1234"}]`
	intelRequest(t, l, "analyst", "POST", "intel/import", imported, -1, 200)
	check := func() {
		t.Helper()
		var report intelAnalysis
		if e := json.Unmarshal(intelRequest(t, l, "analyst", "GET", "intel/analysis/example", "", -1, 200), &report); e != nil {
			t.Fatal(e)
		}
		if len(report.Candidates) != 1 || report.Candidates[0].Title != "Group" {
			t.Fatalf("citation expanded matches: %+v", report.Candidates)
		}
	}
	check()
	intelRequest(t, l, "analyst", "POST", "intel/review/example", `{"Ref":"doc/1","Decision":"accepted"}`, 1, 200)
	check()
	_, terms := indexNames(Case{Evidence: []Evidence{{Excerpt: "reference.example", Provenance: "case/a/3"}, {Excerpt: "sample.example"}}})
	if terms["reference.example"] || !terms["sample.example"] {
		t.Fatal("incorrect evidence scope")
	}
}
func TestTimelineAndReview(t *testing.T) {
	l := testIntel(t)
	req := func(method, path, b string, rev, want int) []byte {
		return intelRequest(t, l, "analyst", method, path, b, rev, want)
	}
	for _, file := range []string{"tutorial", "case"} {
		b, e := os.ReadFile("examples/" + file + ".json")
		if e != nil {
			t.Fatal(e)
		}
		var c Case
		if e = json.Unmarshal(b, &c); e != nil {
			t.Fatal(e)
		}
		if c.ID == "demo" {
			c.Entities[1].Name = "example alias"
			c.Entities[1].Aliases = []string{"Billing.Example.ORG."}
			c.Events[0].Result = "unknown"
		}
		b, _ = json.Marshal(c)
		req("PUT", "cases/"+c.ID, string(b), 0, 200)
	}
	if _, e := l.db.Exec("UPDATE revisions SET at='2026-12-01 02:00:00'"); e != nil {
		t.Fatal(e)
	}
	req("POST", "intel/import", `[{"Title":"Match","Source":"Demo","Terms":["billing.example.org"]},{"Title":"New","Source":"Demo","Terms":["invoice lure"],"Published":"2027-01-01"},{"Title":"Unrelated","Source":"Demo","Terms":["elsewhere"]}]`, -1, 200)
	if _, e := l.db.Exec("UPDATE intel_docs SET acquired='2026-12-02T00:00:00Z'"); e != nil {
		t.Fatal(e)
	}
	read := func(q string) intelAnalysis {
		var out intelAnalysis
		if e := json.Unmarshal(req("GET", "intel/analysis/training"+q, "", -1, 200), &out); e != nil {
			t.Fatal(e)
		}
		return out
	}
	req("GET", "intel/analysis/training?asOf=bad", "", -1, 400)
	req("GET", "intel/analysis/training?asOf=2026-11-30", "", -1, 404)
	early := read("?asOf=2026-12-01")
	if len(early.Events) != 2 || len(early.Candidates) != 1 {
		t.Fatalf("early %d / %d", len(early.Events), len(early.Candidates))
	}
	later := read("?asOf=2026-12-03")
	if len(later.Events) != 3 || later.SharedEvents != 1 || later.HistoryCases != 1 || len(later.Candidates) != 2 || later.Last != "2026-12-02T03:00:00Z" {
		t.Fatalf("timeline %+v", later)
	}
	focus := read("?entity=app")
	if len(focus.Events) != 1 || focus.Events[0].ID != "E02" || len(focus.Candidates) != 0 {
		t.Fatalf("focus %+v", focus)
	}
	req("GET", "intel/analysis/training?entity=unknown", "", -1, 404)
	accept := `{"Ref":"doc/1","Decision":"accepted","Reason":"checked"}`
	intelRequest(t, l, "viewer", "POST", "intel/review/training", accept, 1, 403)
	req("POST", "intel/review/training", accept, 0, 412)
	req("POST", "intel/review/training", accept, 1, 200)
	req("POST", "intel/review/training", accept, 2, 409)
	req("POST", "intel/review/training", `{"Ref":"case/demo/1","Decision":"rejected"}`, 1, 412)
	req("POST", "intel/review/training", `{"Ref":"case/demo/1","Decision":"rejected"}`, 2, 200)
	now := read("")
	if now.Rev != 2 || now.Reviews["case/demo/1"].Decision != "rejected" || now.Reviews["doc/1"].Evidence == "" {
		t.Fatal("review persistence")
	}
	var got Case
	if e := json.Unmarshal(req("GET", "cases/training", "", -1, 200), &got); e != nil {
		t.Fatal(e)
	}
	if len(got.Evidence) != 4 || !strings.Contains(got.Evidence[3].Provenance, "doc/1") || len(got.Relationships) != 4 {
		t.Fatal("evidence or graph modified unexpectedly")
	}
}
func TestScheduledCollectionAndRestore(t *testing.T) {
	l := testIntel(t)
	// Empty tracked CVE list is a valid, entirely local EPSS pass.
	intelRequest(t, l, "admin", "PUT", "admin/feeds/epss", `{"Enabled":true,"Minutes":1440,"Version":1}`, -1, 204)
	l.scheduleFeeds()
	deadline := time.Now().Add(3 * time.Second)
	for {
		var status string
		if e := l.db.QueryRow("SELECT status FROM intel_jobs WHERE actor='scheduler' AND source='epss'").Scan(&status); e == nil && status == "done" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("scheduler did not finish", status)
		}
		time.Sleep(10 * time.Millisecond)
	}
	intelRequest(t, l, "admin", "POST", "intel/import", `[{"Title":"Trial","Source":"Lab"}]`, -1, 200)
	dst := filepath.Join(t.TempDir(), "copy.db")
	if err := backup(l.path, dst); err != nil {
		t.Fatal(err)
	}
	other, err := open(dst, &auth{local: strings.Repeat("b", 40)})
	if err != nil {
		t.Fatal(err)
	}
	defer other.close()
	resp := intelRequest(t, other, "admin", "GET", "intel", "", -1, 200)
	if !bytes.Contains(resp, []byte("Trial")) {
		t.Fatal("backup lost source")
	}
}

func TestSimultaneousReviews(t *testing.T) {
	l := testIntel(t)
	body, err := os.ReadFile("examples/tutorial.json")
	if err != nil {
		t.Fatal(err)
	}
	intelRequest(t, l, "admin", "PUT", "cases/training", string(body), 0, 200)
	intelRequest(t, l, "admin", "POST", "intel/import", `[{"Title":"Trial","Source":"Lab"}]`, -1, 200)
	results := make(chan int, 2)
	h := l.handler()
	for range 2 {
		go func() {
			r := httptest.NewRequest("POST", "/api/v1/intel/review/training", strings.NewReader(`{"Ref":"doc/1","Decision":"accepted"}`))
			r.Header.Set("Authorization", "Bearer "+l.auth.local)
			r.Header.Set("X-Wolf", "1")
			r.Header.Set("If-Match", `"1"`)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			results <- w.Code
		}()
	}
	a, b := <-results, <-results
	if min(a, b) != 200 || max(a, b) != 412 {
		t.Fatalf("concurrent responses %d and %d", a, b)
	}
}

func TestCollectorParsers(t *testing.T) {
	rss := `<rdf:RDF><item><title>更新</title><dc:date>2026-12-01T13:23+09:00</dc:date><link>https://example.org/1</link></item></rdf:RDF>`
	items, e := readRSS(strings.NewReader(rss), "Test")
	if e != nil || len(items) != 1 || items[0].normalize() != nil || items[0].Published != "2026-12-01T04:23:00Z" {
		t.Fatal("RDF")
	}
	data := "#model_version:test,score_date:2026-12-02T00:00:00Z\ncve,epss,percentile\nCVE-2000-1000,0.05,0.56\nCVE-2000-2000,0.2,0.9\n"
	items, e = readEPSS(strings.NewReader(data), map[string]bool{"CVE-2000-1000": true})
	if e != nil || len(items) != 1 || !strings.Contains(items[0].Title, "0.05") {
		t.Fatal("EPSS filter")
	}
	stix := `{"objects":[{"type":"intrusion-set","name":"Example","id":"a","aliases":["Alias"],"external_references":[{"source_name":"mitre-attack","external_id":"G0001"}]},{"type":"attack-pattern","name":"Concept","id":"b","external_references":[{"source_name":"mitre-attack","external_id":"T1000"}]},{"type":"relationship","source_ref":"a","target_ref":"b","relationship_type":"uses"},{"type":"tool","id":"old","revoked":true}]}`
	items, e = readAttack(strings.NewReader(stix))
	if e != nil || len(items) != 2 || items[0].Related[0] != "T1000" || items[0].Terms[2] != "Alias" {
		t.Fatal("STIX")
	}
}
