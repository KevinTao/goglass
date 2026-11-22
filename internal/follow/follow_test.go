package follow

import "testing"

func TestSoftEasesTowardTheLimit(t *testing.T) {
	for _, limit := range []float32{4, 8.8, 10} {
		if got := soft(0, limit); got != 0 {
			t.Errorf("soft(0, %v) = %v; want 0", limit, got)
		}
		if got := soft(limit, limit); got <= 0 || got >= limit {
			t.Errorf("soft(%v, %v) = %v; want between 0 and the limit", limit, limit, got)
		}
		if got := soft(1000, limit); got <= limit*0.9 || got >= limit {
			t.Errorf("soft(1000, %v) = %v; want it to approach but not reach the limit", limit, got)
		}
		if got := soft(-30, limit); got >= 0 || -got >= limit {
			t.Errorf("soft(-30, %v) = %v; want it negative and short of the limit", limit, got)
		}
	}
}
