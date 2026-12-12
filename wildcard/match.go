// Copyright (c) 2015-2023 MinIO, Inc.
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

import "strings"

// MatchSimple - finds whether the text matches/satisfies the pattern string.
// supports '*' wildcard in the pattern and ? for single characters.
// Only difference to Match is that `?` at the end is optional,
// meaning `a?` pattern will match name `a`.
func MatchSimple(pattern, name string) bool {
	if pattern == "" {
		return name == pattern
	}
	if pattern == "*" {
		return true
	}
	// Do an extended wildcard '*' and '?' match.
	return deepMatchRune(name, pattern, true)
}

// Match -  finds whether the text matches/satisfies the pattern string.
// supports  '*' and '?' wildcards in the pattern string.
// unlike path.Match(), considers a path as a flat name space while matching the pattern.
// The difference is illustrated in the example here https://play.golang.org/p/Ega9qgD4Qz .
func Match(pattern, name string) (matched bool) {
	if pattern == "" {
		return name == pattern
	}
	if pattern == "*" {
		return true
	}
	// Do an extended wildcard '*' and '?' match.
	return deepMatchRune(name, pattern, false)
}

// deepMatchRune reports whether str matches pattern. A '?' matches one
// byte; with simple set, a '?' met once str is used up ends the match as
// a success, whatever follows it in the pattern. A '*' matches any run of
// bytes, and a trailing '*' matches any rest.
//
// The search keeps the semantics of the recursive matcher it replaces, but
// remembers, for every star, the earliest position from which the rest of
// the pattern is known not to match. Each (position, star) pair is then
// tried at most once, so a pattern of M bytes is matched against a name of
// N bytes in O(N*M) steps rather than in time that grows exponentially with
// the number of stars.
func deepMatchRune(str, pattern string, simple bool) bool {
	m := matcher{str: str, pattern: pattern, simple: simple}
	if stars := strings.Count(pattern, "*"); stars > 1 {
		// A star reached a second time needs the record; with one star
		// the search reaches it once at most.
		if stars <= len(m.buf) {
			m.failedFrom = m.buf[:stars]
		} else {
			m.failedFrom = make([]int, stars)
		}
		for k := range m.failedFrom {
			m.failedFrom[k] = len(str) + 1
		}
	}
	return m.matchFrom(0, 0, 0)
}

// matcher holds one match of a name against a pattern.
type matcher struct {
	str, pattern string
	simple       bool
	// failedFrom[k] is the smallest position i for which str[i:] is known
	// not to match the pattern from its k-th star (counted from 0) on;
	// len(str)+1 while no such position is known. A star matches more of
	// str as the position falls, so every later position fails as well.
	failedFrom []int
	buf        [8]int
}

// matchFrom reports whether str[i:] matches pattern[j:], where k stars
// precede position j in the pattern. A true result anywhere is the result
// of the whole match: the search only ever chooses between alternatives.
func (m *matcher) matchFrom(i, j, k int) bool {
	for j < len(m.pattern) {
		switch m.pattern[j] {
		case '*':
			if j == len(m.pattern)-1 {
				return true // Pattern ends with this star
			}
			return m.matchStar(i, j, k)
		case '?':
			if i == len(m.str) {
				return m.simple
			}
		default:
			if i == len(m.str) || m.str[i] != m.pattern[j] {
				return false
			}
		}
		i++
		j++
	}
	return i == len(m.str)
}

// matchStar reports whether str[i:] matches pattern[j:], where pattern[j]
// is the k-th star and not the last byte of the pattern: the star takes
// str[i:t] for some t, and str[t:] must match the rest.
func (m *matcher) matchStar(i, j, k int) bool {
	limit := len(m.str) + 1
	if m.failedFrom != nil {
		limit = m.failedFrom[k]
	}
	for t := i; t < limit; t++ {
		if m.matchFrom(t, j+1, k+1) {
			return true
		}
	}
	if m.failedFrom != nil && i < limit {
		m.failedFrom[k] = i
	}
	return false
}

// MatchAsPatternPrefix matches text as a prefix of the given pattern. Examples:
//
//	| Pattern | Text    | Match Result |
//	====================================
//	| abc*    | ab      | True         |
//	| abc*    | abd     | False        |
//	| abc*c   | abcd    | True         |
//	| ab*??d  | abxxc   | True         |
//	| ab*??d  | abxc    | True         |
//	| ab??d   | abxc    | True         |
//	| ab??d   | abc     | True         |
//	| ab??d   | abcxdd  | False        |
//
// This function is only useful in some special situations.
func MatchAsPatternPrefix(pattern, text string) bool {
	for i := 0; i < len(text) && i < len(pattern); i++ {
		if pattern[i] == '*' {
			return true
		}
		if pattern[i] == '?' {
			continue
		}
		if pattern[i] != text[i] {
			return false
		}
	}
	return len(text) <= len(pattern)
}
