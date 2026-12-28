package main

import (
	"encoding/json"
	"net/http/httptest"
	"net/netip"
	"strconv"
	"strings"
	"testing"
)

func fixtureArticle(t *testing.T, l *lab, tail string) int64 {
	t.Helper()
	tx, e := l.db.Begin()
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	d := intelDoc{Title: "Fictional article", Source: "Feed", URL: "https://example.org/training", Summary: "Short", bodyStatus: "feed",
		body: "Case Study 1\nFictional organization. An incident at a US-based organization included MFA fatigue and a residential proxy network.\nCase Study 2\nA financial institution was targeted by a phishing message on a messaging app.\n" + tail}
	if _, e = saveDocs(tx, "google", "test", []intelDoc{d}); e != nil {
		t.Fatal(e)
	}
	var id int64
	if e = tx.QueryRow("SELECT max(id) FROM intel_docs WHERE provider='google'").Scan(&id); e != nil {
		t.Fatal(e)
	}
	if e = tx.Commit(); e != nil {
		t.Fatal(e)
	}
	return id
}
func TestArticleBoundary(t *testing.T) {
	for _, s := range []string{"https://www.jpcert.or.jp/at/2026/at260042.html", "https://www.jpcert.or.jp/wr/2026/wr261223.html#1"} {
		if _, _, ok := articleLocation("jpcert", s); !ok {
			t.Errorf("valid path rejected")
		}
	}
	for _, s := range []string{"https://example.org/page", "http://www.jpcert.or.jp/at/2026/at260042.html", "https://www.jpcert.or.jp/wr/2026/wr261223.html", "https://www.jpcert.or.jp/at/2026/at260042.html?x=1", "https://www.jpcert.or.jp/at/2026/%61t260042.html", "https://www.jpcert.or.jp:8443/at/2026/at260042.html"} {
		if _, _, ok := articleLocation("jpcert", s); ok {
			t.Fatal("unexpected URL accepted")
		}
	}
	for _, s := range []string{"127.0.0.1", "10.5.0.1", "::ffff:192.168.1.1", "fd00::2", "fe80::1", "100.64.0.2", "::1", "192.0.2.1", "169.254.0.1", "64:ff9b::1"} {
		if publicIP(netip.MustParseAddr(s)) {
			t.Fatal("nonpublic address")
		}
	}
	s := articleText([]byte(`<nav>ignore</nav><article><h3><a name="1">one</a></h3><p>detail</p><script>ignore</script><h3><a name="2">two</a></h3><pre>other</pre></article>`), "1", false)
	if s != "one\ndetail" {
		t.Fatalf("weekly section %q", s)
	}
}
func TestArticleDraft(t *testing.T) {
	l := testIntel(t)
	id := fixtureArticle(t, l, "")
	if fixtureArticle(t, l, "") != id {
		t.Fatal("duplicate version")
	}
	path := "intel/articles/" + strconv.FormatInt(id, 10)
	req := func(role, method, path, body string, status int) []byte {
		return intelRequest(t, l, role, method, path, body, -1, status)
	}
	req("", "GET", path, "", 401)
	var got articleResult
	if e := json.Unmarshal(req("viewer", "GET", path, "", 200), &got); e != nil {
		t.Fatal(e)
	}
	if got.Digest != hashBytes([]byte(got.Body)) || len(got.Doc.Events) != 2 {
		t.Fatal("missing text/draft")
	}
	for _, v := range got.Doc.Events {
		if v.Adversary.Kind != "unknown" || v.Capability.Kind != "hypothesis" || len(v.Capability.Evidence) == 0 || v.Victim.Kind != "hypothesis" || v.Timestamp != "" {
			t.Fatal("unsupported attribution, date or event")
		}
	}
	if !strings.Contains(string(req("viewer", "GET", "intel?q=Fictional%20organization", "", 200)), "Fictional article") {
		t.Fatal("full-text lookup failed")
	}
	body := `{"Digest":"` + got.Digest + `"}`
	req("viewer", "POST", path+"/case", body, 403)
	req("analyst", "POST", path+"/case", `{"Digest":"other"}`, 409)
	req("analyst", "POST", path+"/case", body, 201)
	req("analyst", "POST", path+"/case", body, 409)
	req("viewer", "GET", "cases/"+got.Doc.ID, "", 200)
	if fixtureArticle(t, l, "Correction") == id {
		t.Fatal("body-only revision lost")
	}
	var old articleResult
	json.Unmarshal(req("viewer", "GET", path, "", 200), &old)
	if !old.Exists || old.Digest != got.Digest {
		t.Fatal("citation changed")
	}
}
func TestArticleEnrichmentRefresh(t *testing.T) {
	l := testIntel(t)
	tx0, e := l.db.Begin()
	if e != nil {
		t.Fatal(e)
	}
	defer tx0.Rollback()
	if _, e = saveDocs(tx0, "jpcert", "test", []intelDoc{{Title: "Report without identifiers", Source: "Feed", bodyStatus: "page", body: "A routine status update."}}); e != nil {
		t.Fatal(e)
	}
	if e = tx0.Commit(); e != nil {
		t.Fatal(e)
	}
	id := fixtureArticle(t, l, "References in body CVE-2000-1000 and T1234.")
	wanted, e := l.trackedCVEs()
	if e != nil || !wanted["CVE-2000-1000"] {
		t.Fatalf("EPSS does not cover RSS articles: %v", e)
	}
	read := func() articleResult {
		var a articleResult
		if e := json.Unmarshal(intelRequest(t, l, "viewer", "GET", "intel/articles/"+strconv.FormatInt(id, 10), "", -1, 200), &a); e != nil {
			t.Fatal(e)
		}
		return a
	}
	before := read()
	if len(before.Matches) != 0 {
		t.Fatal("unexpected reference")
	}
	tx, e := l.db.Begin()
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	for source, term := range map[string]string{"attack": "T1234", "kev": "CVE-2000-1000", "epss": "CVE-2000-1000"} {
		if _, e := saveDocs(tx, source, "test", []intelDoc{{Source: source, Title: term + " · example", Terms: []string{term}}}); e != nil {
			t.Fatal(e)
		}
	}
	if e = tx.Commit(); e != nil {
		t.Fatal(e)
	}
	after := read()
	if len(after.Matches) != 3 || after.Digest != before.Digest {
		t.Fatalf("reference refresh failed: %d", len(after.Matches))
	}
}
func TestRejectedFeedBody(t *testing.T) {
	docs := []intelDoc{{URL: "https://example.org/item", body: strings.Repeat("sample", 125)}}
	if e := prepareArticles(t.Context(), "google", docs); e != nil || docs[0].body != "" || docs[0].bodyStatus != "unapproved" {
		t.Fatal("unapproved article accepted")
	}
}
func TestEvidenceThreshold(t *testing.T) {
	for _, s := range []string{"A financial institution reported no evidence of phishing links during the incident.", "Mitigation\nA financial institution was targeted by phishing links.", "検知できなかった。", "CVE-2000-1000"} {
		if len(derive(1, intelDoc{body: s}, "").Doc.Events) != 0 {
			t.Fatal("unsupported assertion")
		}
	}
	d := derive(1, intelDoc{body: "国内企業で標的型メールによる侵害を確認。"}, "")
	if len(d.Doc.Events) != 1 || d.Doc.Events[0].Infrastructure.Kind != "unknown" {
		t.Fatal("Japanese evidence")
	}
}
func TestSecureDefaults(t *testing.T) {
	t.Setenv("WOLF_DESKTOP", "")
	t.Setenv("WOLF_USERS", "1:admin")
	t.Setenv("WOLF_TOKEN", strings.Repeat("x", 40))
	t.Setenv("GITHUB_CLIENT_ID", "demo")
	t.Setenv("GITHUB_CLIENT_SECRET", "demo")
	t.Setenv("WOLF_ORIGIN", "https://test.invalid")
	if _, e := newAuth(); e == nil {
		t.Fatal("mixed authentication")
	}
	t.Setenv("WOLF_TOKEN", "")
	for _, s := range []string{"https://test.invalid/path", "https://test.invalid?q=1", "https://"} {
		t.Setenv("WOLF_ORIGIN", s)
		if _, e := newAuth(); e == nil {
			t.Fatal("bad origin")
		}
	}
	w := httptest.NewRecorder()
	testIntel(t).handler().ServeHTTP(w, httptest.NewRequest("GET", "/health", nil))
	csp := w.Header().Get("Content-Security-Policy")
	if !strings.Contains(csp, "script-src 'sha256-") || strings.Contains(csp, "unsafe-eval") {
		t.Fatal("unsafe script policy")
	}
}
