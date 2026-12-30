package sigma

import (
	"encoding/json"
	"math"
	"testing"
)

type numberEvent map[string]interface{}

func (e numberEvent) Select(k string) (interface{}, bool) { v, ok := e[k]; return v, ok }
func (numberEvent) Keywords() ([]string, bool)            { return nil, false }

func TestIntegerSelectionInput(t *testing.T) {
	b, err := NewSelectionBranch(map[interface{}]interface{}{"value": 6}, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range []interface{}{6, int32(6), uint64(6), float64(6), json.Number("6"), "6"} {
		if hit, ok := b.Match(numberEvent{"value": x}); !hit || !ok {
			t.Errorf("%T did not match", x)
		}
	}
	for _, x := range []interface{}{nil, true, []string{"6"}, 6.9, "invalid", math.NaN(), math.Inf(1)} {
		if hit, ok := b.Match(numberEvent{"value": x}); hit || !ok {
			t.Errorf("unexpected result for %v", x)
		}
	}
	if hit, ok := b.Match(numberEvent{}); hit || ok {
		t.Error("missing field should be inapplicable")
	}
	b, err = NewSelectionBranch(map[interface{}]interface{}{"value": -1}, false)
	if err != nil {
		t.Fatal(err)
	}
	if hit, _ := b.Match(numberEvent{"value": uint64(math.MaxUint64)}); hit {
		t.Error("overflow matched -1")
	}
}
