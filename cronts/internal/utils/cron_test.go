package utils

import (
	"testing"
	"time"
)

func TestNextsBetween(t *testing.T) {
	start := time.Date(2026, 12, 16, 9, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name   string
		cron   string
		window time.Duration
		want   int
	}{
		{"end is excluded", "0 * * * * * *", 2 * time.Minute, 1},
		{"later occurrence is outside window", "0 0 * * * * *", 20 * time.Minute, 0},
		{"one occurrence left", "0 1 9 16 12 * 2026", time.Hour, 1},
		{"no occurrences left", "0 1 9 16 12 * 2025", time.Hour, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			end := start.Add(tc.window)
			got, err := NextsBetween(tc.cron, start, end)
			if err != nil || len(got) != tc.want {
				t.Fatalf("got %v, %v, want %d times", got, err, tc.want)
			}
			for _, when := range got {
				if !when.After(start) || !when.Before(end) {
					t.Errorf("%v outside (%v, %v)", when, start, end)
				}
			}
		})
	}
}
