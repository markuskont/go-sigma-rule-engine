package sigma

import "testing"

type integerEvent string

func (e integerEvent) Keywords() ([]string, bool)      { return []string{string(e)}, true }
func (integerEvent) Select(string) (interface{}, bool) { return nil, false }

func TestIntegerKeywordList(t *testing.T) {
	r, err := RuleFromYAML([]byte("detection:\n  values: [0, 6, -1]\n  condition: values\n"))
	if err != nil {
		t.Fatal(err)
	}
	tree, err := NewTree(RuleHandle{Rule: r})
	if err != nil {
		t.Fatal(err)
	}
	for text, want := range map[string]bool{"0": true, "6": true, "-1": true, "60": false, "16": false, "1": false, "": false} {
		if got, _ := tree.Match(integerEvent(text)); got != want {
			t.Errorf("%q: got %t, want %t", text, got, want)
		}
	}
}
