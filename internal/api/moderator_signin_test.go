package api

// Quick 261124-m4l: moderatorSignInHome, the check the password sign in asks
// before it answers /moderate. A password sign in cannot succeed for an account
// with no password, so the no password case is driven here on a session row
// bound to such an account (the deploy gap of Phase 7.1 revision W1). Every
// address is a made up example.com one.

import (
	"context"
	"testing"

	"pinalert/internal/service"
	sqlcgen "pinalert/internal/store/sqlc"
	"pinalert/internal/testutil"
)

func TestModeratorSignInHome(t *testing.T) {
	pool := testutil.NewTestDB(t)
	q := sqlcgen.New(pool)
	ctx := context.Background()
	const email = "m4l-home@example.com"
	const sid = "m4l-home-session"
	id := testutil.SeedReporterAccount(t, pool, email, sid)
	testutil.MustExec(t, pool,
		`UPDATE accounts
		 SET terms_version = $2, terms_agreed_at = now(), first_run_done_at = now(),
		     username = 'm4lhome', username_screen = 'clear',
		     display_name = 'M4l Home', home_area_name = 'Benz Circle', home_area_cell = 'tdr1v'
		 WHERE id = $1`, id, service.CurrentTermsVersion)

	listed, err := service.ParseModeratorEmails(email)
	if err != nil {
		t.Fatalf("ParseModeratorEmails: %v", err)
	}
	other, err := service.ParseModeratorEmails("m4l-other@example.com")
	if err != nil {
		t.Fatalf("ParseModeratorEmails: %v", err)
	}

	if !moderatorSignInHome(q, listed)(ctx, sid) {
		t.Fatalf("a listed, onboarded account with a password: want true")
	}
	if moderatorSignInHome(q, other)(ctx, sid) {
		t.Errorf("an account that is not listed: want false")
	}
	if moderatorSignInHome(q, map[string]struct{}{})(ctx, sid) {
		t.Errorf("an empty list: want false")
	}
	if moderatorSignInHome(nil, listed)(ctx, sid) {
		t.Errorf("no store: want false")
	}
	if moderatorSignInHome(q, listed)(ctx, "m4l-no-such-session") {
		t.Errorf("an unknown session: want false")
	}

	// The account loses its password: the same rule the gate uses says no.
	testutil.MustExec(t, pool, `UPDATE accounts SET password_hash = NULL WHERE id = $1`, id)
	if moderatorSignInHome(q, listed)(ctx, sid) {
		t.Errorf("a listed account with no password: want false")
	}
	row, err := q.GetAccountBySessionID(ctx, sid)
	if err != nil {
		t.Fatalf("GetAccountBySessionID: %v", err)
	}
	if service.IsModerator(listed, row.Email, row.HasPassword) {
		t.Errorf("IsModerator of the same row: want false, the gate and the sign in must agree")
	}
}
