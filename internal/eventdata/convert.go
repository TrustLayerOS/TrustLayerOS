package eventdata

import "encoding/json"

// Float extracts a float from JSON-decoded event data.
func Float(v interface{}) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case float32:
		return float64(n), true
	case int:
		return float64(n), true
	case int32:
		return float64(n), true
	case int64:
		return float64(n), true
	case json.Number:
		f, err := n.Float64()
		return f, err == nil
	default:
		return 0, false
	}
}

// Floats extracts a []float64 from JSON arrays (often []interface{}).
func Floats(v interface{}) []float64 {
	switch s := v.(type) {
	case []float64:
		return s
	case []interface{}:
		out := make([]float64, 0, len(s))
		for _, item := range s {
			if f, ok := Float(item); ok {
				out = append(out, f)
			}
		}
		return out
	default:
		return nil
	}
}

func Bool(v interface{}) (bool, bool) {
	b, ok := v.(bool)
	return b, ok
}

func String(v interface{}) (string, bool) {
	s, ok := v.(string)
	return s, ok
}
