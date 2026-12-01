package demo

import (
	"context"
	"testing"
	"time"
)

// TestDemoHasNoReporterNames (quick 261201-juk): the Demo has no people
// profiles, so no Demo report carries a reporter name.
func TestDemoHasNoReporterNames(t *testing.T) {
	m := newMemQuerier(func() time.Time { return time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC) })
	rows, err := m.DisplayNamesByAccountIDs(context.Background(), []int64{1, 2, 3})
	if err != nil || len(rows) != 0 {
		t.Fatalf("DisplayNamesByAccountIDs = %v, %v; want no rows", rows, err)
	}
}
