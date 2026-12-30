package sigma

import (
	"encoding/json"
	"math"
	"strconv"
)

// comparison evaluates scalar measurements without truncating fractional input.
type comparison struct {
	key, op   string
	threshold float64
}

func (c comparison) matches(value interface{}) bool {
	n, ok := measurementValue(value)
	if !ok {
		return false
	}
	switch c.op {
	case "gt":
		return n > c.threshold
	case "gte":
		return n >= c.threshold
	case "lt":
		return n < c.threshold
	case "lte":
		return n <= c.threshold
	}
	return false
}

// Only accept the range in which consecutive integers remain distinguishable.
func measurementValue(value interface{}) (float64, bool) {
	var n float64
	switch v := value.(type) {
	case int:
		n = float64(v)
	case int32:
		n = float64(v)
	case int64:
		n = float64(v)
	case uint:
		n = float64(v)
	case uint32:
		n = float64(v)
	case uint64:
		n = float64(v)
	case float32:
		n = float64(v)
	case float64:
		n = v
	case json.Number:
		return measurementValue(v.String())
	case string:
		parsed, err := strconv.ParseFloat(v, 64)
		if err != nil {
			return 0, false
		}
		n = parsed
	default:
		return 0, false
	}
	return n, math.Abs(n) < 1<<53
}
