package sigma

import "testing"

type keywordValues []string

func (v keywordValues) Keywords() ([]string, bool)      { return v, len(v) > 0 }
func (keywordValues) Select(string) (interface{}, bool) { return nil, false }

func TestAllKeywords(t *testing.T) {
	for _, name := range []string{"keywords", "terms"} {
		rule, err := RuleFromYAML([]byte("detection:\n  " + name + ":\n    '|all': [alpha, bravo]\n  condition: " + name + "\n"))
		if err != nil {
			t.Fatal(err)
		}
		tree, err := NewTree(RuleHandle{Rule: rule})
		if err != nil {
			t.Fatal(err)
		}
		for _, tc := range []struct {
			values keywordValues
			want   bool
		}{
			{keywordValues{"bravo and alpha"}, true},
			{keywordValues{"alpha", "bravo"}, true},
			{keywordValues{"only alpha"}, false},
			{keywordValues{"only bravo"}, false},
			{nil, false},
		} {
			if got, _ := tree.Match(tc.values); got != tc.want {
				t.Errorf("%v: got %t, want %t", tc.values, got, tc.want)
			}
		}
	}
}
func TestInvalidAllKeywords(t *testing.T) {
	for _, values := range []string{"[]", "[a, 2]", "null", "alpha"} {
		r, err := RuleFromYAML([]byte("detection:\n  keywords:\n    '|all': " + values + "\n  condition: keywords\n"))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := NewTree(RuleHandle{Rule: r}); err == nil {
			t.Errorf("accepted %s", values)
		}
	}
}
