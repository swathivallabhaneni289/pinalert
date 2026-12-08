package service

// reviewask_card_test.go pins the counts of the owner's 2026-12-08 change to
// the review box (the report shown as its map card): the confirmed and
// disputed counts the box carries are Trust's N and M for the same votes,
// counted the same way, with the author's own content votes left out. It needs
// no database.

import (
	"fmt"
	"testing"
	"time"

	sqlcgen "pinalert/internal/store/sqlc"
)

func TestReviewAskCountsAreTrustsNAndM(t *testing.T) {
	const report = int64(7)
	author := int64(1)
	now := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	vote := func(account int64, kind VoteKind, value VoteValue, cell string) sqlcgen.CurrentVotesForReportsRow {
		return sqlcgen.CurrentVotesForReportsRow{ReportID: report, AccountID: account, Kind: string(kind), Value: string(value), GeohashCell: cell, CreatedAt: now}
	}
	many := make([]sqlcgen.CurrentVotesForReportsRow, 0, 120)
	for i := 0; i < 120; i++ {
		many = append(many, vote(int64(100+i), VoteKindContent, VoteConfirm, fmt.Sprintf("cell%03d", i)))
	}
	cases := []struct {
		name               string
		rows               []sqlcgen.CurrentVotesForReportsRow
		confirmed, dispute string
	}{
		{"no votes", nil, "0", "0"},
		{"places, not people, and never the author", []sqlcgen.CurrentVotesForReportsRow{
			vote(author, VoteKindContent, VoteConfirm, "cellA"),
			vote(2, VoteKindContent, VoteConfirm, "cellA"),
			vote(3, VoteKindContent, VoteConfirm, "cellA"),
			vote(4, VoteKindContent, VoteConfirm, "cellB"),
			vote(5, VoteKindContent, VoteDispute, "cellC"),
			vote(6, VoteKindResolution, VoteResolve, "cellD"),
			{ReportID: report + 1, AccountID: 8, Kind: string(VoteKindContent), Value: string(VoteConfirm), GeohashCell: "cellE", CreatedAt: now},
		}, "2", "1"},
		{"the cap of the trust line", many, "99+", "0"},
	}
	for _, c := range cases {
		confirmed, disputed, confirmedText, disputedText := reviewAskCounts(c.rows, report, &author)
		trust := BuildTrust(TrustInput{
			Rows: c.rows, ReportID: report, ReporterAccountID: &author,
			Meta:      ReportMeta{Category: CategoryFlood, Severity: SeverityLow},
			CreatedAt: now.Add(-time.Hour), ExpiresAt: now.Add(time.Hour), Now: now,
		})
		if confirmed != trust.ConfirmedPlaces || disputed != trust.DisputedPlaces {
			t.Errorf("%s: counts %d and %d, Trust has %d and %d", c.name, confirmed, disputed, trust.ConfirmedPlaces, trust.DisputedPlaces)
		}
		if confirmedText != trust.ConfirmedText || disputedText != trust.DisputedText {
			t.Errorf("%s: texts %q and %q, Trust has %q and %q", c.name, confirmedText, disputedText, trust.ConfirmedText, trust.DisputedText)
		}
		if confirmedText != c.confirmed || disputedText != c.dispute {
			t.Errorf("%s: texts %q and %q, want %q and %q", c.name, confirmedText, disputedText, c.confirmed, c.dispute)
		}
	}
}

// TestReviewAskBoxCarriesTheAuthorsOwnName: the facts' display name (trimmed)
// and username go on the report for its author, and nobody else gets a box.
func TestReviewAskBoxCarriesTheAuthorsOwnName(t *testing.T) {
	author := int64(4)
	name, username, blank := "  Asha K  ", "asha_k", "   "
	facts := sqlcgen.ReviewAskFactsRow{
		ModerationState: string(ModerationReview), AuthorAccountID: &author,
		Description: "Cars stuck", Category: string(CategoryTraffic), Severity: string(SeverityLow),
		AuthorDisplayName: &name, AuthorUsername: &username,
	}
	box, err := reviewAskBoxOf(facts, author)
	if err != nil {
		t.Fatalf("the author's box: %v", err)
	}
	if box.Report.AuthorName != "Asha K" || box.Report.AuthorUsername != "asha_k" {
		t.Errorf("author %q @%q, want Asha K @asha_k", box.Report.AuthorName, box.Report.AuthorUsername)
	}
	facts.AuthorDisplayName = &blank
	facts.AuthorUsername = nil
	if box, _ := reviewAskBoxOf(facts, author); box.Report.AuthorName != "" || box.Report.AuthorUsername != "" {
		t.Errorf("no name and no username gave %q @%q", box.Report.AuthorName, box.Report.AuthorUsername)
	}
	if _, err := reviewAskBoxOf(facts, author+1); err != ErrReportNotFound {
		t.Errorf("someone else's box: %v, want ErrReportNotFound", err)
	}
}
