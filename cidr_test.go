package sigma

import "testing"

type addressEvent map[string]interface{}

func (e addressEvent) Select(k string) (interface{}, bool) { v, ok := e[k]; return v, ok }
func (addressEvent) Keywords() ([]string, bool)            { return nil, false }

func TestCIDR(t *testing.T) {
	for _, tc := range []struct {
		value, ip string
		want      bool
	}{
		{"'192.0.2.0/24'", "192.0.2.255", true},
		{"'192.0.2.0/24'", "192.0.3.0", false},
		{"['192.0.2.0/24', '2001:db8::/32']", "2001:db8::1", true},
		{"['192.0.2.0/24', '2001:db8::/32']", "192.0.2.0", true},
		{"'2001:db8::/32'", "2001:db9::1", false},
		{"'0.0.0.0/0'", "not an address", false},
	} {
		r, err := RuleFromYAML([]byte("detection:\n  selection:\n    ip|cidr: " + tc.value + "\n  condition: selection\n"))
		if err != nil {
			t.Fatal(err)
		}
		tree, err := NewTree(RuleHandle{Rule: r})
		if err != nil {
			t.Fatal(err)
		}
		if got, ok := tree.Match(addressEvent{"ip": tc.ip}); !ok || got != tc.want {
			t.Errorf("%s in %s: got %t, want %t", tc.ip, tc.value, got, tc.want)
		}
		if got, ok := tree.Match(addressEvent{}); got || ok {
			t.Error("missing address should be inapplicable")
		}
	}
}
func TestInvalidCIDR(t *testing.T) {
	for _, v := range []interface{}{12, "192.0.2.0/33", []interface{}{}, []interface{}{"::1/128", false}, []interface{}{"::1/128", "invalid"}} {
		if _, err := NewSelectionBranch(map[interface{}]interface{}{"ip|cidr": v}, false); err == nil {
			t.Errorf("accepted %v", v)
		}
	}
}
