package main

import (
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"os"
	"testing"

	"wolf.local/lab/packages/diamond"
)

func TestInferenceEvidence(t *testing.T) {
	raw, err := os.ReadFile("examples/tutorial.json")
	if err != nil {
		t.Fatal(err)
	}
	var c Case
	if err = json.Unmarshal(raw, &c); err != nil {
		t.Fatal(err)
	}
	in := inferenceInput{Mode: "match", Left: c.Events[0].ID, Right: c.Events[1].ID, Role: "Infrastructure"}
	check := func(want diamond.Verdict, n uint64) {
		t.Helper()
		out, err := evaluate(c, 3, in)
		if err != nil || out.Verdict != want || out.Matches != n || out.Revision != 3 {
			t.Fatal(out, err)
		}
	}
	check(diamond.Necessary, 1)
	in.Role = "Victim"
	check(diamond.Refuted, 1)
	in.Role = "Adversary"
	check(diamond.Open, 1)
	in.Role = "Infrastructure"
	in.Exclude = []string{"EV-01"}
	check(diamond.Open, 0)
	in.Exclude = nil
	c.Events[1].Infrastructure.Kind = "inferred"
	check(diamond.Open, 0)
	in.Inferred = true
	check(diamond.Necessary, 1)
	c.Events[1].Infrastructure.Kind = "hypothesis"
	check(diamond.Open, 0)
	c.Events[1].Infrastructure.Kind = "observed"
	c.Events[0].Infrastructure.Entities = []string{"domain", "sales"}
	check(diamond.Refuted, 0)
	c.Events[1].Infrastructure.Entities = []string{"sales", "domain"}
	check(diamond.Necessary, 1)
	for _, score := range []int{79, 80} {
		threshold := 80
		g := in
		g.Mode = "group"
		g.Confidence = &score
		g.Threshold = &threshold
		out, err := evaluate(c, 3, g)
		if err != nil || out.Assigned == nil || *out.Assigned != (score >= threshold) {
			t.Fatal(out, err)
		}
	}
	in.Mode = "feature"
	in.Right = ""
	in.Entity = "domain"
	check(diamond.Necessary, 0)
	in.Entity = "app"
	check(diamond.Refuted, 0)
	in.Entity = "nonexistent"
	if _, err := evaluate(c, 3, in); err == nil {
		t.Fatal("unknown entity accepted")
	}
}
func TestInferenceThread(t *testing.T) {
	c := Case{ID: "case", Events: []Event{{ID: "mail"}, {ID: "click"}, {ID: "scan"}, {ID: "network"}}}
	var m inferenceInput
	err := json.Unmarshal([]byte(`{"Mode":"thread","Left":"click","Gates":[{"From":"mail","To":"click","Mode":"required"},{"From":"mail","To":"scan","Mode":"required"},{"From":"click","To":"network","Mode":"alternative"},{"From":"scan","To":"network","Mode":"alternative"}]}`), &m)
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		verdict         diamond.Verdict
		n               int
		present, absent []string
	}{
		{diamond.Open, 8, nil, nil},
		{diamond.Open, 3, []string{"mail", "network"}, nil},
		{diamond.Open, 2, []string{"mail", "network", "scan"}, nil},
		{diamond.Necessary, 1, []string{"network"}, []string{"scan"}},
		{diamond.Refuted, 1, []string{"network"}, []string{"click"}},
		{diamond.Empty, 0, []string{"network"}, []string{"mail"}},
	} {
		m.Present, m.Absent = test.present, test.absent
		d, err := evaluate(c, 5, m)
		if err != nil || d.Verdict != test.verdict || d.Candidates != test.n || d.Yes != nil != (d.Positive > 0) || d.No != nil != (d.Positive < test.n) {
			t.Fatalf("%+v %v", d, err)
		}
	}
	m.Gates[0].From = "network"
	if _, err := evaluate(c, 5, m); err == nil {
		t.Fatal("circular prerequisite accepted")
	}
	c.Events = append(c.Events, make([]Event, 13)...)
	if _, err := evaluate(c, 5, m); err == nil {
		t.Fatal("oversized enumeration accepted")
	}
}
func TestInferenceReadOnly(t *testing.T) {
	l := testIntel(t)
	b, err := os.ReadFile("examples/tutorial.json")
	if err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 2; i++ {
		if _, err = l.db.Exec("INSERT INTO revisions(id,rev,actor,doc) VALUES('training',?,'local',?)", i, string(b)); err != nil {
			t.Fatal(err)
		}
	}
	for _, q := range []struct {
		rev, model string
		status     int
	}{
		{"1", `{"Mode":"thread","Left":"E01"}`, 200},
		{"", `{}`, 400}, {"1", `{"Unexpected":true}`, 400}, {"9", `{}`, 404}, {"1", `{"Left":"other"}`, 422},
	} {
		r := httptest.NewRequest("GET", "/api/v1/cases/training/inference?rev="+q.rev+"&model="+url.QueryEscape(q.model), nil)
		w := httptest.NewRecorder()
		r.SetPathValue("view", "inference")
		r.SetPathValue("id", "training")
		l.get(w, r)
		if w.Code != q.status {
			t.Fatal(w.Code, w.Body.String())
		}
		if w.Code == 200 {
			var d inferenceResult
			if json.Unmarshal(w.Body.Bytes(), &d) != nil || d.Revision != 1 || d.Case != "training" {
				t.Fatal(d)
			}
		}
	}
	path := "cases/training/inference?rev=1&model=" + url.QueryEscape(`{"Mode":"thread","Left":"E01"}`)
	intelRequest(t, l, "", "GET", path, "", -1, 401)
	intelRequest(t, l, "viewer", "GET", path, "", -1, 200)
	var n int
	if err = l.db.QueryRow("SELECT count(*) FROM revisions").Scan(&n); err != nil || n != 2 {
		t.Fatal(n, err)
	}
}
