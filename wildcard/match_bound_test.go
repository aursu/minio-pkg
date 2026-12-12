// Copyright (c) 2015-2026 MinIO, Inc.
//
// This file is part of MinIO Object Storage stack
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <http://www.gnu.org/licenses/>.

package wildcard

import (
	"strings"
	"testing"
	"time"
)

// recursiveMatch is the matcher of v3.1.3, kept as the reference the
// bounded search must agree with. Its cost grows exponentially with the
// number of stars in the pattern (fork note 01).
func recursiveMatch(str, pattern string, simple bool) bool {
	for len(pattern) > 0 {
		switch pattern[0] {
		default:
			if len(str) == 0 || str[0] != pattern[0] {
				return false
			}
		case '?':
			if len(str) == 0 {
				return simple
			}
		case '*':
			return len(pattern) == 1 ||
				recursiveMatch(str, pattern[1:], simple) ||
				(len(str) > 0 && recursiveMatch(str[1:], pattern, simple))
		}
		str = str[1:]
		pattern = pattern[1:]
	}
	return len(str) == 0 && len(pattern) == 0
}

// allWords returns every word of length 0..maxLen over alphabet.
func allWords(alphabet string, maxLen int) []string {
	words := []string{""}
	level := []string{""}
	for n := 1; n <= maxLen; n++ {
		next := make([]string, 0, len(level)*len(alphabet))
		for _, w := range level {
			for i := 0; i < len(alphabet); i++ {
				next = append(next, w+alphabet[i:i+1])
			}
		}
		words = append(words, next...)
		level = next
	}
	return words
}

// TestBoundedMatchAgreesExhaustively compares the bounded search with the
// recursive matcher on every pattern of up to 6 bytes over "ab*?" and
// every name of up to 7 bytes over "ab", in both modes. The alphabet
// holds every kind of pattern byte, and the sizes reach patterns with a
// '?' after several stars, the case where the simple mode ends a match
// early.
func TestBoundedMatchAgreesExhaustively(t *testing.T) {
	patterns := allWords("ab*?", 6)
	names := allWords("ab", 7)
	for _, pattern := range patterns {
		for _, name := range names {
			for _, simple := range []bool{false, true} {
				want := recursiveMatch(name, pattern, simple)
				if got := deepMatchRune(name, pattern, simple); got != want {
					t.Fatalf("deepMatchRune(%q, %q, simple=%v) = %v, recursive matcher says %v",
						name, pattern, simple, got, want)
				}
			}
		}
	}
}

// TestBoundedMatchManyStars covers patterns with more stars than the
// matcher's fixed record holds, where the record is allocated.
func TestBoundedMatchManyStars(t *testing.T) {
	cases := []struct {
		pattern, name string
		simple        bool
	}{
		{strings.Repeat("*a", 12) + "*", strings.Repeat("a", 12), false},
		{strings.Repeat("*a", 12) + "*", strings.Repeat("a", 11), false},
		{strings.Repeat("*a", 10) + "b", strings.Repeat("a", 14), false},
		{strings.Repeat("*a", 10) + "b", strings.Repeat("a", 14) + "b", false},
		{strings.Repeat("*?", 9) + "x", strings.Repeat("y", 9) + "x", false},
		{strings.Repeat("*a", 9) + "?b", strings.Repeat("a", 9), true},
		{strings.Repeat("*a", 9) + "?b", strings.Repeat("a", 9), false},
	}
	for _, c := range cases {
		want := recursiveMatch(c.name, c.pattern, c.simple)
		if got := deepMatchRune(c.name, c.pattern, c.simple); got != want {
			t.Errorf("deepMatchRune(%q, %q, simple=%v) = %v, recursive matcher says %v",
				c.name, c.pattern, c.simple, got, want)
		}
	}
}

// FuzzBoundedMatch compares the bounded search with the recursive matcher
// on arbitrary inputs. Patterns with many stars are cut short, so that the
// reference itself finishes.
func FuzzBoundedMatch(f *testing.F) {
	f.Add("a*b?c*", "axxbyczz", false)
	f.Add("*a?*b", "axa", true)
	f.Add("ab??d", "abc", true)
	f.Add("*", "", false)
	f.Add("", "", true)
	f.Fuzz(func(t *testing.T, pattern, name string, simple bool) {
		if strings.Count(pattern, "*") > 6 || len(name) > 64 || len(pattern) > 64 {
			t.Skip()
		}
		want := recursiveMatch(name, pattern, simple)
		if got := deepMatchRune(name, pattern, simple); got != want {
			t.Fatalf("deepMatchRune(%q, %q, simple=%v) = %v, recursive matcher says %v",
				name, pattern, simple, got, want)
		}
	})
}

// TestMatchStarChainIsBounded is the case of fork note 01: a pattern of
// alternating stars and one byte that never completes against a long run
// of that byte. The recursive matcher needed about 20 s on one core for
// ten stars against 40 bytes; the bounded search needs microseconds, and
// the test allows far more than that so that a loaded runner passes.
func TestMatchStarChainIsBounded(t *testing.T) {
	pattern := "arn:aws:s3:::bucket/" + strings.Repeat("*a", 20) + "*b"
	name := "arn:aws:s3:::bucket/" + strings.Repeat("a", 1024)
	start := time.Now()
	if Match(pattern, name) || MatchSimple(pattern, name) {
		t.Fatalf("Match(%q, %d bytes of 'a') = true, want false", pattern, len(name))
	}
	if d := time.Since(start); d > 2*time.Second {
		t.Fatalf("two matches took %v; the search is not bounded", d)
	}
}

// TestMatchNoAllocation checks that patterns with up to eight stars match
// without a heap allocation: Match runs for every statement of every
// policy a request is checked against.
func TestMatchNoAllocation(t *testing.T) {
	pattern := "arn:aws:s3:::bucket/*/logs/*/day-??/*.gz"
	name := "arn:aws:s3:::bucket/tenant-1/logs/2026/day-12/part-0001.gz"
	if allocs := testing.AllocsPerRun(100, func() {
		if !Match(pattern, name) {
			t.Fatal("no match")
		}
	}); allocs != 0 {
		t.Fatalf("Match allocated %v times per run, want 0", allocs)
	}
}

func BenchmarkMatchPolicyPattern(b *testing.B) {
	pattern := "arn:aws:s3:::bucket/*/logs/*/day-??/*.gz"
	name := "arn:aws:s3:::bucket/tenant-1/logs/2026/day-12/part-0001.gz"
	for i := 0; i < b.N; i++ {
		Match(pattern, name)
	}
}

func BenchmarkRecursivePolicyPattern(b *testing.B) {
	pattern := "arn:aws:s3:::bucket/*/logs/*/day-??/*.gz"
	name := "arn:aws:s3:::bucket/tenant-1/logs/2026/day-12/part-0001.gz"
	for i := 0; i < b.N; i++ {
		recursiveMatch(name, pattern, false)
	}
}

func BenchmarkMatchStarChain(b *testing.B) {
	pattern := strings.Repeat("*a", 20) + "*b"
	name := strings.Repeat("a", 1024)
	for i := 0; i < b.N; i++ {
		Match(pattern, name)
	}
}
