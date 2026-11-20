package grade

const (
	Exact   = "exact"
	Typo    = "typo"
	Slip    = "slip"
	Partial = "partial"
	Wrong   = "wrong"
)

type Result struct {
	Outcome  string
	Points   float64
	Distance int
	Matched  string
}

// Limits is how many of each typing error still score as a near miss.
// A substitution that is not a neighboring key is never covered here.
type Limits struct {
	Neighbor int
	Missing  int
	Extra    int
	Swap     int
}

type edit struct {
	ok        bool
	neighbor  int
	missing   int
	extra     int
	swap      int
	knowledge int
}

func (e edit) total() int {
	return e.neighbor + e.missing + e.extra + e.swap + e.knowledge
}

func (e edit) fits(limits Limits) bool {
	return e.knowledge == 0 &&
		e.neighbor <= limits.Neighbor &&
		e.missing <= limits.Missing &&
		e.extra <= limits.Extra &&
		e.swap <= limits.Swap
}

// Evaluate compares an already normalized answer with the accepted forms.
// script is the answer's writing system ("Latn" or "Cyrl") and decides which
// keys count as neighbors. An empty answer is wrong. Distance is -1 when
// nothing was compared.
//
// Each typing error has its own budget. A neighbor-key substitution within
// its budget is a typo. A missing letter, an extra letter, or a swapped pair
// within its own budget is a slip. Both score 0.5. A letter that is not a
// neighbor scores 0, and a higher budget of another error does not cover it.
func Evaluate(given string, accepted []string, limits Limits, script string) Result {
	if given == "" {
		return Result{Outcome: Wrong, Points: 0, Distance: -1}
	}
	limits = limits.nonNegative()
	var best edit
	matched := ""
	for _, candidate := range accepted {
		if candidate == "" {
			continue
		}
		got := align(given, candidate, script, limits)
		if !best.ok || betterEdit(got, best, limits) {
			best = got
			matched = candidate
		}
	}
	if !best.ok {
		return Result{Outcome: Wrong, Points: 0, Distance: -1}
	}
	out := Result{Distance: best.total(), Matched: matched}
	switch {
	case best.total() == 0:
		out.Outcome = Exact
		out.Points = 1
	case best.fits(limits) && best.missing+best.extra+best.swap == 0:
		out.Outcome = Typo
		out.Points = 0.5
	case best.fits(limits):
		out.Outcome = Slip
		out.Points = 0.5
	default:
		out.Outcome = Wrong
		out.Points = 0
	}
	return out
}

func (limits Limits) nonNegative() Limits {
	if limits.Neighbor < 0 {
		limits.Neighbor = 0
	}
	if limits.Missing < 0 {
		limits.Missing = 0
	}
	if limits.Extra < 0 {
		limits.Extra = 0
	}
	if limits.Swap < 0 {
		limits.Swap = 0
	}
	return limits
}

func betterEdit(a, b edit, limits Limits) bool {
	if a.total() != b.total() {
		return a.total() < b.total()
	}
	if (a.knowledge == 0) != (b.knowledge == 0) {
		return a.knowledge == 0
	}
	if a.fits(limits) != b.fits(limits) {
		return a.fits(limits)
	}
	return a.missing+a.extra+a.swap < b.missing+b.extra+b.swap
}

// Distance is the Levenshtein edit distance over runes, so one Cyrillic
// letter counts as one edit.
func Distance(a, b string) int {
	ar := []rune(a)
	br := []rune(b)
	if len(ar) == 0 {
		return len(br)
	}
	if len(br) == 0 {
		return len(ar)
	}
	prev := make([]int, len(br)+1)
	cur := make([]int, len(br)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ar); i++ {
		cur[0] = i
		for j := 1; j <= len(br); j++ {
			cost := 1
			if ar[i-1] == br[j-1] {
				cost = 0
			}
			del := prev[j] + 1
			ins := cur[j-1] + 1
			sub := prev[j-1] + cost
			cur[j] = min(del, ins, sub)
		}
		prev, cur = cur, prev
	}
	return prev[len(br)]
}

// align is the cheapest edit script. A substitution of keys that are not
// neighbors is marked as knowledge, and it wins over a longer path that
// would delete that letter and insert another.
func align(given, accepted, script string, limits Limits) edit {
	a := []rune(given)
	b := []rune(accepted)
	dp := make([][]edit, len(a)+1)
	for i := range dp {
		dp[i] = make([]edit, len(b)+1)
	}
	dp[0][0] = edit{ok: true}
	for i := 1; i <= len(a); i++ {
		dp[i][0] = edit{ok: true, extra: i}
	}
	for j := 1; j <= len(b); j++ {
		dp[0][j] = edit{ok: true, missing: j}
	}
	for i := 1; i <= len(a); i++ {
		for j := 1; j <= len(b); j++ {
			best := step(dp[i-1][j], func(e *edit) { e.extra++ })
			best = choose(best, step(dp[i][j-1], func(e *edit) { e.missing++ }), limits)
			switch {
			case a[i-1] == b[j-1]:
				best = choose(best, dp[i-1][j-1], limits)
			case Neighbor(script, a[i-1], b[j-1]):
				best = choose(best, step(dp[i-1][j-1], func(e *edit) { e.neighbor++ }), limits)
			default:
				best = choose(best, step(dp[i-1][j-1], func(e *edit) { e.knowledge++ }), limits)
			}
			if i > 1 && j > 1 && a[i-1] == b[j-2] && a[i-2] == b[j-1] && a[i-1] != a[i-2] {
				best = choose(best, step(dp[i-2][j-2], func(e *edit) { e.swap++ }), limits)
			}
			dp[i][j] = best
		}
	}
	return dp[len(a)][len(b)]
}

func step(prev edit, apply func(*edit)) edit {
	if !prev.ok {
		return edit{}
	}
	next := prev
	apply(&next)
	return next
}

func choose(current, candidate edit, limits Limits) edit {
	if !current.ok || (candidate.ok && betterEdit(candidate, current, limits)) {
		return candidate
	}
	return current
}
