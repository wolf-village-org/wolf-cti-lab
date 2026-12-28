package diamond

import (
	"encoding/json"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func reference(t *testing.T) (r struct {
	Runs []struct {
		Mode, Click, Scan, Q int
		Kept                 [][]uint
		Verdict              Verdict
	}
	Groups [][]string
}) {
	t.Helper()
	b, err := os.ReadFile("reference.js")
	if err != nil {
		t.Fatal(err)
	}
	raw, ok := strings.CutPrefix(string(b), "const paper = ")
	if !ok {
		t.Fatal("missing Lean fixture")
	}
	if err = json.Unmarshal([]byte(raw), &r); err != nil {
		t.Fatal(err)
	}
	return
}

func scenario() []Parents { return []Parents{{}, {Alternative: 1}, {Alternative: 1}, {Alternative: 6}} }
func TestLeanJudge(t *testing.T) {
	all, e := Enumerate(scenario(), 0, 0)
	if e != nil || len(all) != 8 {
		t.Fatal(all, e)
	}
	occurrences, e := Enumerate(scenario(), 9, 0)
	if e != nil || !slices.Equal(occurrences, []Set{11, 13, 15}) {
		t.Fatal(occurrences, e)
	}
	// Project the two paths to occurrence sets for membership questions only.
	// Order and multiplicity must be kept for different questions about walks.
	modes := [][]Set{{11, 13}, occurrences}
	seen := map[[4]int]bool{}
	for _, row := range reference(t).Runs {
		k := [4]int{row.Mode, row.Click, row.Scan, row.Q}
		if seen[k] || row.Click < 0 || row.Click > 2 || row.Scan < 0 || row.Scan > 2 || row.Q < 0 || row.Q > 3 {
			t.Fatal("invalid run", k)
		}
		seen[k] = true
		ok := func(state int, v bool) bool { return state == 0 || (state == 1) == v }
		result := Judge(modes[row.Mode], func(x Set) bool { return ok(row.Click, x.Has(1)) && ok(row.Scan, x.Has(2)) },
			func(x Set) bool { a, b := x.Has(1), x.Has(2); return [...]bool{a, b, a || b, a && b}[row.Q] })
		var expected []Set
		for _, events := range row.Kept {
			var set Set
			for _, i := range events {
				set |= 1 << i
			}
			expected = append(expected, set)
		}
		slices.Sort(expected)
		if result.Verdict != row.Verdict || !slices.Equal(result.Remaining, expected) {
			t.Fatal(k, result, row)
		}
	}
	if len(seen) != 72 {
		t.Fatal("incomplete matrix", len(seen))
	}
}
func TestLeanGroups(t *testing.T) {
	ids := []uint64{7, 7, 8, 0, 7, 7, 9}
	scores := []uint8{95, 80, 90, 0, 79, 99, 99}
	p := Policy{Threshold: 80, Basis: map[uint64]Basis{7: {"i", 7}, 8: {"i", 8}, 9: {"i", 9}}}
	ref := reference(t).Groups
	if len(ref) != 3 {
		t.Fatal("missing classification states")
	}
	for stage := range ref {
		if stage == 1 {
			p.Allowed = map[uint64]bool{7: true, 8: true}
		}
		if stage == 2 {
			p.Threshold = 79
			p.Allowed = nil
		}
		for i, id := range ids {
			v := View{"i": id}
			prop := &Proposal{id, scores[i]}
			if i == 3 {
				v = View{}
				prop = nil
			}
			got := "-"
			if stage == 0 && i > 4 {
				got = "absent"
			} else if key, ok := p.Assign(v, prop); ok {
				got = strconv.FormatUint(key, 10)
			}
			if ref[stage][i] != got {
				t.Fatal(stage, i, got)
			}
		}
	}
	if _, ok := p.Assign(View{"i": 7}, &Proposal{8, 100}); ok {
		t.Fatal("high score overruled missing common basis")
	}
}
func TestBoundaries(t *testing.T) {
	for _, s := range []Set{0, 1, 2, 4, 6, 7} {
		p := Parents{Required: 1, Alternative: 6}
		if p.Gates(s) != (s == 7) {
			t.Fatal(s)
		}
	}
	if _, e := Enumerate(make([]Parents, 17), 0, 0); e == nil {
		t.Fatal("silently truncated")
	}
	if _, e := Enumerate([]Parents{{Alternative: 2}}, 0, 0); e == nil {
		t.Fatal("invalid endpoint")
	}
	if _, e := Enumerate([]Parents{{Required: 1, Alternative: 1}}, 0, 0); e == nil {
		t.Fatal("ambiguous label")
	}
	for _, link := range []Link{{Direct: true}, {Direct: true, Enables: true, HasEvidence: true}, {Direct: true, Enables: true, Actual: true}} {
		if link.Supported() {
			t.Fatal("unsupported edge")
		}
	}
	l := Link{true, true, true, true}
	if !l.Supported() {
		t.Fatal("supported edge")
	}
	if _, determined := l.Successful(nil); determined {
		t.Fatal("missing interpreted as failure")
	}
	for _, s := range []bool{true, false} {
		if ok, known := l.Successful(&s); !known || ok != s {
			t.Fatal("target success")
		}
	}
	w := map[string]uint32{"i": 3, "a": 4, "v": 2}
	x, y := View{"i": 0, "v": 1}, View{"i": 0, "v": 2}
	score, b, e := Score(x, y, w, 4)
	reverse, _, _ := Score(y, x, w, 4)
	if e != nil || score != 3 || b != 9 || score != reverse {
		t.Fatal(score, b, e)
	}
	yes := func(v Set) bool { return true }
	q := func(s Set) bool { return s.Has(1) || s.Has(2) }
	if Judge([]Set{11, 13, 9}, yes, q).Verdict != Open {
		t.Fatal("table 3, additional off-graph explanation")
	}
	if Judge([]Set{11, 11, 13}, yes, func(s Set) bool { return s.Has(1) }).Verdict != Open {
		t.Fatal("majority voting")
	}
}
