package dfa

import "github.com/paulgriffiths/gods/sets"

// Dfa implements a deterministic finite automaton.
type Dfa struct {
	Q      int            // Number of states
	S      []rune         // Alphabet
	D      []map[rune]int // Transition function
	Start  int            // Start state
	Accept sets.SetInt    // Set of accepting states
}

// Accepts returns true if the DFA accepts the provided string.
func (d Dfa) Accepts(input string) bool {
	currentState := d.Start
	ok := false

	for _, letter := range input {
		currentState, ok = d.D[currentState][letter]
		if !ok {
			return false
		}
	}

	return d.Accept.Contains(currentState)
}

// Equivalent reports whether d and o accept the same language.
//
// The comparison is independent of how the two automata number their
// states: it performs a breadth-first search over the product of the
// two machines and returns false as soon as it reaches a pair of states
// that disagree on acceptance. This is the notion of equivalence that
// matters when comparing the output of a conversion such as Nfa.ToDfa
// against an expected answer, since equivalent automata may number their
// states differently.
//
// A missing transition is treated as a transition to an implicit,
// non-accepting dead state, so a machine that omits its dead states
// compares equal to an equivalent machine that includes them explicitly.
// The languages are compared over the union of the two alphabets.
func (d Dfa) Equivalent(o Dfa) bool {
	// dead represents the implicit, non-accepting sink reached on a
	// missing transition.
	const dead = -1

	step := func(m Dfa, state int, letter rune) int {
		if state == dead {
			return dead
		}
		if next, ok := m.D[state][letter]; ok {
			return next
		}
		return dead
	}

	accepts := func(m Dfa, state int) bool {
		return state != dead && m.Accept.Contains(state)
	}

	alphabet := map[rune]bool{}
	for _, r := range d.S {
		alphabet[r] = true
	}
	for _, r := range o.S {
		alphabet[r] = true
	}

	type pair struct{ a, b int }
	start := pair{d.Start, o.Start}
	seen := map[pair]bool{start: true}
	queue := []pair{start}

	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]

		if accepts(d, p.a) != accepts(o, p.b) {
			return false
		}

		for letter := range alphabet {
			next := pair{step(d, p.a, letter), step(o, p.b, letter)}
			if !seen[next] {
				seen[next] = true
				queue = append(queue, next)
			}
		}
	}

	return true
}
