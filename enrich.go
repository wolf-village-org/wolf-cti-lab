package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
)

type intelDecision struct {
	Decision, Actor, At, Evidence, Reason string
	Rev                                   int
}
type intelMatch struct {
	Ref, Title, Source, URL, Summary, Published, Acquired, Digest, File string
	Terms, Related                                                      []string
	intelDecision
}
type vertex struct {
	Kind                    string
	Names, Shared, Evidence []string
	Reason                  string
}
type finding struct {
	CaseID, CaseTitle, ID, Name, At, Phase, Result, Direction, Methodology, Resources, Description string
	Rev                                                                                            int
	Vertices                                                                                       map[string]vertex
}
type intelAnalysis struct {
	Entities                   []struct{ ID, Name, Kind string }
	Focus                      string
	Rev                        int
	At, First, Last            string
	Events                     []finding
	Candidates                 []intelMatch
	Reviews                    map[string]intelDecision
	HistoryCases, SharedEvents int
	More                       bool
}
type intelSnapshot struct {
	Case
	Rev      int
	Recorded string
}

func indexNames(c Case) (map[string][]string, map[string]bool) {
	keys := map[string][]string{}
	tokens := map[string]bool{}
	for _, v := range c.Entities {
		for _, n := range append([]string{v.Name}, v.Aliases...) {
			if k := norm(n); k != "" {
				keys[norm(v.Kind)+"\n"+k] = append(keys[norm(v.Kind)+"\n"+k], v.Name)
				tokens[k] = true
			}
		}
	}
	// Only descriptive fields are considered. IDs, revision hashes, and source
	// URLs are not independent observations of an identifier.
	note := func(text string) {
		for _, k := range identifiers.FindAllString(text, -1) {
			tokens[norm(k)] = true
		}
	}
	note(c.Title)
	note(c.Notes)
	for _, v := range c.Entities {
		note(v.Notes)
	}
	for _, v := range c.Evidence {
		// Cited text can contain publisher URLs and unrelated identifiers.
		// Only a researcher's explicit entities or notes may promote those
		// references into new matches, never the act of accepting a citation.
		if strings.HasPrefix(v.Provenance, "doc/") || strings.HasPrefix(v.Provenance, "case/") {
			continue
		}
		note(v.Excerpt)
	}
	for _, v := range c.Reports {
		note(v.Text)
	}
	for _, v := range c.Events {
		note(v.Description)
	}
	return keys, tokens
}
func sortedSet(m map[string]bool) []string {
	a := make([]string, 0, len(m))
	for k := range m {
		a = append(a, k)
	}
	slices.Sort(a)
	return a
}
func caseHistory(out *intelAnalysis, base intelSnapshot, all []intelSnapshot, cutoff string) map[string]bool {
	keys, tokens := indexNames(base.Case)
	for _, other := range all {
		current := other.ID == base.ID
		byID := map[string]Entity{}
		shared := map[string]string{}
		hits := map[string]bool{}
		for _, n := range other.Entities {
			byID[n.ID] = n
			for _, v := range append([]string{n.Name}, n.Aliases...) {
				if a := keys[norm(n.Kind)+"\n"+norm(v)]; len(a) > 0 {
					k := n.Name
					if !slices.Contains(a, n.Name) || norm(v) != norm(n.Name) {
						k += " ↔ " + strings.Join(a, ", ") + " (" + v + ")"
					}
					shared[n.ID] = k
					hits[k] = true
					break
				}
			}
		}
		if (!current || out.Focus != "") && len(hits) == 0 {
			continue
		}
		lines := []string{}
		evidence := map[string]string{}
		for _, v := range other.Evidence {
			evidence[v.ID] = v.Source
		}
		for _, v := range other.Events {
			stamp, _ := canonicalDate(v.Timestamp)
			if cutoff != "" && (stamp == "" || stamp > cutoff) {
				continue
			}
			f := finding{CaseID: other.ID, CaseTitle: other.Title, Rev: other.Rev, ID: v.ID, Name: v.Name, At: stamp, Phase: v.Phase, Result: v.Result, Direction: v.Direction, Methodology: v.Methodology, Resources: v.Resources, Description: v.Description, Vertices: map[string]vertex{}}
			reasons := []string{}
			for _, x := range []struct {
				name    string
				feature Feature
			}{{"Adversary", v.Adversary}, {"Capability", v.Capability}, {"Infrastructure", v.Infrastructure}, {"Victim", v.Victim}} {
				a := x.feature
				z := vertex{Kind: a.Kind, Names: []string{}, Shared: []string{}, Reason: a.Reason}
				if z.Kind == "" {
					z.Kind = "unknown"
				}
				for _, id := range a.Evidence {
					z.Evidence = append(z.Evidence, evidence[id])
				}
				for _, id := range a.Entities {
					z.Names = append(z.Names, byID[id].Name)
					if k := shared[id]; k != "" {
						z.Shared = append(z.Shared, k)
						reasons = append(reasons, x.name+" · "+k+" ["+z.Kind+"]")
					}
				}
				f.Vertices[x.name] = z
			}
			if (!current || out.Focus != "") && len(reasons) == 0 {
				continue
			}
			out.Events = append(out.Events, f)
			if stamp != "" {
				if out.First == "" || stamp < out.First {
					out.First = stamp
				}
				if stamp > out.Last {
					out.Last = stamp
				}
			}
			if !current {
				out.SharedEvents++
				lines = append(lines, strings.Join([]string{stamp, v.ID, v.Name, strings.Join(reasons, ", ")}, " · "))
			}
		}
		if !current {
			out.HistoryCases++
			ref := fmt.Sprintf("case/%s/%d", other.ID, other.Rev)
			summary := "同じ種類の名称または別名が一致。帰属や因果関係は未確認。\n" + strings.Join(lines, "\n")
			out.Candidates = append(out.Candidates, intelMatch{Ref: ref, Title: other.Title, Source: ref, Summary: summary, Acquired: other.Recorded, Terms: sortedSet(hits), intelDecision: out.Reviews[ref]})
		}
	}
	sort.SliceStable(out.Events, func(i, j int) bool {
		a, b := out.Events[i], out.Events[j]
		if a.At == b.At {
			return a.CaseID+"/"+a.ID < b.CaseID+"/"+b.ID
		}
		return a.At != "" && (b.At == "" || a.At < b.At)
	})
	return tokens
}
func historySnapshots(tx *sql.Tx, id, cutoff string) (intelSnapshot, []intelSnapshot, error) {
	var base intelSnapshot
	var all []intelSnapshot
	rows, e := tx.Query(`SELECT rev,doc,at FROM revisions r WHERE rev=(SELECT max(rev) FROM revisions s
 WHERE s.id=r.id AND (?='' OR s.at<=?)) ORDER BY id`, cutoff, strings.ReplaceAll(strings.TrimSuffix(cutoff, "Z"), "T", " "))
	if e != nil {
		return base, nil, e
	}
	defer rows.Close()
	for rows.Next() {
		var s intelSnapshot
		var b []byte
		if e = rows.Scan(&s.Rev, &b, &s.Recorded); e != nil {
			return base, nil, e
		}
		if e = json.Unmarshal(b, &s.Case); e != nil {
			return base, nil, e
		}
		s.Recorded = strings.ReplaceAll(s.Recorded, " ", "T") + "Z"
		if cutoff != "" {
			s.Evidence = slices.DeleteFunc(s.Evidence, func(v Evidence) bool { d, _ := canonicalDate(v.Date); return d > cutoff })
			s.Events = slices.DeleteFunc(s.Events, func(v Event) bool { d, _ := canonicalDate(v.Timestamp); return d == "" || d > cutoff })
			s.Reports = slices.DeleteFunc(s.Reports, func(v Report) bool { d, _ := canonicalDate(v.Date); return d > cutoff })
		}
		all = append(all, s)
		if s.ID == id {
			base = s
		}
	}
	if e = rows.Err(); e != nil {
		return base, nil, e
	}
	if base.ID == "" {
		return base, nil, sql.ErrNoRows
	}
	return base, all, nil
}
func documentMatch(d intelItem, keys map[string]bool) intelMatch {
	m := intelMatch{Ref: "doc/" + strconv.FormatInt(d.ID, 10), Title: d.Title, Source: d.Source, Summary: d.Summary, Published: d.Published, URL: d.URL, Digest: d.Digest, File: d.File, Acquired: d.Acquired, Related: d.Related}
	for _, s := range d.Terms {
		if keys == nil || keys[s] {
			m.Terms = append(m.Terms, s)
		}
	}
	return m
}
func enrich(tx *sql.Tx, id, cutoff, focus string) (intelAnalysis, error) {
	out := intelAnalysis{At: utcNow(), Reviews: map[string]intelDecision{}, Candidates: []intelMatch{}, Events: []finding{}}
	base, all, e := historySnapshots(tx, id, cutoff)
	if e != nil {
		return out, e
	}
	out.Rev = base.Rev
	for _, n := range base.Entities {
		out.Entities = append(out.Entities, struct{ ID, Name, Kind string }{n.ID, n.Name, n.Kind})
		if focus != "" && n.ID == focus {
			out.Focus = focus
			base.Case = Case{ID: id, Entities: []Entity{n}}
		}
	}
	if focus != "" && out.Focus == "" {
		return out, sql.ErrNoRows
	}
	decisions, e := tx.Query("SELECT candidate,decision,actor,at,evidence,reason,rev FROM intel_reviews WHERE case_id=? AND (?='' OR at<=?)", id, cutoff, cutoff)
	if e != nil {
		return out, e
	}
	defer decisions.Close()
	for decisions.Next() {
		var ref string
		var v intelDecision
		if e = decisions.Scan(&ref, &v.Decision, &v.Actor, &v.At, &v.Evidence, &v.Reason, &v.Rev); e != nil {
			return out, e
		}
		out.Reviews[ref] = v
	}
	if e = decisions.Err(); e != nil {
		return out, e
	}
	tokens := caseHistory(&out, base, all, cutoff)
	vals, _ := json.Marshal(sortedSet(tokens))
	rows, e := tx.Query(`SELECT `+docFields+` FROM intel_docs d
 WHERE d.id IN (SELECT t.doc FROM intel_terms t JOIN json_each(?) j ON t.term=j.value)
 AND (?='' OR (d.acquired<=? AND d.published<=?))
 AND NOT EXISTS(SELECT 1 FROM intel_docs v WHERE v.provider=d.provider AND v.origin=d.origin AND v.id>d.id AND (?='' OR (v.acquired<=? AND v.published<=?)))
 ORDER BY d.id DESC LIMIT 251`, string(vals), cutoff, cutoff, cutoff, cutoff, cutoff, cutoff)
	if e != nil {
		return out, e
	}
	defer rows.Close()
	for rows.Next() {
		if len(out.Candidates)-out.HistoryCases >= 250 {
			out.More = true
			break
		}
		d, e := scanItem(rows)
		if e != nil {
			return out, e
		}
		m := documentMatch(d, tokens)
		m.intelDecision = out.Reviews[m.Ref]
		out.Candidates = append(out.Candidates, m)
	}
	return out, rows.Err()
}

func (l *lab) analysis(w http.ResponseWriter, r *http.Request) {
	cutoff := r.URL.Query().Get("asOf")
	if cutoff != "" {
		if _, e := time.Parse("2006-01-02", cutoff); e != nil {
			fail(w, 400, "use YYYY-MM-DD")
			return
		}
		cutoff += "T23:59:59Z"
	}
	tx, e := l.db.BeginTx(r.Context(), nil)
	if e != nil {
		internal(w, e)
		return
	}
	defer tx.Rollback()
	out, e := enrich(tx, r.PathValue("id"), cutoff, r.URL.Query().Get("entity"))
	if e == sql.ErrNoRows {
		fail(w, 404, "指定日までに保存されたケースの版がありません。")
		return
	}
	if e != nil {
		internal(w, e)
		return
	}
	send(w, 200, out)
}
func resolveMatch(tx *sql.Tx, id, ref, focus string) (intelMatch, error) {
	if s, ok := strings.CutPrefix(ref, "doc/"); ok {
		n, e := strconv.ParseInt(s, 10, 64)
		if e != nil || strconv.FormatInt(n, 10) != s {
			return intelMatch{}, sql.ErrNoRows
		}
		d, e := scanItem(tx.QueryRow("SELECT "+docFields+" FROM intel_docs d WHERE id=?", n))
		return documentMatch(d, nil), e
	}
	x, e := enrich(tx, id, "", focus)
	if e != nil {
		return intelMatch{}, e
	}
	for _, m := range x.Candidates {
		if m.Ref == ref {
			return m, nil
		}
	}
	return intelMatch{}, sql.ErrNoRows
}

// Recreate the citation on the server. Accepting adds one evidence record,
// never an assertion, an attribution, or an inferred graph edge.
func (l *lab) review(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var v struct{ Ref, Decision, Reason, Entity string }
	if !input(w, r, &v) {
		return
	}
	if (v.Decision != "accepted" && v.Decision != "rejected") || len(v.Reason) > 2000 || len(v.Ref) > 160 {
		fail(w, 422, "invalid decision")
		return
	}
	actor := l.auth.identity(r).ID
	tx, e := l.db.BeginTx(r.Context(), nil)
	if e != nil {
		internal(w, e)
		return
	}
	defer tx.Rollback()
	var c Case
	var b []byte
	var rev int
	e = tx.QueryRow("SELECT rev,doc FROM revisions WHERE id=? ORDER BY rev DESC LIMIT 1", id).Scan(&rev, &b)
	if e == sql.ErrNoRows {
		fail(w, 404, "unknown case")
		return
	}
	if e != nil {
		internal(w, e)
		return
	}
	if r.Header.Get("If-Match") != fmt.Sprintf("\"%d\"", rev) {
		fail(w, 412, "stale revision")
		return
	}
	if e = json.Unmarshal(b, &c); e != nil {
		internal(w, e)
		return
	}
	var exists int
	if e = tx.QueryRow("SELECT count(*) FROM intel_reviews WHERE case_id=? AND candidate=?", id, v.Ref).Scan(&exists); e != nil {
		internal(w, e)
		return
	}
	if exists != 0 {
		fail(w, 409, "この候補は確認済みです。再読み込みしてください。")
		return
	}
	m, e := resolveMatch(tx, id, v.Ref, v.Entity)
	if errors.Is(e, sql.ErrNoRows) {
		fail(w, 409, "候補が更新されました。再読み込みしてください。")
		return
	}
	if e != nil {
		internal(w, e)
		return
	}
	record := intelDecision{Decision: v.Decision, Actor: actor, At: utcNow(), Reason: strings.TrimSpace(v.Reason)}
	if v.Decision == "accepted" {
		record.Evidence = "EV-" + hashBytes([]byte(v.Ref))[:16]
		src := m.Source
		if m.URL != "" {
			src += " · " + m.URL
		}
		stamp := m.Published
		if stamp == "" {
			stamp = m.Acquired
		}
		provenance := m.Ref + " · " + m.Acquired
		if m.Digest != "" {
			provenance += " · SHA-256 " + m.Digest
		}
		c.Evidence = append(c.Evidence, Evidence{ID: record.Evidence, Source: src, Title: m.Title, Date: stamp, Excerpt: truncate(m.Summary, 16384), Provenance: provenance})
		if err := c.validate(); err != nil {
			fail(w, 422, err.Error())
			return
		}
		b, e = json.Marshal(c)
		if e != nil {
			internal(w, e)
			return
		}
		if len(b) > 8<<20 {
			fail(w, 422, "8 MiB case limit")
			return
		}
		rev++
		if _, e = tx.Exec("INSERT INTO revisions(id,rev,actor,doc) VALUES(?,?,?,?)", id, rev, actor, string(b)); e != nil {
			internal(w, e)
			return
		}
		if e = onCaseSaved(tx, c, rev); e != nil {
			internal(w, e)
			return
		}
	}
	record.Rev = rev
	if _, e = tx.Exec("INSERT INTO intel_reviews VALUES(?,?,?,?,?,?,?,?)", id, v.Ref, record.Decision, actor, record.At, rev, record.Evidence, record.Reason); e != nil {
		internal(w, e)
		return
	}
	if _, e = tx.Exec(auditInsert, actor, "intel."+record.Decision, id, v.Ref); e != nil {
		internal(w, e)
		return
	}
	if e = tx.Commit(); e != nil {
		internal(w, e)
		return
	}
	send(w, 200, struct {
		Decision intelDecision
		Doc      Case
	}{record, c})
}
