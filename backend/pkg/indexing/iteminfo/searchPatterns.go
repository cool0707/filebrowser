package iteminfo

import (
	"path/filepath"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// How well a name matches a search; lower is better.
const (
	matchWhole = iota
	matchPrefix
	matchInside
	matchNone
)

// FoldName returns the form of a file name or search term that searches compare unless
// case:exact is used. Besides upper and lower case it unifies the ways the same text can
// be encoded: full and half width characters, and the decomposed names macOS writes
// ("か" followed by a separate voiced sound mark instead of "が").
func FoldName(s string) string {
	for i := 0; i < len(s); i++ {
		if s[i] >= utf8.RuneSelf {
			return strings.ToLower(norm.NFKC.String(s))
		}
	}
	return strings.ToLower(s)
}

// NameMatcher matches file names against the terms of a search.
type NameMatcher struct {
	terms     []nameTerm
	exactCase bool
	matchAll  bool
}

type nameTerm struct {
	glob  string   // pattern for the whole name; used instead of parts when set
	parts []string // substrings that must appear in this order
}

// NewNameMatcher builds the matcher for a search, or nil when the search has no terms.
// By default the words of a term must appear in order with anything between them. A
// quoted term is one literal substring. With useWildcard a term is a GLOB pattern for
// the whole name.
func NewNameMatcher(opts SearchOptions, useWildcard bool) *NameMatcher {
	m := &NameMatcher{exactCase: opts.Conditions["exact"], matchAll: opts.MatchAllTerms}
	for _, text := range opts.Terms {
		if !m.exactCase {
			text = FoldName(text)
		}
		var term nameTerm
		switch {
		case useWildcard:
			term.glob = text
		case opts.Quoted && text != "":
			term.parts = []string{text}
		default:
			term.parts = strings.Fields(text)
		}
		if term.glob != "" || len(term.parts) > 0 {
			m.terms = append(m.terms, term)
		}
	}
	if len(m.terms) == 0 {
		return nil
	}
	return m
}

// Match reports whether a name matches and how well: 0 when a term is the whole name,
// 1 when the name starts with a term and 2 otherwise. folded must be FoldName(name).
func (m *NameMatcher) Match(name, folded string) (rank int, ok bool) {
	if !m.exactCase {
		name = folded
	}
	best := matchNone
	for i := range m.terms {
		rank := m.terms[i].match(name)
		if rank == matchNone {
			if m.matchAll {
				return 0, false
			}
			continue
		}
		best = min(best, rank)
	}
	return best, best != matchNone
}

// MatchesAny is a fast check whether any of the given names could match. It takes the
// folded names joined with line breaks, and may report true when none of them matches.
func (m *NameMatcher) MatchesAny(folded string) bool {
	if m.exactCase {
		return true
	}
	for i := range m.terms {
		if m.terms[i].mayMatch(folded) != m.matchAll {
			return !m.matchAll
		}
	}
	return m.matchAll
}

func (t *nameTerm) mayMatch(names string) bool {
	for _, part := range t.parts {
		if !strings.Contains(names, part) {
			return false
		}
	}
	return true
}

func (t *nameTerm) match(name string) int {
	if t.glob != "" {
		if matchGlob(t.glob, name) {
			return matchInside
		}
		return matchNone
	}
	rank := matchInside
	rest := name
	for i, part := range t.parts {
		at := strings.Index(rest, part)
		if at < 0 {
			return matchNone
		}
		if i == 0 && at == 0 {
			rank = matchPrefix
		}
		rest = rest[at+len(part):]
	}
	if len(t.parts) == 1 && name == t.parts[0] {
		return matchWhole
	}
	return rank
}

// matchGlob reports whether name matches an SQLite GLOB pattern: "*" is any text, "?" any
// single character, and "[abc]", "[a-z]" and "[^a]" character classes.
func matchGlob(pattern, name string) bool {
	// Where to resume when the text after the last "*" does not match.
	retryPattern, retryName := "", ""
	canRetry := false
	for {
		if pattern != "" && pattern[0] == '*' {
			pattern = pattern[1:]
			retryPattern, retryName, canRetry = pattern, name, true
			continue
		}
		if pattern == "" && name == "" {
			return true
		}
		if pattern != "" && name != "" {
			if rest, size, ok := matchGlobChar(pattern, name); ok {
				pattern, name = rest, name[size:]
				continue
			}
		}
		if !canRetry || retryName == "" {
			return false
		}
		_, size := utf8.DecodeRuneInString(retryName)
		retryName = retryName[size:]
		pattern, name = retryPattern, retryName
	}
}

// matchGlobChar matches the first character of name against the first element of pattern.
// It returns the rest of the pattern and the size of the matched character.
func matchGlobChar(pattern, name string) (rest string, size int, ok bool) {
	char, size := utf8.DecodeRuneInString(name)
	want, wantSize := utf8.DecodeRuneInString(pattern)
	rest = pattern[wantSize:]
	switch want {
	case '?':
		return rest, size, true
	case '[':
		inClass, afterClass, valid := matchGlobClass(rest, char)
		return afterClass, size, valid && inClass
	default:
		return rest, size, char == want
	}
}

// matchGlobClass matches char against a class whose opening "[" was already consumed.
// valid is false when the class is never closed, which matches nothing in SQLite.
func matchGlobClass(class string, char rune) (match bool, rest string, valid bool) {
	negate := strings.HasPrefix(class, "^")
	if negate {
		class = class[1:]
	}
	var previous rune = -1
	for first := true; class != ""; first = false {
		c, size := utf8.DecodeRuneInString(class)
		class = class[size:]
		if c == ']' && !first {
			return match != negate, class, true
		}
		if c == '-' && previous >= 0 && class != "" && class[0] != ']' {
			end, endSize := utf8.DecodeRuneInString(class)
			class = class[endSize:]
			match = match || (previous <= char && char <= end)
			previous = -1
			continue
		}
		match = match || c == char
		previous = c
	}
	return false, "", false
}

// HasFilters reports whether the search is limited by type, size or date.
func (o *SearchOptions) HasFilters() bool {
	for condition := range o.Conditions {
		if condition != "exact" {
			return true
		}
	}
	return o.ModifiedOlderThan > 0 || o.ModifiedNewerThan > 0
}

// MatchesModified reports whether a modification time (Unix seconds) is within the
// searched dates.
func (o *SearchOptions) MatchesModified(modified int64) bool {
	return (o.ModifiedNewerThan <= 0 || modified >= o.ModifiedNewerThan) &&
		(o.ModifiedOlderThan <= 0 || modified < o.ModifiedOlderThan)
}

// MatchesFilters applies the type, size and date filters.
func (o *SearchOptions) MatchesFilters(name, mimeType string, size, modified int64) bool {
	if !o.MatchesModified(modified) {
		return false
	}
	for condition, want := range o.Conditions {
		switch condition {
		case "exact":
		case "larger":
			if o.LargerThan > 0 && size <= int64(o.LargerThan)*1024*1024 {
				return false
			}
		case "smaller":
			if o.SmallerThan > 0 && size >= int64(o.SmallerThan)*1024*1024 {
				return false
			}
		case "dir":
			if (mimeType == "directory") != want {
				return false
			}
		default:
			if IsMatchingDetectedType(mimeType, strings.ToLower(filepath.Ext(name)), condition) != want {
				return false
			}
		}
	}
	return true
}
