package main

import (
	"encoding/json"
	"strconv"
	"strings"
	"testing"
)

// Small deterministic controls, not an independent estimate of field accuracy.
// The expected label is whether this passage supports a *draft*, not attribution.
var draftControls = []struct {
	text string
	yes  bool
}{
	{"A university was targeted by voice phishing.", true},
	{"An incident at a financial institution involved stolen credentials.", true},
	{"A hospital was targeted by ransomware.", true},
	{"The team observed UNC9999 exploiting a vulnerability.", true},
	{"企業の従業員を狙った攻撃で電話によるフィッシングを確認した。", true},
	{"国内組織を標的とした攻撃で情報窃取が確認された。", true},
	{"国内企業で標的型メールによる侵害を確認。", true},
	{"A financial institution reported no evidence of phishing links. A hospital was targeted by ransomware.", true},
	{"A university was targeted in the incident. The attacker deployed ransomware.", true},
	{"An incident at a university involved a supply chain compromise.", true},
	{"An intrusion was investigated by analysts. The affected organizations reported a data theft extortion campaign.", true},
	{"政府機関でマルウェアに感染した被害を確認しました。", true},

	{"A university was never targeted by ransomware.", false},
	{"A financial institution reported no evidence of phishing links in the incident.", false},
	{"In this exercise a hospital was targeted by ransomware.", false},
	{"A hospital could be targeted by ransomware.", false},
	{"A hospital published guidance about ransomware.", false},
	{"A university published a guide.\nInvestigators responded to a ransomware incident.", false},
	{"A university issued a notice. In an unrelated case someone deployed ransomware.", false},
	{"A hospital was targeted. Another report discusses ransomware.", false},
	{"The team detected active exploitation. The company provided an update.", false},
	{"A vendor reported a vulnerability affecting a hospital.", false},
	{"A report on the number of known exploited vulnerabilities affecting a university.", false},
	{"A financial institution was targeted in a simulation using phishing links.", false},
	{"国内企業でランサムウェアの被害は確認されていません。", false},
	{"大学で不正アクセスを受けた場合、ランサムウェアに感染する可能性があります。", false},
	{"国内組織を標的とした攻撃による情報窃取は未確認です。", false},
	{"対策\n金融機関を狙った攻撃でランサムウェアの被害を確認。", false},
	{"An incident at a university was investigated.\nRecommendations\nRansomware is a risk.", false},
	{"The product bulletin mentions CVE-2000-1000 and several hospitals.", false},
}

func TestDraftControls(t *testing.T) {
	for i, c := range draftControls {
		x := derive(1, intelDoc{Title: "Control", body: c.text}, "")
		if got := len(x.Doc.Events) > 0; got != c.yes {
			t.Errorf("control %d: want draft=%v, got %s", i, c.yes, x.Screening)
		}
		for _, e := range x.Doc.Evidence {
			if !strings.Contains(c.text, e.Excerpt) {
				t.Errorf("control %d: evidence not verbatim", i)
			}
		}
	}
}
func TestScopedEvidence(t *testing.T) {
	for _, text := range []string{
		"Acme reports active exploitation of a vulnerability.",
		"脆弱性を悪用した攻撃を観測しています。",
		"The vendor confirmed exploitation in the wild.",
	} {
		d := derive(3, intelDoc{Title: "Advisory", body: text}, "")
		if d.Screening != "partial" || d.LeadExcerpt == "" || len(d.Doc.Events) > 0 || len(d.Doc.Entities) > 0 {
			t.Fatalf("unsupported draft: %s", d.Screening)
		}
	}
	d := derive(3, intelDoc{Title: "Report", body: "A hospital was targeted by ransomware. Industry group RANDOM TEAM issued a statement."}, "")
	if len(d.Doc.Events) != 1 || d.Doc.Events[0].Adversary.Kind != "unknown" {
		t.Fatal("reporter mistaken for actor")
	}
	d = derive(3, intelDoc{Title: "Report", body: "Both UNC9995 and UNC9996 targeted a university with ransomware."}, "")
	if len(d.Doc.Events) != 1 || d.Doc.Events[0].Adversary.Kind != "unknown" {
		t.Fatal("ambiguous actor")
	}
	d = derive(3, intelDoc{Title: "Report", body: "A hospital was targeted by ransomware. A university was not affected."}, "")
	if len(d.Doc.Events) != 1 || d.Doc.Entities[1].Name != "医療機関" {
		t.Fatal("wrong victim")
	}
}

func TestRefreshArticleRules(t *testing.T) {
	l := testIntel(t)
	first := fixtureArticle(t, l, "")
	second := fixtureArticle(t, l, "Correction")
	if _, e := l.db.Exec("UPDATE intel_articles SET rules='diamond-1'"); e != nil {
		t.Fatal(e)
	}
	path := "intel/articles/" + strconv.FormatInt(first, 10)
	var original articleResult
	if e := json.Unmarshal(intelRequest(t, l, "viewer", "GET", path, "", -1, 200), &original); e != nil {
		t.Fatal(e)
	}
	intelRequest(t, l, "analyst", "POST", path+"/case", `{"Digest":"`+original.Digest+`","Rules":"diamond-1"}`, -1, 201)
	if _, e := l.db.Exec("UPDATE intel_articles SET draft='{}' WHERE doc=?", second); e != nil {
		t.Fatal(e)
	}
	for range 2 {
		if e := l.refreshDrafts(); e != nil {
			t.Fatal(e)
		}
	}
	for id, want := range map[int64]string{first: "diamond-1", second: rulesVersion} {
		var got, screen string
		if e := l.db.QueryRow("SELECT rules,json_extract(draft,'$.Screening') FROM intel_articles WHERE doc=?", id).Scan(&got, &screen); e != nil || got != want || screen != "draft" {
			t.Fatal("refresh conflict", e, got)
		}
	}
	var after articleResult
	path = "intel/articles/" + strconv.FormatInt(second, 10)
	if e := json.Unmarshal(intelRequest(t, l, "viewer", "GET", path, "", -1, 200), &after); e != nil {
		t.Fatal(e)
	}
	if after.Digest != hashBytes([]byte(after.Body)) || after.Exists {
		t.Fatal("overwrote evidence or created case")
	}
	intelRequest(t, l, "analyst", "POST", path+"/case", `{"Digest":"`+after.Digest+`","Rules":"diamond-1"}`, -1, 409)
	for k, count := range map[string]int{"draft": 1, "partial": 0, "no_signal": 0, "no_method": 0} {
		var out struct {
			Total int
			Items []intelItem
		}
		if e := json.Unmarshal(intelRequest(t, l, "viewer", "GET", "intel?screening="+k, "", -1, 200), &out); e != nil || out.Total != count {
			t.Fatal("screening filter", k, out.Total, e)
		}
	}
	intelRequest(t, l, "viewer", "GET", "intel?screening=invalid", "", -1, 400)
}
