package demo

// memcomments.go is the part of the in memory twin that the report page reads
// and writes (quick 261127-03h, owner 2026-11-27: "we should have the comment
// section also"): the vote log behind the history "What happened so far". Each
// method names the query it mirrors in internal/store/queries. The rules stay
// in the real TimelineService; this file only hands it the same rows the SQL
// would.

import (
	"context"
	"sort"

	"pinalert/internal/service"
	sqlcgen "pinalert/internal/store/sqlc"
)

var _ service.TimelineQuerier = (*memQuerier)(nil)

// TimelineVoteLog mirrors votes.sql TimelineVoteLog: every vote of one report,
// oldest first by id, at most RowCap rows. The account and the cell stay inside
// the service, as they do for the SQL.
func (m *memQuerier) TimelineVoteLog(_ context.Context, arg sqlcgen.TimelineVoteLogParams) ([]sqlcgen.TimelineVoteLogRow, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []sqlcgen.TimelineVoteLogRow{}
	for _, v := range m.votes {
		if v.reportID != arg.ReportID {
			continue
		}
		out = append(out, sqlcgen.TimelineVoteLogRow{
			ID:          v.id,
			AccountID:   v.accountID,
			Kind:        v.kind,
			Value:       v.value,
			GeohashCell: v.cell,
			CreatedAt:   v.createdAt,
		})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	if arg.RowCap >= 0 && int(arg.RowCap) < len(out) {
		out = out[:arg.RowCap]
	}
	return out, nil
}
