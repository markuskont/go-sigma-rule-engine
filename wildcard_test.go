package sigma

import "testing"

type wildcardEvent string

func (e wildcardEvent) Keywords() ([]string, bool)            { return []string{string(e)}, true }
func (e wildcardEvent) Select(key string) (interface{}, bool) { return nil, false }

func TestWildcardKeywordLists(t *testing.T) {
	for _, tc := range []struct {
		condition, message string
		want               bool
	}{
		{"all of selection_*", "alpha bravo", true},
		{"all of selection_*", "alpha charlie", true},
		{"all of selection_*", "alpha", false},
		{"1 of selection_*", "bravo", true},
		{"1 of selection_*", "delta", false},
	} {
		rule, err := RuleFromYAML([]byte("detection:\n  selection_first: [alpha]\n  selection_second: [bravo, charlie]\n  unrelated: [delta]\n  condition: " + tc.condition + "\n"))
		if err != nil {
			t.Fatal(err)
		}
		tree, err := NewTree(RuleHandle{Rule: rule})
		if err != nil {
			t.Fatal(err)
		}
		if got, ok := tree.Match(wildcardEvent(tc.message)); !ok || got != tc.want {
			t.Errorf("%s on %q: got (%v, %v), want (%v, true)", tc.condition, tc.message, got, ok, tc.want)
		}
	}
}
