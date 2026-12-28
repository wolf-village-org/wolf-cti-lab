package main

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
)

type Evidence struct {
	ID, Source, Excerpt string
	Title, Date         string `json:",omitempty"`
	Provenance          string `json:",omitempty"`
}
type Position struct{ X, Y float64 }
type Entity struct {
	ID, Kind, Name string
	Aliases        []string
	Notes          string    `json:",omitempty"`
	Position       *Position `json:",omitempty"`
	Confidence     *int      `json:",omitempty"`
}
type Claim struct {
	Kind       string
	Confidence *int
	Evidence   []string
	Reason     string
}
type Relation struct {
	ID, From, To, Type string
	Claim
}
type Feature struct {
	Entities []string
	Claim
}
type Event struct {
	ID, Name, Timestamp, Phase, Result, Direction, Methodology, Resources string
	Description                                                           string `json:",omitempty"`
	Adversary, Capability, Infrastructure, Victim                         Feature
}
type Thread struct {
	ID, Name string
	Events   []string
	Claim
}
type Group struct {
	ID, Name string
	Threads  []string
	Claim
}
type Hypothesis struct {
	ID, Statement, Status string
	Title                 string `json:",omitempty"`
	Support, Counter      []string
}
type Report struct{ ID, Title, Status, Text, Date string }
type Case struct {
	ID, Title, Status, Assignee, Notes string
	Entities                           []Entity
	Evidence                           []Evidence
	Relationships                      []Relation
	Events                             []Event
	Threads                            []Thread
	Groups                             []Group
	Hypotheses                         []Hypothesis
	Reports                            []Report `json:",omitempty"`
}

var validID = regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9_.-]{0,95}$")

func blank(s string) bool { return strings.TrimSpace(s) == "" }
func (c Case) validate() error {
	if !validID.MatchString(c.ID) || blank(c.Title) || !slices.Contains([]string{"draft", "investigating", "review", "completed", "archived"}, c.Status) {
		return fmt.Errorf("invalid case ID, title or status")
	}
	if len(c.Entities) > 10000 || len(c.Relationships) > 50000 {
		return fmt.Errorf("graph exceeds limits")
	}
	ids := map[string]string{}
	var first error
	fail := func(s string) {
		if first == nil {
			first = fmt.Errorf("%s", s)
		}
	}
	add := func(id, k, name string) {
		if !validID.MatchString(id) || ids[id] != "" || blank(name) {
			fail("invalid or duplicate " + k + " " + id)
		}
		ids[id] = k
	}
	refs := func(xs []string, k string) {
		seen := map[string]bool{}
		for _, x := range xs {
			if ids[x] != k || seen[x] {
				fail("invalid or duplicate " + k + " reference " + x)
			}
			seen[x] = true
		}
	}
	check := func(q Claim) {
		if !slices.Contains([]string{"observed", "inferred", "hypothesis"}, q.Kind) {
			fail("missing or invalid assertion kind")
		}
		if q.Confidence != nil && (*q.Confidence < 0 || *q.Confidence > 100) {
			fail("confidence outside 0..100")
		}
		refs(q.Evidence, "evidence")
		if q.Kind != "hypothesis" && len(q.Evidence) == 0 {
			fail("observed/inferred assertions require evidence")
		}
		if q.Kind != "observed" && blank(q.Reason) {
			fail("inference or hypothesis requires reason")
		}
	}
	for _, x := range c.Evidence {
		add(x.ID, "evidence", x.Source)
		if _, err := time.Parse(time.RFC3339, x.Date); x.Date != "" && err != nil {
			fail("invalid evidence date")
		}
	}
	for _, x := range c.Entities {
		add(x.ID, "entity", x.Name)
		if x.Confidence != nil && (*x.Confidence < 0 || *x.Confidence > 100) {
			fail("confidence outside 0..100")
		}
		if p := x.Position; p != nil && (p.X < 0 || p.X > 716 || p.Y < 0 || p.Y > 328) {
			fail("entity position out of bounds")
		}
		if blank(x.Kind) {
			fail("missing entity kind")
		}
	}
	for _, x := range c.Relationships {
		add(x.ID, "relationship", x.Type)
		refs([]string{x.From, x.To}, "entity")
		check(x.Claim)
	}
	for _, x := range c.Events {
		add(x.ID, "event", x.Name)
		if x.Timestamp != "" {
			if _, err := time.Parse(time.RFC3339, x.Timestamp); err != nil {
				fail("timestamp must be RFC3339")
			}
		}
		for _, f := range []Feature{x.Adversary, x.Capability, x.Infrastructure, x.Victim} {
			if len(f.Entities) == 0 {
				if (f.Kind != "" && f.Kind != "unknown") || len(f.Evidence) > 0 || f.Confidence != nil || f.Reason != "" {
					fail("unknown vertex cannot assert a claim")
				}
				continue
			}
			refs(f.Entities, "entity")
			check(f.Claim)
		}
	}
	for _, x := range c.Threads {
		add(x.ID, "thread", x.Name)
		refs(x.Events, "event")
		if len(x.Events) == 0 {
			fail("empty thread")
		}
		check(x.Claim)
	}
	for _, x := range c.Groups {
		add(x.ID, "group", x.Name)
		refs(x.Threads, "thread")
		if len(x.Threads) == 0 {
			fail("empty group")
		}
		check(x.Claim)
	}
	for _, x := range c.Hypotheses {
		add(x.ID, "hypothesis", x.Statement)
		refs(x.Support, "evidence")
		refs(x.Counter, "evidence")
		if !slices.Contains([]string{"open", "supported", "rejected"}, x.Status) || x.Status == "supported" && len(x.Support) == 0 || x.Status == "rejected" && len(x.Counter) == 0 {
			fail("invalid hypothesis status or insufficient evidence")
		}
	}
	for _, x := range c.Reports {
		add(x.ID, "report", x.Title)
		if _, err := time.Parse(time.RFC3339, x.Date); err != nil || blank(x.Text) || !slices.Contains([]string{"draft", "reviewed"}, x.Status) {
			fail("invalid report date, text or status")
		}
	}
	return first
}
