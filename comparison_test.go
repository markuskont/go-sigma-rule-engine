package sigma

import (
	"encoding/json"
	"math"
	"testing"
)

type measurement map[string]interface{}

func (m measurement) Select(k string) (interface{}, bool) { v, ok := m[k]; return v, ok }
func (measurement) Keywords() ([]string, bool)            { return nil, false }

func TestComparisonModifiers(t *testing.T) {
	for op, want := range map[string][3]bool{"gt": {false, false, true}, "gte": {false, true, true}, "lt": {true, false, false}, "lte": {true, true, false}} {
		rule, err := RuleFromYAML([]byte("detection:\n  selection:\n    metric|" + op + ": 95\n  condition: selection\n"))
		if err != nil {
			t.Fatal(err)
		}
		tree, err := NewTree(RuleHandle{Rule: rule})
		if err != nil {
			t.Fatal(err)
		}
		for i, group := range [][]interface{}{{94.99, "94", int64(-2)}, {95, "95.0", json.Number("95")}, {95.1, uint64(96), "100"}} {
			for _, v := range group {
				if got, ok := tree.Match(measurement{"metric": v}); !ok || got != want[i] {
					t.Errorf("%v %s 95: got %v, want %v", v, op, got, want[i])
				}
			}
		}
		for _, v := range []interface{}{nil, "", "abc", true, math.NaN(), math.Inf(1)} {
			if hit, _ := tree.Match(measurement{"metric": v}); hit {
				t.Errorf("%v matched %s", v, op)
			}
		}
		if hit, ok := tree.Match(measurement{}); hit || ok {
			t.Error("missing metric should be inapplicable")
		}
	}
}
func TestInvalidComparison(t *testing.T) {
	for _, v := range []interface{}{nil, "not numeric", []interface{}{1, 2}, true} {
		if _, err := NewSelectionBranch(map[interface{}]interface{}{"metric|gte": v}, false); err == nil {
			t.Errorf("accepted %v", v)
		}
	}
}
