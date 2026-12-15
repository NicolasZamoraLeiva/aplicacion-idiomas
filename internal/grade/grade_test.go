package grade

import "testing"

func allow(n int) Limits {
	return Limits{Neighbor: n, Letters: n, Swap: n}
}

func TestDistance(t *testing.T) {
	if Distance("kitten", "sitting") != 3 {
		t.Fatalf("kitten/sitting = %d", Distance("kitten", "sitting"))
	}
	if Distance("привет", "привт") != 1 {
		t.Fatalf("one missing cyrillic letter = %d", Distance("привет", "привт"))
	}
	if Distance("same", "same") != 0 || Distance("", "ab") != 2 {
		t.Fatal("unexpected distance")
	}
}

func TestEvaluate(t *testing.T) {
	accepted := []string{"привет", "здравствуй"}
	exact := Evaluate("здравствуй", accepted, allow(0), "Cyrl")
	if exact.Outcome != Exact || exact.Points != 1 {
		t.Fatalf("second translation: %+v", exact)
	}
	partial := Evaluate("привт", accepted, allow(1), "Cyrl")
	if partial.Outcome != Slip || partial.Points != 0.5 || partial.Distance != 1 {
		t.Fatalf("missing letter: %+v", partial)
	}
	wrong := Evaluate("привт", accepted, allow(0), "Cyrl")
	if wrong.Outcome != Wrong || wrong.Points != 0 {
		t.Fatalf("outside tolerance: %+v", wrong)
	}
	empty := Evaluate("", accepted, allow(5), "Cyrl")
	if empty.Outcome != Wrong || empty.Distance != -1 || empty.Points != 0 {
		t.Fatalf("empty answer: %+v", empty)
	}
}

func TestNeighborKeyIsNotKnowledge(t *testing.T) {
	typo := Evaluate("hellp", []string{"hello"}, allow(1), "Latn")
	if typo.Outcome != Typo || typo.Points != 0.5 || typo.Distance != 1 {
		t.Fatalf("neighbor key: %+v", typo)
	}
	if got := Evaluate("hellp", []string{"hello"}, allow(0), "Latn"); got.Outcome != Wrong {
		t.Fatalf("tolerance zero should reject a neighbor key: %+v", got)
	}
	// u and r are not neighbors, and deleting u to insert r costs more than
	// the substitution, so a wide tolerance still does not forgive it.
	knowledge := Evaluate("horse", []string{"house"}, allow(3), "Latn")
	if knowledge.Outcome != Wrong || knowledge.Points != 0 || knowledge.Distance != 1 {
		t.Fatalf("unrelated letter: %+v", knowledge)
	}
	swapped := Evaluate("teh", []string{"the"}, allow(1), "Latn")
	if swapped.Outcome != Slip || swapped.Points != 0.5 || swapped.Distance != 1 {
		t.Fatalf("transposition: %+v", swapped)
	}
}

func TestToleranceIsPerError(t *testing.T) {
	if got := Evaluate("привт", []string{"привет"}, Limits{Neighbor: 3}, "Cyrl"); got.Outcome != Wrong {
		t.Fatalf("neighbor budget must not cover a missing letter: %+v", got)
	}
	if got := Evaluate("helloo", []string{"hello"}, Limits{Letters: 1}, "Latn"); got.Outcome != Slip || got.Points != 0.5 {
		t.Fatalf("extra letter: %+v", got)
	}
	if got := Evaluate("helox", []string{"hello"}, Limits{Letters: 1}, "Latn"); got.Outcome != Wrong {
		t.Fatalf("a missing letter and an extra letter share one budget: %+v", got)
	}
	if got := Evaluate("helox", []string{"hello"}, Limits{Letters: 2}, "Latn"); got.Outcome != Slip {
		t.Fatalf("two length errors fit a budget of two: %+v", got)
	}
	if got := Evaluate("jellp", []string{"hello"}, Limits{Neighbor: 1}, "Latn"); got.Outcome != Wrong {
		t.Fatalf("two neighbor keys need a budget of two: %+v", got)
	}
	if got := Evaluate("jellp", []string{"hello"}, Limits{Neighbor: 2}, "Latn"); got.Outcome != Typo {
		t.Fatalf("two neighbor keys: %+v", got)
	}
	if got := Evaluate("teh", []string{"the"}, Limits{Letters: 3, Neighbor: 3}, "Latn"); got.Outcome != Wrong {
		t.Fatalf("a swap is not covered by the other budgets: %+v", got)
	}
}

func TestRussianNeighbors(t *testing.T) {
	// ь sits next to т. м does not.
	if got := Evaluate("привеь", []string{"привет"}, allow(1), "Cyrl"); got.Outcome != Typo {
		t.Fatalf("neighbor т/ь: %+v", got)
	}
	if got := Evaluate("привем", []string{"привет"}, allow(1), "Cyrl"); got.Outcome != Wrong {
		t.Fatalf("м is not next to т: %+v", got)
	}
	if !Neighbor("Latn", 'o', 'p') || Neighbor("Latn", 'u', 'r') || Neighbor("Cyrl", 'т', 'м') {
		t.Fatal("keyboard adjacency is wrong")
	}
	if !Neighbor("Latn", 'l', 'ñ') || !Neighbor("Cyrl", 'н', 'р') {
		t.Fatal("expected staggered neighbors")
	}
}
