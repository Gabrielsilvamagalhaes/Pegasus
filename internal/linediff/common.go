package linediff

import "slices"

// maxEdits bounds the search for the shortest account of a change. Its time grows with
// the edits times the lines, and its memory with the square of the edits.
const maxEdits = 2000

// pair is a line that both texts have, by its index in each.
type pair struct{ old, new int }

// commonLines returns lines that both texts have, in order.
func commonLines(old, new []string) []pair {
	start := 0
	for start < len(old) && start < len(new) && old[start] == new[start] {
		start++
	}
	oldEnd, newEnd := len(old), len(new)
	for oldEnd > start && newEnd > start && old[oldEnd-1] == new[newEnd-1] {
		oldEnd, newEnd = oldEnd-1, newEnd-1
	}
	pairs := make([]pair, 0, start+len(old)-oldEnd)
	for index := range start {
		pairs = append(pairs, pair{index, index})
	}
	search := &editSearch{old: old[start:oldEnd], new: new[start:newEnd]}
	for _, found := range search.run() {
		pairs = append(pairs, pair{found.old + start, found.new + start})
	}
	for index := range len(old) - oldEnd {
		pairs = append(pairs, pair{oldEnd + index, newEnd + index})
	}
	return pairs
}

// editSearch is the greedy algorithm of Myers, "An O(ND) Difference Algorithm and Its
// Variations" (1986). A diagonal is the index in old minus the one in new.
type editSearch struct {
	old, new []string
	// reached is how far into old the best path on each diagonal got, shifted by
	// maxEdits+1 to have no negative index.
	reached [2*maxEdits + 3]int32
	// rounds holds what reached was before each number of edits, for the way back.
	rounds [][]int32
}

const middle = maxEdits + 1

// run returns the common lines, or none where the texts need more than maxEdits.
func (s *editSearch) run() []pair {
	if len(s.old) == 0 || len(s.new) == 0 {
		return nil
	}
	for edits := range maxEdits + 1 {
		s.rounds = append(s.rounds, slices.Clone(s.reached[middle-edits-1:middle+edits+2]))
		for diagonal := -edits; diagonal <= edits; diagonal += 2 {
			if s.advance(edits, diagonal) {
				return s.wayBack(edits)
			}
		}
	}
	return nil
}

// advance follows one diagonal as far as the lines are equal, and tells whether that is
// the end of both texts.
func (s *editSearch) advance(edits, diagonal int) bool {
	x := int(s.reached[middle+diagonal-1]) + 1
	if goesDown(s.reached[:], middle, edits, diagonal) {
		x = int(s.reached[middle+diagonal+1])
	}
	y := x - diagonal
	for x < len(s.old) && y < len(s.new) && s.old[x] == s.new[y] {
		x, y = x+1, y+1
	}
	s.reached[middle+diagonal] = int32(x)
	return x >= len(s.old) && y >= len(s.new)
}

// goesDown tells whether the best path to diagonal comes from adding a line, and not
// from removing one. center is the index of diagonal 0 in reached.
func goesDown(reached []int32, center, edits, diagonal int) bool {
	if diagonal == -edits {
		return true
	}
	return diagonal != edits && reached[center+diagonal-1] < reached[center+diagonal+1]
}

func (s *editSearch) wayBack(edits int) []pair {
	pairs := []pair{}
	x, y := len(s.old), len(s.new)
	for ; edits >= 0; edits-- {
		before, center, diagonal := s.rounds[edits], edits+1, x-y
		previous := diagonal - 1
		if goesDown(before, center, edits, diagonal) {
			previous = diagonal + 1
		}
		fromX := int(before[center+previous])
		fromY := fromX - previous
		for x > max(fromX, 0) && y > max(fromY, 0) && s.old[x-1] == s.new[y-1] {
			x, y = x-1, y-1
			pairs = append(pairs, pair{x, y})
		}
		x, y = fromX, fromY
	}
	slices.Reverse(pairs)
	return pairs
}
