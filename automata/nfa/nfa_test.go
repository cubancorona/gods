/*
NFA models used for testing taken from "Introduction to the Theory of
Computation", Third Edition, Michael Sipser. (C) 2013 Cengage Learning,
and from "Compilers", Second Edition, Aho, Lam, Sethi & Ullman, (C) 2007
Pearson Education, Inc.
*/
package nfa_test

import (
	"testing"

	"github.com/paulgriffiths/gods/automata/dfa"
	"github.com/paulgriffiths/gods/automata/nfa"
	"github.com/paulgriffiths/gods/sets"
)

// NFAs used by the acceptance tests below and, via TestToDfa, by the
// NFA-to-DFA conversion tests. Defining them here keeps a single source
// of truth so the conversion is exercised against every machine that has
// curated acceptance test cases.
var (
	// nfa1 recognizes (a|b)*abb. Compilers, figure 3.24.
	nfa1 = nfa.Nfa{
		4,
		[]rune{'a', 'b'},
		[]map[rune]sets.SetInt{
			{'a': sets.NewSetInt(0, 1), 'b': sets.NewSetInt(0)},
			{'b': sets.NewSetInt(2)},
			{'b': sets.NewSetInt(3)},
			{},
		},
		0,
		sets.NewSetInt(3),
	}

	// nfa2 recognizes aa*|bb*. Compilers, figure 3.26.
	nfa2 = nfa.Nfa{
		5,
		[]rune{'a', 'b'},
		[]map[rune]sets.SetInt{
			{0: sets.NewSetInt(1, 3)},
			{'a': sets.NewSetInt(2)},
			{'a': sets.NewSetInt(2)},
			{'b': sets.NewSetInt(4)},
			{'b': sets.NewSetInt(4)},
		},
		0,
		sets.NewSetInt(2, 4),
	}

	// nfa3 recognizes strings containing at least 2 'a's and ending with
	// a 'b'. Compilers, figure 3.29.
	nfa3 = nfa.Nfa{
		4,
		[]rune{'a', 'b'},
		[]map[rune]sets.SetInt{
			{'a': sets.NewSetInt(0, 1), 'b': sets.NewSetInt(0)},
			{'a': sets.NewSetInt(1, 2), 'b': sets.NewSetInt(1)},
			{
				0:   sets.NewSetInt(0),
				'a': sets.NewSetInt(2),
				'b': sets.NewSetInt(2, 3),
			},
			{},
		},
		0,
		sets.NewSetInt(3),
	}

	// nfa4 recognizes (a|b)*. Compilers, figure 3.30.
	nfa4 = nfa.Nfa{
		4,
		[]rune{'a', 'b'},
		[]map[rune]sets.SetInt{
			{0: sets.NewSetInt(3), 'a': sets.NewSetInt(1)},
			{0: sets.NewSetInt(0), 'b': sets.NewSetInt(2)},
			{0: sets.NewSetInt(1), 'b': sets.NewSetInt(3)},
			{0: sets.NewSetInt(2), 'a': sets.NewSetInt(0)},
		},
		0,
		sets.NewSetInt(3),
	}

	// nfa5 recognizes strings that have either 101 or 11 as a substring.
	// Introduction to the Theory of Computation, figure 1.27.
	nfa5 = nfa.Nfa{
		4,
		[]rune{'0', '1'},
		[]map[rune]sets.SetInt{
			{'0': sets.NewSetInt(0), '1': sets.NewSetInt(0, 1)},
			{0: sets.NewSetInt(2), '0': sets.NewSetInt(2)},
			{'1': sets.NewSetInt(3)},
			{'0': sets.NewSetInt(3), '1': sets.NewSetInt(3)},
		},
		0,
		sets.NewSetInt(3),
	}

	// nfa6 recognizes strings that have a '1' in the third position from
	// the end. Introduction to the Theory of Computation, figure 1.31.
	nfa6 = nfa.Nfa{
		4,
		[]rune{'0', '1'},
		[]map[rune]sets.SetInt{
			{'0': sets.NewSetInt(0), '1': sets.NewSetInt(0, 1)},
			{'0': sets.NewSetInt(2), '1': sets.NewSetInt(2)},
			{'0': sets.NewSetInt(3), '1': sets.NewSetInt(3)},
			{},
		},
		0,
		sets.NewSetInt(3),
	}

	// nfa7 recognizes strings of '0's where the total number of zeroes is
	// a multiple of 2 or 3. Introduction to the Theory of Computation,
	// figure 1.34.
	nfa7 = nfa.Nfa{
		6,
		[]rune{'0', '1'},
		[]map[rune]sets.SetInt{
			{0: sets.NewSetInt(1, 3)},
			{'0': sets.NewSetInt(2)},
			{'0': sets.NewSetInt(1)},
			{'0': sets.NewSetInt(4)},
			{'0': sets.NewSetInt(5)},
			{'0': sets.NewSetInt(3)},
		},
		0,
		sets.NewSetInt(1, 3),
	}

	// nfa8 recognizes (a|bba|baa|baa*ba)*. Introduction to the Theory of
	// Computation, figure 1.36.
	nfa8 = nfa.Nfa{
		3,
		[]rune{'a', 'b'},
		[]map[rune]sets.SetInt{
			{0: sets.NewSetInt(2), 'b': sets.NewSetInt(1)},
			{'a': sets.NewSetInt(1, 2), 'b': sets.NewSetInt(2)},
			{'a': sets.NewSetInt(0)},
		},
		0,
		sets.NewSetInt(0),
	}
)

// NFAs whose textbook sources also publish the equivalent DFA. Each is
// paired with that DFA in TestToDfa so the converter can be checked
// against an independent "accepted answer" as well as against the source
// NFA itself.
var (
	// nfaToida and its DFA.
	// https://www.cs.odu.edu/~toida/nerzic/390teched/regular/fa/nfa-2-dfa.html
	nfaToida = nfa.Nfa{
		4,
		[]rune{'a', 'b'},
		[]map[rune]sets.SetInt{
			{'a': sets.NewSetInt(1, 2)},
			{'a': sets.NewSetInt(1, 2)},
			{'b': sets.NewSetInt(3, 1)},
			{'a': sets.NewSetInt(1, 2)},
		},
		0,
		sets.NewSetInt(0, 1),
	}
	dfaToida = dfa.Dfa{
		Q: 3,
		S: []rune{'a', 'b'},
		D: []map[rune]int{
			{'a': 1},
			{'a': 1, 'b': 2},
			{'a': 1},
		},
		Start:  0,
		Accept: sets.NewSetInt(0, 1, 2),
	}

	// nfaLex recognizes (a|b)*abb and its DFA.
	// http://web.cecs.pdx.edu/~harry/compilers/slides/LexicalPart3.pdf
	nfaLex = nfa.Nfa{
		11,
		[]rune{'a', 'b'},
		[]map[rune]sets.SetInt{
			{0: sets.NewSetInt(1, 7)},
			{0: sets.NewSetInt(2, 4)},
			{'a': sets.NewSetInt(3)},
			{0: sets.NewSetInt(6)},
			{'b': sets.NewSetInt(5)},
			{0: sets.NewSetInt(6)},
			{0: sets.NewSetInt(7, 1)},
			{'a': sets.NewSetInt(8)},
			{'b': sets.NewSetInt(9)},
			{'b': sets.NewSetInt(10)},
			{},
		},
		0,
		sets.NewSetInt(10),
	}
	dfaLex = dfa.Dfa{
		Q: 5,
		S: []rune{'a', 'b'},
		D: []map[rune]int{
			{'a': 1, 'b': 2},
			{'a': 1, 'b': 3},
			{'a': 1, 'b': 2},
			{'a': 1, 'b': 4},
			{'a': 1, 'b': 2},
		},
		Start:  0,
		Accept: sets.NewSetInt(4),
	}

	// nfaGeeks and its DFA.
	// https://www.geeksforgeeks.org/theory-of-computation-conversion-from-nfa-to-dfa/
	nfaGeeks = nfa.Nfa{
		3,
		[]rune{'a', 'b'},
		[]map[rune]sets.SetInt{
			{'a': sets.NewSetInt(0, 1), 'b': sets.NewSetInt(0)},
			{'b': sets.NewSetInt(2)},
			{},
		},
		0,
		sets.NewSetInt(2),
	}
	dfaGeeks = dfa.Dfa{
		Q: 3,
		S: []rune{'a', 'b'},
		D: []map[rune]int{
			{'a': 1, 'b': 0},
			{'a': 1, 'b': 2},
			{'a': 1, 'b': 0},
		},
		Start:  0,
		Accept: sets.NewSetInt(2),
	}

	// nfaDepaul and its DFA.
	// http://condor.depaul.edu/glancast/444class/docs/nfa2dfa.html
	nfaDepaul = nfa.Nfa{
		5,
		[]rune{'a', 'b'},
		[]map[rune]sets.SetInt{
			{0: sets.NewSetInt(1), 'a': sets.NewSetInt(2)},
			{'a': sets.NewSetInt(4, 3)},
			{'b': sets.NewSetInt(3)},
			{'a': sets.NewSetInt(4), 'b': sets.NewSetInt(4)},
			{},
		},
		0,
		sets.NewSetInt(4),
	}
	dfaDepaul = dfa.Dfa{
		Q: 4,
		S: []rune{'a', 'b'},
		D: []map[rune]int{
			{'a': 1},
			{'a': 2, 'b': 3},
			{},
			{'a': 2, 'b': 2},
		},
		Start:  0,
		Accept: sets.NewSetInt(1, 2, 3),
	}
)

// NFA from Introduction to the Theory of Computation, figure 1.34.
func TestNfaEclosure1(t *testing.T) {
	n := nfa.Nfa{
		6,
		[]rune{'0', '1'},
		[]map[rune]sets.SetInt{
			{0: sets.NewSetInt(1, 2)},
			{'0': sets.NewSetInt(2)},
			{'0': sets.NewSetInt(1)},
			{'0': sets.NewSetInt(4)},
			{'0': sets.NewSetInt(5)},
			{'0': sets.NewSetInt(3)},
		},
		0,
		sets.NewSetInt(1, 3),
	}

	testCases := []sets.SetInt{
		sets.NewSetInt(0, 1, 2),
		sets.NewSetInt(1),
		sets.NewSetInt(2),
		sets.NewSetInt(3),
		sets.NewSetInt(4),
		sets.NewSetInt(5),
	}

	for i, tc := range testCases {
		s := n.Eclosure(sets.NewSetInt(i))
		if !s.Equals(tc) {
			t.Errorf("case %d, got %v, want %v", i+1, s, tc)
		}
	}
}

// NFA from Compilers, figure 3.34.
func TestNfaEclosure2(t *testing.T) {
	n := nfa.Nfa{
		11,
		[]rune{'a', 'b'},
		[]map[rune]sets.SetInt{
			{0: sets.NewSetInt(1, 7)},
			{0: sets.NewSetInt(2, 4)},
			{'a': sets.NewSetInt(3)},
			{0: sets.NewSetInt(6)},
			{'b': sets.NewSetInt(5)},
			{0: sets.NewSetInt(6)},
			{0: sets.NewSetInt(1, 7)},
			{'a': sets.NewSetInt(8)},
			{'b': sets.NewSetInt(9)},
			{'b': sets.NewSetInt(10)},
			{},
		},
		0,
		sets.NewSetInt(10),
	}

	testCases := []sets.SetInt{
		sets.NewSetInt(0, 1, 2, 4, 7),
		sets.NewSetInt(1, 2, 4),
		sets.NewSetInt(2),
		sets.NewSetInt(1, 2, 3, 4, 6, 7),
		sets.NewSetInt(4),
		sets.NewSetInt(1, 2, 4, 5, 6, 7),
		sets.NewSetInt(1, 2, 4, 6, 7),
		sets.NewSetInt(7),
		sets.NewSetInt(8),
		sets.NewSetInt(9),
		sets.NewSetInt(10),
	}

	for i, tc := range testCases {
		s := n.Eclosure(sets.NewSetInt(i))
		if !s.Equals(tc) {
			t.Errorf("case %d, got %v, want %v", i+1, s, tc)
		}
	}
}

// Nfa1 recognizes (a|b)*abb.
// Compilers, figure 3.24.
func TestNfa1(t *testing.T) {
	n := nfa1

	testCases := []struct {
		input  string
		result bool
	}{
		{"", false},
		{"a", false},
		{"b", false},
		{"aa", false},
		{"ab", false},
		{"ba", false},
		{"bb", false},
		{"aaa", false},
		{"aab", false},
		{"aba", false},
		{"abb", true},
		{"baa", false},
		{"bab", false},
		{"bba", false},
		{"bbb", false},
		{"aabb", true},
		{"babb", true},
		{"aaabb", true},
		{"ababb", true},
		{"baabb", true},
		{"bbabb", true},
		{"aaabba", false},
		{"ababba", false},
		{"baabba", false},
		{"bbabba", false},
		{"aaabbb", false},
		{"ababbb", false},
		{"baabbb", false},
		{"bbabbb", false},
		{"aaaaaaaabb", true},
		{"bbbbbbbabb", true},
		{"abababababb", true},
	}

	for _, tc := range testCases {
		if r := n.Accepts(tc.input); r != tc.result {
			t.Errorf("input %q, got %v, want %v", tc.input, r, tc.result)
		}
	}
}

// Nfa2 recognizes aa*|bb*
// Compilers, figure 3.26.
func TestNfa2(t *testing.T) {
	n := nfa2

	testCases := []struct {
		input  string
		result bool
	}{
		{"", false},
		{"a", true},
		{"b", true},
		{"aa", true},
		{"ab", false},
		{"ba", false},
		{"bb", true},
		{"aaa", true},
		{"aab", false},
		{"aba", false},
		{"abb", false},
		{"baa", false},
		{"bab", false},
		{"bba", false},
		{"bbb", true},
		{"abab", false},
		{"abba", false},
		{"baba", false},
		{"baab", false},
	}

	for _, tc := range testCases {
		if r := n.Accepts(tc.input); r != tc.result {
			t.Errorf("input %q, got %v, want %v", tc.input, r, tc.result)
		}
	}
}

// Nfa3 recognizes strings containing at least 2 'a's and
// ending with a 'b'.
// Compilers, figure 3.29.
func TestNfa3(t *testing.T) {
	n := nfa3

	testCases := []struct {
		input  string
		result bool
	}{
		{"", false},
		{"a", false},
		{"b", false},
		{"aa", false},
		{"ab", false},
		{"ba", false},
		{"bb", false},
		{"aaa", false},
		{"aab", true},
		{"aba", false},
		{"abb", false},
		{"baa", false},
		{"bab", false},
		{"bba", false},
		{"bbb", false},
		{"abab", true},
		{"abba", false},
		{"baba", false},
		{"baab", true},
		{"babbbbbbbbbbbbb", false},
		{"babbbbbbbbbbbba", false},
		{"babbbbbbbbbbbbab", true},
	}

	for _, tc := range testCases {
		if r := n.Accepts(tc.input); r != tc.result {
			t.Errorf("input %q, got %v, want %v", tc.input, r, tc.result)
		}
	}
}

// Nfa4 recognizes (a|b)*.
// Compilers, figure 3.30.
func TestNfa4(t *testing.T) {
	n := nfa4

	testCases := []struct {
		input  string
		result bool
	}{
		{"", true},
		{"a", true},
		{"b", true},
		{"aa", true},
		{"ab", true},
		{"ba", true},
		{"bb", true},
		{"aaa", true},
		{"aab", true},
		{"aba", true},
		{"abb", true},
		{"baa", true},
		{"bab", true},
		{"bba", true},
		{"bbb", true},
		{"abab", true},
		{"abba", true},
		{"baba", true},
		{"baab", true},
		{"abbbbbbbbbbbbb", true},
		{"abbbbbbbbbbbba", true},
	}

	for _, tc := range testCases {
		if r := n.Accepts(tc.input); r != tc.result {
			t.Errorf("input %q, got %v, want %v", tc.input, r, tc.result)
		}
	}
}

// Nfa5 recognizes strings that have either 101 or 11 as a substring.
// Introduction to the Theory of Computation, figure 1.27.
func TestNfa5(t *testing.T) {
	n := nfa5

	testCases := []struct {
		input  string
		result bool
	}{
		{"", false},
		{"0", false},
		{"1", false},
		{"00", false},
		{"01", false},
		{"10", false},
		{"11", true},
		{"000", false},
		{"001", false},
		{"010", false},
		{"011", true},
		{"100", false},
		{"101", true},
		{"110", true},
		{"111", true},
		{"001001001001001001001", false},
		{"0010010010011001001001", true},
		{"0010010010100001001001", true},
	}

	for _, tc := range testCases {
		if r := n.Accepts(tc.input); r != tc.result {
			t.Errorf("input %q, got %v, want %v", tc.input, r, tc.result)
		}
	}
}

// Nfa6 recognizes strings that have a '1' in the third position
// from the end.
// Introduction to the Theory of Computation, figure 1.31.
func TestNfa6(t *testing.T) {
	n := nfa6

	testCases := []struct {
		input  string
		result bool
	}{
		{"", false},
		{"0", false},
		{"1", false},
		{"00", false},
		{"01", false},
		{"10", false},
		{"11", false},
		{"000", false},
		{"001", false},
		{"010", false},
		{"011", false},
		{"100", true},
		{"101", true},
		{"110", true},
		{"111", true},
		{"10101010101010101010101010101", true},
		{"10101010101010101010101010001", false},
	}

	for _, tc := range testCases {
		if r := n.Accepts(tc.input); r != tc.result {
			t.Errorf("input %q, got %v, want %v", tc.input, r, tc.result)
		}
	}
}

// Nfa7 recognizes strings of '0's where the total number of zeroes
// is a multiple of 2 or 3.
// Introduction to the Theory of Computation, figure 1.34.
func TestNfa7(t *testing.T) {
	n := nfa7

	testCases := []struct {
		input  string
		result bool
	}{
		{"", true},
		{"0", false},
		{"00", true},
		{"000", true},
		{"0000", true},
		{"00000", false},
		{"000000", true},
		{"0000000", false},
		{"00000000", true},
		{"0000000000", true},
	}

	for _, tc := range testCases {
		if r := n.Accepts(tc.input); r != tc.result {
			t.Errorf("input %q, got %v, want %v", tc.input, r, tc.result)
		}
	}
}

// Nfa8 recognizes (a|bba|baa|baa*ba)*
// Introduction to the Theory of Computation, figure 1.36.
func TestNfa8(t *testing.T) {
	n := nfa8

	testCases := []struct {
		input  string
		result bool
	}{
		{"", true},
		{"a", true},
		{"b", false},
		{"aa", true},
		{"ab", false},
		{"ba", false},
		{"bb", false},
		{"aaa", true},
		{"aab", false},
		{"aba", false},
		{"abb", false},
		{"baa", true},
		{"bab", false},
		{"bba", true},
		{"bbb", false},
		{"baba", true},
		{"babba", false},
	}

	for _, tc := range testCases {
		if r := n.Accepts(tc.input); r != tc.result {
			t.Errorf("input %q, got %v, want %v", tc.input, r, tc.result)
		}
	}
}

// assertSameLanguage fails t unless the NFA and the DFA agree on the
// acceptance of every string over the NFA's alphabet up to length maxLen.
//
// Subset construction numbers the DFA's states according to Go's
// (randomized) map iteration order, so the converted DFA cannot be
// compared structurally to an expected machine. Comparing the languages
// the two machines accept is both stable across runs and the property
// that actually matters. For these small alphabets, exhaustively checking
// every short string gives strong, deterministic coverage.
func assertSameLanguage(t *testing.T, name string, n nfa.Nfa, d dfa.Dfa, maxLen int) {
	t.Helper()
	queue := []string{""}
	for len(queue) > 0 {
		s := queue[0]
		queue = queue[1:]
		if got, want := d.Accepts(s), n.Accepts(s); got != want {
			t.Errorf("%s: converted DFA and source NFA disagree on %q: dfa=%v nfa=%v",
				name, s, got, want)
		}
		if len(s) < maxLen {
			for _, r := range n.S {
				queue = append(queue, s+string(r))
			}
		}
	}
}

// TestToDfa checks that ToDfa produces a DFA equivalent to the source NFA.
//
// Equivalence is verified two ways: every NFA in this file is converted
// and exhaustively checked to accept the same short strings as its source
// NFA, and the machines whose textbook source also publishes the expected
// DFA are additionally checked for exact language equivalence against that
// "accepted answer" via Dfa.Equivalent, which is insensitive to state
// numbering.
func TestToDfa(t *testing.T) {
	// maxLen bounds the exhaustive string search. It comfortably exceeds
	// the state count of every DFA here, so any difference in the accepted
	// language is guaranteed to surface.
	const maxLen = 12

	nfas := []struct {
		name string
		n    nfa.Nfa
	}{
		{"nfa1", nfa1},
		{"nfa2", nfa2},
		{"nfa3", nfa3},
		{"nfa4", nfa4},
		{"nfa5", nfa5},
		{"nfa6", nfa6},
		{"nfa7", nfa7},
		{"nfa8", nfa8},
		{"nfaToida", nfaToida},
		{"nfaLex", nfaLex},
		{"nfaGeeks", nfaGeeks},
		{"nfaDepaul", nfaDepaul},
	}

	for _, tc := range nfas {
		d, err := tc.n.ToDfa()
		if err != nil {
			t.Errorf("%s: ToDfa returned error: %v", tc.name, err)
			continue
		}
		assertSameLanguage(t, tc.name, tc.n, d, maxLen)
	}

	// Machines whose source also publishes the equivalent DFA.
	references := []struct {
		name string
		n    nfa.Nfa
		want dfa.Dfa
	}{
		{"nfaToida", nfaToida, dfaToida},
		{"nfaLex", nfaLex, dfaLex},
		{"nfaGeeks", nfaGeeks, dfaGeeks},
		{"nfaDepaul", nfaDepaul, dfaDepaul},
	}

	for _, tc := range references {
		d, err := tc.n.ToDfa()
		if err != nil {
			t.Errorf("%s: ToDfa returned error: %v", tc.name, err)
			continue
		}
		if !d.Equivalent(tc.want) {
			t.Errorf("%s: converted DFA is not equivalent to the expected DFA", tc.name)
		}
	}
}

// TestToDfaStartStateAccepting is a focused regression test: an NFA that
// accepts the empty string must convert to a DFA that also accepts it.
// ToDfa previously left the start state's acceptance unset, so any NFA
// whose start state's e-closure contains an accepting state converted to
// a DFA that wrongly rejected the empty string.
func TestToDfaStartStateAccepting(t *testing.T) {
	testCases := []struct {
		name string
		n    nfa.Nfa
	}{
		{
			// The start state is itself accepting.
			"direct",
			nfa.Nfa{
				1,
				[]rune{'a'},
				[]map[rune]sets.SetInt{{}},
				0,
				sets.NewSetInt(0),
			},
		},
		{
			// The start state reaches an accepting state on an
			// e-transition.
			"via e-closure",
			nfa.Nfa{
				2,
				[]rune{'a'},
				[]map[rune]sets.SetInt{
					{0: sets.NewSetInt(1)},
					{},
				},
				0,
				sets.NewSetInt(1),
			},
		},
	}

	for _, tc := range testCases {
		d, err := tc.n.ToDfa()
		if err != nil {
			t.Fatalf("%s: ToDfa returned error: %v", tc.name, err)
		}
		if !d.Accepts("") {
			t.Errorf("%s: converted DFA should accept the empty string", tc.name)
		}
	}
}
