package main

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"slices"
	"strings"

	"wolf.local/lab/packages/diamond"
)

// Model IDs are local to the exact case revision read by get. These inputs
// never modify observations, asserted relationships or group membership.
type inferenceInput struct {
	Mode, Left, Right, Role, Entity string
	Inferred                        bool
	Exclude                         []string
	Present, Absent                 []string
	Gates                           []struct{ From, To, Mode string }
	Confidence, Threshold           *int
}

type inferenceResult struct {
	Case                 string
	Revision             int
	Model                inferenceInput
	Verdict              diamond.Verdict
	Candidates, Positive int
	Yes, No              []string
	Matches, Dimensions  uint64
	Known                []string
	Sources              []string
	Assigned             *bool
}

func inferHTTP(w http.ResponseWriter, r *http.Request, c Case, rev int) {
	raw := r.URL.Query().Get("model")
	if len(raw) > 32768 || r.URL.Query().Get("rev") == "" {
		fail(w, 400, "Specify a case revision and a model up to 32 KiB")
		return
	}
	var in inferenceInput
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.DisallowUnknownFields()
	if dec.Decode(&in) != nil || dec.Decode(new(any)) != io.EOF {
		fail(w, 400, "Invalid inference model")
		return
	}
	d, err := evaluate(c, rev, in)
	if err != nil {
		fail(w, 422, err.Error())
		return
	}
	send(w, 200, d)
}

func evaluate(c Case, rev int, in inferenceInput) (inferenceResult, error) {
	out := inferenceResult{Case: c.ID, Revision: rev, Model: in, Known: []string{}, Sources: []string{}}
	bad := func(msg string) (inferenceResult, error) { return inferenceResult{}, errors.New(msg) }
	events := map[string]int{}
	for i, e := range c.Events {
		events[e.ID] = i
	}
	a, ok := events[in.Left]
	if !ok {
		return bad("対象のイベントを選択してください。")
	}
	if in.Mode == "thread" {
		if len(c.Events) > 16 {
			return bad("発生集合の列挙は16件までです。")
		}
		if in.Role != "" || in.Right != "" || len(in.Exclude) > 0 || in.Inferred || in.Entity != "" || in.Threshold != nil || in.Confidence != nil {
			return bad("Invalid thread parameters")
		}
		model := make([]diamond.Parents, len(c.Events))
		for _, g := range in.Gates {
			from, found := events[g.From]
			to, exists := events[g.To]
			if !found || !exists || from == to {
				return bad("別々のイベントを選択してください。")
			}
			bit := diamond.Set(1) << from
			if (model[to].Required|model[to].Alternative)&bit != 0 {
				return bad("同じ先行条件が重複しています。")
			}
			switch g.Mode {
			case "required":
				model[to].Required |= bit
			case "alternative":
				model[to].Alternative |= bit
			default:
				return bad("Invalid parent mode")
			}
		}
		// Reject circular prerequisites. No order is implied by record order,
		// membership in a stored thread, or a publication timestamp.
		seen := make([]int, len(model))
		var cyclic func(int) bool
		cyclic = func(i int) bool {
			if seen[i] != 0 {
				return seen[i] == 1
			}
			seen[i] = 1
			for j := range model {
				if (model[i].Required | model[i].Alternative).Has(uint(j)) && cyclic(j) {
					return true
				}
			}
			seen[i] = 2
			return false
		}
		for i := range model {
			if cyclic(i) {
				return bad("先行条件が循環しています。")
			}
		}
		var yes, no diamond.Set
		for _, v := range []struct {
			ids []string
			dst *diamond.Set
		}{{in.Present, &yes}, {in.Absent, &no}} {
			for _, id := range v.ids {
				i, ok := events[id]
				if !ok {
					return bad("Unknown event condition")
				}
				*v.dst |= 1 << i
			}
		}
		xs, err := diamond.Enumerate(model, yes, no)
		if err != nil {
			return bad(err.Error())
		}
		d := diamond.Judge(xs, func(diamond.Set) bool { return true }, func(s diamond.Set) bool { return s.Has(uint(a)) })
		ids := func(s *diamond.Set) []string {
			if s == nil {
				return nil
			}
			x := []string{}
			for i, e := range c.Events {
				if s.Has(uint(i)) {
					x = append(x, e.ID)
				}
			}
			return x
		}
		out.Verdict, out.Candidates, out.Yes, out.No = d.Verdict, len(d.Remaining), ids(d.Yes), ids(d.No)
		for _, s := range xs {
			if s.Has(uint(a)) {
				out.Positive++
			}
		}
		return out, nil
	}
	if len(in.Present)+len(in.Absent)+len(in.Gates) != 0 {
		return bad("Invalid evidence parameters")
	}
	roles := []string{"Adversary", "Capability", "Infrastructure", "Victim"}
	if !slices.Contains(roles, in.Role) {
		return bad("Unknown role")
	}
	b, exists := events[in.Right]
	switch in.Mode {
	case "match", "group":
		if !exists || a == b || in.Entity != "" {
			return bad("比較するイベントを2件選択してください。")
		}
	case "feature":
		if in.Right != "" || !slices.ContainsFunc(c.Entities, func(x Entity) bool { return x.ID == in.Entity }) {
			return bad("対象のエンティティを選択してください。")
		}
	default:
		return bad("Unknown inference mode")
	}
	if in.Mode != "group" && (in.Confidence != nil || in.Threshold != nil) {
		return bad("Unexpected proposal")
	}
	available := map[string]bool{}
	for _, ev := range c.Evidence {
		available[ev.ID] = true
	}
	for _, id := range in.Exclude {
		if !available[id] {
			return bad("Unknown or repeated evidence")
		}
		delete(available, id)
	}
	// Canonicalize complete sets of registered identifiers without a lossy hash.
	// The delimiter cannot occur in validID. Do not compare display labels.
	dictionary := map[string]uint64{}
	weights := map[string]uint32{}
	refs := map[string]bool{}
	view := func(e Event) diamond.View {
		values := diamond.View{}
		for i, f := range []Feature{e.Adversary, e.Capability, e.Infrastructure, e.Victim} {
			k := roles[i]
			weights[k] = 1
			if len(f.Entities) == 0 || len(f.Evidence) == 0 || !(f.Kind == "observed" || in.Inferred && f.Kind == "inferred") {
				continue
			}
			if slices.ContainsFunc(f.Evidence, func(id string) bool { return !available[id] }) {
				continue
			}
			keys := slices.Clone(f.Entities)
			slices.Sort(keys)
			key := strings.Join(slices.Compact(keys), "|")
			if dictionary[key] == 0 {
				dictionary[key] = uint64(len(dictionary) + 1)
			}
			values[k] = dictionary[key]
			if k == in.Role {
				for _, id := range f.Evidence {
					if !refs[id] {
						out.Sources = append(out.Sources, id)
						refs[id] = true
					}
				}
			}
		}
		return values
	}
	x := view(c.Events[a])
	anchor, known := x[in.Role]
	answer := false
	if in.Mode == "feature" {
		for key, code := range dictionary {
			if code == anchor {
				answer = slices.Contains(strings.Split(key, "|"), in.Entity)
			}
		}
		if known {
			out.Known = append(out.Known, in.Role)
		}
	} else {
		y := view(c.Events[b])
		other, found := y[in.Role]
		known = known && found
		answer = other == anchor
		for _, k := range roles {
			if x[k] != 0 && y[k] != 0 {
				out.Known = append(out.Known, k)
			}
		}
		var err error
		out.Matches, out.Dimensions, err = diamond.Score(x, y, weights, 1)
		if err != nil {
			return bad(err.Error())
		}
		if in.Mode == "group" {
			if in.Confidence == nil || in.Threshold == nil || *in.Confidence < 0 || *in.Confidence > 100 || *in.Threshold < 0 || *in.Threshold > 100 {
				return bad("確信度と基準値は0〜100で入力してください。")
			}
			// One explicitly proposed group, anchored to the first event.
			policy := diamond.Policy{Threshold: uint8(*in.Threshold), Basis: map[uint64]diamond.Basis{1: {Dimension: in.Role, Expected: anchor}}}
			_, assigned := policy.Assign(y, &diamond.Proposal{Key: 1, Confidence: uint8(*in.Confidence)})
			out.Assigned = &assigned
		}
	}
	// The question is about recorded values under the stated evidence policy.
	// With an incomplete basis keep both possible answers, never infer absence.
	d := diamond.Judge([]bool{true, false}, func(v bool) bool { return !known || v == answer }, func(v bool) bool { return v })
	out.Verdict, out.Candidates = d.Verdict, len(d.Remaining)
	if d.Yes != nil {
		out.Positive = 1
	}
	return out, nil
}
