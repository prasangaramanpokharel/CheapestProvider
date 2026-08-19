package pagination

import "testing"

func TestNew(t *testing.T) {
	tests := []struct {
		limit, offset, def int
		wantLimit          int
	}{
		{500, 0, 50, 500},       // under MaxLimit(1000) → allowed
		{50, 0, 50, 50},         // normal
		{0, 0, 50, 50},          // zero → def
		{-1, 0, 50, 50},         // negative → def
		{200, 0, 50, 200},       // at MaxLimit → allowed
		{1001, 0, 50, MaxLimit}, // over new MaxLimit of 1000 → clamp
	}
	for _, tt := range tests {
		p := New(tt.limit, tt.offset, tt.def)
		if p.Limit() != tt.wantLimit {
			t.Errorf("New(%d, %d, %d).Limit() = %d, want %d",
				tt.limit, tt.offset, tt.def, p.Limit(), tt.wantLimit)
		}
	}
}
