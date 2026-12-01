package service

import (
	"context"
	"strings"

	sqlcgen "pinalert/internal/store/sqlc"
)

// loadReporterNames reads the display names of the reporters whose profile the
// viewer may open (quick 261201-juk). It asks only for the accounts that are
// keys of paths, the answer of loadProfilePaths, so the path query stays the
// only gate and a name never travels without its path. Empty paths read
// nothing. An account with no display name is left out of the map.
func loadReporterNames(ctx context.Context, q interface {
	DisplayNamesByAccountIDs(ctx context.Context, ids []int64) ([]sqlcgen.DisplayNamesByAccountIDsRow, error)
}, paths map[int64]string) (map[int64]string, error) {
	if len(paths) == 0 {
		return nil, nil
	}
	ids := make([]int64, 0, len(paths))
	for id, p := range paths {
		if p != "" {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return nil, nil
	}
	rows, err := q.DisplayNamesByAccountIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make(map[int64]string, len(rows))
	for _, r := range rows {
		if r.DisplayName == nil {
			continue
		}
		if n := strings.TrimSpace(*r.DisplayName); n != "" {
			out[r.ID] = n
		}
	}
	return out, nil
}
