package sigma

import (
	"fmt"
	"net/netip"
)

// Parse prefixes once when the rule is compiled.
type cidrMatcher []netip.Prefix

func newCIDRMatcher(value interface{}) (cidrMatcher, error) {
	values, ok := value.([]interface{})
	if !ok {
		values = []interface{}{value}
	}
	if len(values) == 0 {
		return nil, fmt.Errorf("empty CIDR list")
	}
	matcher := make(cidrMatcher, 0, len(values))
	for _, v := range values {
		s, ok := v.(string)
		if !ok {
			return nil, fmt.Errorf("expected a CIDR string, got %T", v)
		}
		prefix, err := netip.ParsePrefix(s)
		if err != nil {
			return nil, err
		}
		matcher = append(matcher, prefix)
	}
	return matcher, nil
}
func (m cidrMatcher) StringMatch(s string) bool {
	addr, err := netip.ParseAddr(s)
	if err != nil {
		return false
	}
	for _, prefix := range m {
		if prefix.Contains(addr) {
			return true
		}
	}
	return false
}
