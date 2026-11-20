package grade

// Neighbor reports whether a and b sit next to each other on the keyboard
// for that script, including the diagonal. Latn is QWERTY, with ñ where a
// Spanish keyboard puts it. Cyrl is ЙЦУКЕН. Anything else has no neighbors,
// so a substitution cannot be excused as a slip of the finger.
func Neighbor(script string, a, b rune) bool {
	if a == b {
		return false
	}
	set, ok := layouts[script]
	if !ok {
		return false
	}
	return set[a][b]
}

var layouts = map[string]map[rune]map[rune]bool{
	"Latn": keyNeighbors([]string{
		"qwertyuiop",
		"asdfghjklñ",
		"zxcvbnm",
	}),
	"Cyrl": keyNeighbors([]string{
		"йцукенгшщзхъ",
		"фывапролджэ",
		"ячсмитьбю",
	}),
}

// keyNeighbors builds an undirected adjacency map. Each row is shifted half a
// key to the right of the row above, which is how QWERTY and ЙЦУКЕН are cut.
func keyNeighbors(rows []string) map[rune]map[rune]bool {
	grid := make([][]rune, len(rows))
	for i, row := range rows {
		grid[i] = []rune(row)
	}
	near := map[rune]map[rune]bool{}
	add := func(a, b rune) {
		if a == 0 || b == 0 || a == b {
			return
		}
		if near[a] == nil {
			near[a] = map[rune]bool{}
		}
		if near[b] == nil {
			near[b] = map[rune]bool{}
		}
		near[a][b] = true
		near[b][a] = true
	}
	for r, row := range grid {
		for c, ch := range row {
			if c+1 < len(row) {
				add(ch, row[c+1])
			}
			if r+1 >= len(grid) {
				continue
			}
			// A key touches the two keys it straddles on the row below.
			below := grid[r+1]
			for _, bc := range []int{c - 1, c} {
				if bc >= 0 && bc < len(below) {
					add(ch, below[bc])
				}
			}
		}
	}
	return near
}
