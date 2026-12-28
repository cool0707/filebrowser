package iteminfo

import "testing"

func TestNameMatcher(t *testing.T) {
	terms := func(values ...string) SearchOptions { return SearchOptions{Terms: values} }
	exact := func(value string) SearchOptions {
		return SearchOptions{Terms: []string{value}, Conditions: map[string]bool{"exact": true}}
	}
	tests := []struct {
		desc     string
		opts     SearchOptions
		wildcard bool
		name     string
		want     int
	}{
		{"substring", terms("port"), false, "Report.pdf", matchInside},
		{"case-insensitive prefix", terms("rep"), false, "REPORT.pdf", matchPrefix},
		{"whole name", terms("readme"), false, "README", matchWhole},
		{"no match", terms("xyz"), false, "Report.pdf", matchNone},
		{"one character", terms("書"), false, "請求書.pdf", matchInside},
		{"two characters", terms("請求"), false, "請求書.pdf", matchPrefix},
		{"words in order", terms("blade runner"), false, "Blade.The.Runner.mkv", matchPrefix},
		{"words out of order", terms("runner blade"), false, "Blade Runner.mkv", matchNone},
		{"words do not overlap", terms("ab bc"), false, "abc", matchNone},
		{"ideographic space separates words", terms("請求　控え"), false, "請求書_控え.pdf", matchPrefix},
		{"quoted keeps spaces", SearchOptions{Terms: []string{"new folder"}, Quoted: true}, false, "new.folder", matchNone},
		{"glob characters are literal", terms("a?b*c"), false, "aXbYc", matchNone},
		{"brackets are literal", terms("test[1]"), false, "my test[1].txt", matchInside},
		{"sql wildcards are literal", terms("my_file"), false, "myXfile.txt", matchNone},
		{"decomposed name", terms("が"), false, "か\u3099ぞう.png", matchPrefix},
		{"decomposed term", terms("か\u3099"), false, "がぞう.png", matchPrefix},
		{"full width name", terms("abc1"), false, "ＡＢＣ１.txt", matchPrefix},
		{"half width kana", terms("データ"), false, "ﾃﾞｰﾀ.csv", matchPrefix},
		{"non-ASCII case", terms("ärger"), false, "ÄRGER.txt", matchPrefix},
		{"any term", terms("xyz", "port"), false, "Report.pdf", matchInside},
		{"all terms", SearchOptions{Terms: []string{"rep", "pdf"}, MatchAllTerms: true}, false, "Report.pdf", matchPrefix},
		{"all terms, one missing", SearchOptions{Terms: []string{"rep", "txt"}, MatchAllTerms: true}, false, "Report.pdf", matchNone},
		{"case:exact", exact("Report"), false, "Report.pdf", matchPrefix},
		{"case:exact differs", exact("report"), false, "Report.pdf", matchNone},
		{"wildcard", terms("new*folder"), true, "NEW-folder", matchInside},
		{"wildcard covers the whole name", terms("new"), true, "new.txt", matchNone},
	}
	for _, tt := range tests {
		t.Run(tt.desc, func(t *testing.T) {
			got, ok := NewNameMatcher(tt.opts, tt.wildcard).Match(tt.name, FoldName(tt.name))
			if ok != (tt.want != matchNone) || (ok && got != tt.want) {
				t.Errorf("Match(%q) = %d, %v, want rank %d", tt.name, got, ok, tt.want)
			}
			names := "other\n" + FoldName(tt.name) + "\n"
			if ok && !NewNameMatcher(tt.opts, tt.wildcard).MatchesAny(names) {
				t.Errorf("MatchesAny(%q) = false although a name matches", names)
			}
		})
	}

	either := NewNameMatcher(terms("a", "b"), false)
	both := NewNameMatcher(SearchOptions{Terms: []string{"a", "b"}, MatchAllTerms: true}, false)
	if !either.MatchesAny("b\n") || either.MatchesAny("c\n") || both.MatchesAny("b\n") || !both.MatchesAny("ab\n") {
		t.Error("MatchesAny does not follow how the terms are combined")
	}

	if NewNameMatcher(terms("", "  "), false) != nil {
		t.Error("blank terms should not produce a matcher")
	}
}

func TestMatchGlob(t *testing.T) {
	tests := []struct {
		pattern, name string
		want          bool
	}{
		{"*", "", true},
		{"", "a", false},
		{"*.txt", "a.txt.txt", true},
		{"*.txt", "a.txt.bak", false},
		{"a*b*c", "aXbXbc", true},
		{"a**c", "abc", true},
		{"?", "書", true},
		{"?", "", false},
		{"請?書*", "請求書.pdf", true},
		{"[a-c]x", "bx", true},
		{"[a-c]x", "dx", false},
		{"[^a-c]x", "dx", true},
		{"[^a-c]x", "bx", false},
		{"[]]", "]", true},
		{"[a-]", "-", true},
		{"[*]", "*", true},
		{"[*]", "a", false},
		{"[ab", "a", false},
		{"img_[0-9][0-9].jpg", "img_07.jpg", true},
	}
	for _, tt := range tests {
		if got := matchGlob(tt.pattern, tt.name); got != tt.want {
			t.Errorf("matchGlob(%q, %q) = %v, want %v", tt.pattern, tt.name, got, tt.want)
		}
	}
}

func TestMatchesFilters(t *testing.T) {
	tests := []struct {
		desc     string
		opts     SearchOptions
		name     string
		mimeType string
		size     int64
		modified int64
		want     bool
	}{
		{"image", SearchOptions{Conditions: map[string]bool{"image": true}}, "a.jpg", "image/jpeg", 0, 0, true},
		{"not an image", SearchOptions{Conditions: map[string]bool{"image": true}}, "a.txt", "text/plain", 0, 0, false},
		{"doc by extension", SearchOptions{Conditions: map[string]bool{"doc": true}}, "A.DOCX", "blob", 0, 0, true},
		{"file", SearchOptions{Conditions: map[string]bool{"dir": false}}, "a.jpg", "image/jpeg", 0, 0, true},
		{"file excludes folders", SearchOptions{Conditions: map[string]bool{"dir": false}}, "pics", "directory", 0, 0, false},
		{"folder", SearchOptions{Conditions: map[string]bool{"dir": true}}, "pics", "directory", 0, 0, true},
		{"larger", SearchOptions{Conditions: map[string]bool{"larger": true}, LargerThan: 1}, "a", "blob", 1 << 20, 0, false},
		{"smaller", SearchOptions{Conditions: map[string]bool{"smaller": true}, SmallerThan: 1}, "a", "blob", 1<<20 - 1, 0, true},
		{"older", SearchOptions{ModifiedOlderThan: 100}, "a", "blob", 0, 99, true},
		{"older excludes the bound", SearchOptions{ModifiedOlderThan: 100}, "a", "blob", 0, 100, false},
		{"newer includes the bound", SearchOptions{ModifiedNewerThan: 100}, "a", "blob", 0, 100, true},
	}
	for _, tt := range tests {
		if got := tt.opts.MatchesFilters(tt.name, tt.mimeType, tt.size, tt.modified); got != tt.want {
			t.Errorf("%s: got %v, want %v", tt.desc, got, tt.want)
		}
	}
}
