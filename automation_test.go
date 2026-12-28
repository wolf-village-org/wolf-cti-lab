package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func autoExample(title, body string) intelDoc {
	return intelDoc{Title: title, Source: feedDefs["google"].Name, URL: "https://cloud.google.com/blog/topics/threat-intelligence/" + title + "/", bodyStatus: "feed", body: body}
}

const actorCases = "Case Study 1\nUNC1234 deployed ransomware in a US-based organization.\nCase Study 2\nDuring the second intrusion, UNC1234 targeted a US-based organization with voice phishing."

func autoCommand(t *testing.T, l *lab, role, body string) autoState {
	t.Helper()
	method := "POST"
	if body == "" {
		method = "GET"
	}
	var out autoState
	if e := json.Unmarshal(intelRequest(t, l, role, method, "automation", body, -1, 200), &out); e != nil {
		t.Fatal(e)
	}
	return out
}
func TestAutoFlow(t *testing.T) {
	l := testIntel(t)
	const enable = `{"Action":"configure","Version":1,"Enabled":true}`
	intelRequest(t, l, "viewer", "POST", "automation", enable, -1, 403)
	intelRequest(t, l, "analyst", "POST", "automation", enable, -1, 403)
	autoCommand(t, l, "admin", enable)
	intelRequest(t, l, "admin", "POST", "automation", enable, -1, 412)
	docs := []intelDoc{autoExample("study", actorCases), autoExample("judgment", "A hospital was targeted by ransomware."), autoExample("notice", "A new product was announced.")}
	for range 2 {
		if err := l.finishFeed(0, "google", "scheduler", docs); err != nil {
			t.Fatal(err)
		}
	}
	state := autoCommand(t, l, "viewer", "")
	if len(state.Items) != 3 || state.Items[0].Status != "inbox" || state.Items[1].Status != "review" || state.Items[2].Status != "auto" || state.Items[2].Version != 1 {
		t.Fatalf("bad routing %+v", state)
	}
	var c Case
	if err := json.Unmarshal(intelRequest(t, l, "viewer", "GET", "cases/RSS-1", "", -1, 200), &c); err != nil {
		t.Fatal(err)
	}
	if len(c.Events) != 2 || c.Events[0].Adversary.Kind != "inferred" || c.Events[1].Victim.Kind == "inferred" || c.Status != "draft" {
		t.Fatalf("unsafe promotion %+v", c.Events)
	}
	history := func() []struct{ Checks []autoCheck } {
		var out []struct{ Checks []autoCheck }
		if e := json.Unmarshal(intelRequest(t, l, "viewer", "GET", "automation/checks/RSS-1", "", -1, 200), &out); e != nil {
			t.Fatal(e)
		}
		return out
	}
	h := history()
	if len(h) != 1 || len(h[0].Checks) != 4 || h[0].Checks[0].Strict != "openQuestion" || h[0].Checks[0].Expanded != "necessary" || h[0].Checks[3].Expanded != "openQuestion" {
		t.Fatal(h)
	}
	c.Events[1].Adversary.Kind = "hypothesis"
	c.Notes = "human review"
	b, _ := json.Marshal(c)
	intelRequest(t, l, "analyst", "PUT", "cases/RSS-1", string(b), 1, 200)
	state = autoCommand(t, l, "admin", `{"Action":"run"}`)
	if state.Items[2].Revision != 2 || state.Items[2].Status != "manual" || history()[0].Checks[0].Expanded != "openQuestion" {
		t.Fatal(state)
	}
	dismiss := `{"Action":"dismiss","Doc":2,"Version":1}`
	intelRequest(t, l, "viewer", "POST", "automation", dismiss, -1, 403)
	autoCommand(t, l, "analyst", dismiss)
	intelRequest(t, l, "analyst", "POST", "automation", dismiss, -1, 412)
	state = autoCommand(t, l, "admin", `{"Action":"run"}`)
	if state.Items[1].Status != "dismissed" {
		t.Fatal(state)
	}
	autoCommand(t, l, "analyst", `{"Action":"reopen","Doc":2,"Version":2}`)
	state = autoCommand(t, l, "analyst", `{"Action":"draft","Doc":2,"Version":3}`)
	if state.Items[1].Status != "manual" || state.Items[1].Revision != 1 {
		t.Fatal(state)
	}
	if err := l.finishFeed(0, "google", "scheduler", []intelDoc{autoExample("study", "Correction. No evidence of ransomware.")}); err != nil {
		t.Fatal(err)
	}
	item := autoCommand(t, l, "admin", "").Items[0]
	if item.Previous != 1 || item.Status != "review" {
		t.Fatal(item)
	}
	intelRequest(t, l, "admin", "POST", "automation", `{"Action":"reopen","Doc":1,"Version":2,"Revision":2}`, -1, 412)
}
func TestAutoPauseAndDraft(t *testing.T) {
	l := testIntel(t)
	doc := autoExample("draft", actorCases)
	if err := l.finishFeed(0, "google", "scheduler", []intelDoc{doc}); err != nil {
		t.Fatal(err)
	}
	if len(autoCommand(t, l, "viewer", "").Items) != 0 {
		t.Fatal("ran while paused")
	}
	body := fmt.Sprintf(`{"Digest":%q,"Rules":%q}`, hashBytes([]byte(doc.body)), rulesVersion)
	intelRequest(t, l, "analyst", "POST", "intel/articles/1/case", body, -1, 201)
	a := autoCommand(t, l, "admin", `{"Action":"run"}`)
	if a.Enabled || len(a.Items) != 1 || a.Items[0].Revision != 2 {
		t.Fatal(a)
	}
	h := intelRequest(t, l, "viewer", "GET", "automation/checks/RSS-1", "", -1, 200)
	if strings.Count(string(h), "Revision") != 2 {
		t.Fatal(string(h))
	}
}
func TestAutoPublisherMatch(t *testing.T) {
	for i, body := range []string{"UNC1234 exploited CVE-2024-1234 in a second campaign.", "UNC1234 exploited CVE-2024-1234.", "UNC1234 exploited CVE-2024-5678.", "UNC4567 exploited CVE-2024-1234.", "Reportedly UNC1234 exploited CVE-2024-1234."} {
		l := testIntel(t)
		a, b := autoExample("a", "UNC1234 exploited CVE-2024-1234."), autoExample("b", body)
		b.Source = feedDefs["jpcert"].Name
		b.URL = "https://www.jpcert.or.jp/at/2024/at240001.html"
		if e := l.finishFeed(0, "google", "scheduler", []intelDoc{a}); e != nil {
			t.Fatal(e)
		}
		if e := l.finishFeed(0, "jpcert", "scheduler", []intelDoc{b}); e != nil {
			t.Fatal(e)
		}
		state := autoCommand(t, l, "admin", `{"Action":"run"}`)
		if (len(state.Items[1].Related) > 0) != (i == 0) {
			t.Fatalf("publisher match %d: %+v", i, state)
		}
	}
}
func TestAutoEvidenceBoundaries(t *testing.T) {
	if !disputed("We ruled out UNC1234. The source was wrong.", "UNC1234") || !disputed("UNC1234 did not conduct the attack.", "UNC1234") || disputed("Some servers did not respond when targeted by UNC1234.", "UNC1234") {
		t.Fatal("denial scope")
	}
	for _, s := range []string{"UNC1234 reportedly deployed ransomware.", "UNC1234 targeted a hospital but UNC5678 deployed ransomware.", "UNC1234 did not target the organization.", "UNC1234 may have used ransomware.", "The team denied that UNC1234 deployed ransomware."} {
		if directActor(statement(s, s), "UNC1234") {
			t.Fatal(s)
		}
	}
	if statement("It is unlikely that "+strings.Repeat("a", 130)+" UNC1234 deployed ransomware.", "UNC1234 deployed ransomware") != "" {
		t.Fatal("clipped hedge accepted")
	}
}
