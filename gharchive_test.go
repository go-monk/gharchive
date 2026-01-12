package gharchive

import (
	"testing"
	"time"
)

func TestTimestampsBetween(t *testing.T) {
	tests := []struct {
		name string
		t1   time.Time
		t2   time.Time
		want int
	}{
		{
			name: "empty when t1 equals t2",
			t1:   time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC),
			t2:   time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC),
			want: 0,
		},
		{
			name: "empty when t1 after t2",
			t1:   time.Date(2024, 1, 15, 15, 0, 0, 0, time.UTC),
			t2:   time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC),
			want: 0,
		},
		{
			name: "end time not included",
			t1:   time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC),
			t2:   time.Date(2024, 1, 15, 13, 30, 0, 0, time.UTC),
			want: 3,
		},
		{
			name: "truncates to hour",
			t1:   time.Date(2024, 1, 15, 10, 35, 42, 0, time.UTC),
			t2:   time.Date(2024, 1, 15, 12, 10, 20, 3, time.UTC),
			want: 2,
		},
		{
			name: "one hour",
			t1:   time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC),
			t2:   time.Date(2024, 1, 15, 11, 0, 0, 0, time.UTC),
			want: 1,
		},
		{
			name: "three hours",
			t1:   time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC),
			t2:   time.Date(2024, 1, 15, 13, 0, 0, 0, time.UTC),
			want: 3,
		},
		{
			name: "full day",
			t1:   time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC),
			t2:   time.Date(2024, 1, 16, 0, 0, 0, 0, time.UTC),
			want: 24,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := TimestampsBetween(tt.t1, tt.t2)
			if len(got) != tt.want {
				t.Errorf("TimestampsBetween() returned %d timestamps, want %d", len(got), tt.want)
			}

			// Verify all timestamps are on hour boundaries
			for i, ts := range got {
				if ts.Time.Minute() != 0 || ts.Time.Second() != 0 || ts.Time.Nanosecond() != 0 {
					t.Errorf("timestamp[%d] not on hour boundary: %v", i, ts.Time)
				}
			}

			// Verify timestamps are consecutive
			for i := 1; i < len(got); i++ {
				diff := got[i].Time.Sub(got[i-1].Time)
				if diff != time.Hour {
					t.Errorf("timestamps[%d] and [%d] not consecutive: diff=%v", i-1, i, diff)
				}
			}
		})
	}
}
