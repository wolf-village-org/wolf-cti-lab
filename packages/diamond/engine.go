// Package diamond evaluates finite explanations. It does not infer causality
// from order, invent missing observations, or persist conclusions.
package diamond

import "errors"

type Verdict string

const (
	Necessary Verdict = "necessary"
	Refuted   Verdict = "refuted"
	Open      Verdict = "openQuestion"
	Empty     Verdict = "inconsistent"
)

// Decision includes a witness for each answer when available. Counts are not
// confidence. A false witness may be the empty occurrence set, hence pointers.
type Decision[T any] struct {
	Verdict   Verdict
	Yes, No   *T
	Remaining []T
}

// Judge implements Inference.judge after the caller's evidence filter.
// Every candidate must supply a total Boolean answer to q. Represent unknowns
// as different candidate explanations, never as an implicit false observation.
func Judge[T any](xs []T, compatible, q func(T) bool) Decision[T] {
	d := Decision[T]{Verdict: Empty, Remaining: []T{}}
	for _, x := range xs {
		if !compatible(x) {
			continue
		}
		d.Remaining = append(d.Remaining, x)
		if q(x) {
			if d.Yes == nil {
				d.Yes = &x
			}
		} else if d.No == nil {
			d.No = &x
		}
	}
	switch {
	case d.Yes != nil && d.No != nil:
		d.Verdict = Open
	case d.Yes != nil:
		d.Verdict = Necessary
	case d.No != nil:
		d.Verdict = Refuted
	}
	return d
}

// Set indexes occurrences, not actor IDs. Slots are local to one frozen model.
type Set uint64

func (s Set) Has(i uint) bool { return i < 64 && s&(1<<i) != 0 }

type Parents struct{ Required, Alternative Set }

func (p Parents) Gates(s Set) bool {
	return s&p.Required == p.Required && (p.Alternative == 0 || s&p.Alternative != 0)
}

// Enumerate is exhaustive only over the supplied slots and predecessor lists.
// Refuse an oversized model rather than draw conclusions from truncated search.
// The paper's general Judge also works on independently generated candidates.
func Enumerate(model []Parents, present, absent Set) ([]Set, error) {
	if len(model) == 0 || len(model) > 16 {
		return nil, errors.New("enumeration requires 1 to 16 event slots")
	}
	limit := Set(1) << len(model)
	if (present | absent) >= limit {
		return nil, errors.New("evidence refers to a missing slot")
	}
	for _, p := range model {
		if (p.Required|p.Alternative) >= limit || p.Required&p.Alternative != 0 {
			return nil, errors.New("unknown parent or conflicting edge modes")
		}
	}
	out := []Set{}
next:
	for s := Set(0); s < limit; s++ {
		if s&present != present || s&absent != 0 {
			continue
		}
		for j, p := range model {
			if s.Has(uint(j)) && !p.Gates(s) {
				continue next
			}
		}
		out = append(out, s)
	}
	return out, nil
}

// Link models one evaluated pair of occurrences, not mere co-occurrence.
// Direct and Enables are analyst-supplied predicates in a candidate model.
type Link struct{ Direct, Enables, Actual, HasEvidence bool }

func (l Link) Arc() bool       { return l.Direct && l.Enables }
func (l Link) Supported() bool { return l.Arc() && l.Actual && l.HasEvidence }

// Successful returns (included, determined). Unknown success on an existing
// edge requires branching or deferral. Only target success is requested.
func (l Link) Successful(target *bool) (bool, bool) {
	if !l.Arc() {
		return false, true
	}
	if target == nil {
		return false, false
	}
	return *target, true
}

// View uses canonical IDs, not label similarity. Omit unknown dimensions.
// For a score, each map entry is a numerator with one shared denominator.
type View map[string]uint64

func Score(a, b View, weights map[string]uint32, scale uint32) (score, bound uint64, err error) {
	if scale == 0 {
		return 0, 0, errors.New("missing denominator")
	}
	for f, w := range weights {
		if f == "" || w == 0 || w > scale {
			return 0, 0, errors.New("invalid dimension or weight")
		}
		x, ax := a[f]
		y, by := b[f]
		if ax && by && x == y {
			score += uint64(w)
		}
		bound += uint64(w)
	}
	return score, bound, nil
}

// One fixed basis per group; no transitive closure over pairwise matches.
type Basis struct {
	Dimension string
	Expected  uint64
}
type Proposal struct {
	Key        uint64
	Confidence uint8
}
type Policy struct {
	Threshold uint8
	Basis     map[uint64]Basis
	// nil at creation or explicit refit. Non-nil at growth, even if empty.
	Allowed map[uint64]bool
}

func (p Policy) Assign(v View, proposal *Proposal) (uint64, bool) {
	if proposal == nil || proposal.Confidence > 100 || proposal.Confidence < p.Threshold {
		return 0, false
	}
	k := proposal.Key
	anchor, defined := p.Basis[k]
	value, known := v[anchor.Dimension]
	if !defined || anchor.Dimension == "" || !known || value != anchor.Expected || p.Allowed != nil && !p.Allowed[k] {
		return 0, false
	}
	return k, true
}
