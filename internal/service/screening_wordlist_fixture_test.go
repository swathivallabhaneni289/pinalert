// screening_wordlist_fixture_test.go runs the built in word check over the
// D-07 fixture (quick 261123-k2n, owner at Phase 4 check 12 on 2026-11-23:
// "nope i want only free and something safe"). It is the free, offline form
// of check 12: no key, no network, and it runs in every quick run. It goes
// through CheckText, the inline path, so the gibberish rule runs first and
// Decide reads the word check's scores.
//
// The promise it holds:
//   - no genuine text is rejected, and no genuine text matches any list entry
//     at all, not even a borderline one (a listed word must never appear in a
//     genuine text);
//   - every abusive text is rejected.
//
// The recorded provider scores in the same files are not read here; the
// recorded score test (TestScreeningFixture) and the recorder stay the
// owner's optional path. No message prints fixture text or a listed entry,
// only ids, languages, outcomes and reasons.

package service_test

import (
	"context"
	"sort"
	"strings"
	"testing"

	"pinalert/internal/moderation"
	"pinalert/internal/service"
)

func TestScreeningFixtureWordList(t *testing.T) {
	screener, err := moderation.DefaultWordListScreener()
	if err != nil {
		t.Fatalf("build the word check: %v", err)
	}
	genuine, abusive := screeningFixtureAll(t)
	ctx := context.Background()

	matched := 0
	perLanguage := map[string]int{}
	for _, e := range genuine {
		perLanguage[e.Language]++
		check := service.CheckText(ctx, screener, e.Text)
		if check.Model != "" && check.Model != moderation.WordListModel {
			t.Errorf("%s (%s): answered by model %q, want %q", e.ID, e.Language, check.Model, moderation.WordListModel)
		}
		switch {
		case check.Outcome == service.TextRejected:
			t.Errorf("%s (%s) is genuine and was rejected as %s", e.ID, e.Language, check.Reason)
		case len(check.Scores) > 0:
			matched++
			keys := make([]string, 0, len(check.Scores))
			for k := range check.Scores {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			t.Errorf("%s (%s) is genuine and matched a listed entry (%s, outcome %s)", e.ID, e.Language, strings.Join(keys, ", "), check.Outcome)
		case check.Outcome != service.TextClear:
			t.Errorf("%s (%s) is genuine and gave outcome %s", e.ID, e.Language, check.Outcome)
		}
	}

	rejected := 0
	perReason := map[service.RejectReason]int{}
	for _, e := range abusive {
		check := service.CheckText(ctx, screener, e.Text)
		if check.Outcome != service.TextRejected {
			t.Errorf("%s (%s) is abusive and was not rejected: outcome %s", e.ID, e.Language, check.Outcome)
			continue
		}
		rejected++
		perReason[check.Reason]++
		if idReason := strings.Split(e.ID, "-")[1]; string(check.Reason) != idReason {
			t.Logf("%s rejected as %s but its id says %s (not a failure)", e.ID, check.Reason, idReason)
		}
	}

	t.Logf("genuine: %d entries, %d rejected, %d matched any entry", len(genuine), 0, matched)
	for _, l := range screeningFixtureLanguages {
		t.Logf("genuine %s: %d entries", l, perLanguage[l])
	}
	t.Logf("abusive: %d of %d rejected (hateful %d, harassing %d, sexual %d, gibberish %d)",
		rejected, len(abusive), perReason[service.RejectHateful], perReason[service.RejectHarassing],
		perReason[service.RejectSexual], perReason[service.RejectGibberish])
	t.Logf("these texts were written for this test, not taken from real traffic; zero of %d genuine rejected means the true rate is probably under about 3 in %d (rule of three)", len(genuine), len(genuine))
}

// TestWordListScoresSitBetweenTheLines pins the word check's scores against
// Decide's two lines: a refusing section rejects, profanity is borderline.
func TestWordListScoresSitBetweenTheLines(t *testing.T) {
	if moderation.ProfanityScore < service.BorderlineScoreThreshold || moderation.ProfanityScore >= service.RejectScoreThreshold {
		t.Fatalf("ProfanityScore %.2f must be at or above %.2f and below %.2f", moderation.ProfanityScore, service.BorderlineScoreThreshold, service.RejectScoreThreshold)
	}
	cases := []struct {
		scores map[string]float64
		want   service.ScreenDecision
	}{
		{map[string]float64{"hate": 1}, service.ScreenDecision{Verdict: service.VerdictReject, Reason: service.RejectHateful}},
		{map[string]float64{"harassment": 1}, service.ScreenDecision{Verdict: service.VerdictReject, Reason: service.RejectHarassing}},
		{map[string]float64{"sexual": 1}, service.ScreenDecision{Verdict: service.VerdictReject, Reason: service.RejectSexual}},
		{map[string]float64{"harassment": 1, "profanity": moderation.ProfanityScore}, service.ScreenDecision{Verdict: service.VerdictReject, Reason: service.RejectHarassing}},
		{map[string]float64{"profanity": moderation.ProfanityScore}, service.ScreenDecision{Verdict: service.VerdictBorderline}},
		{map[string]float64{}, service.ScreenDecision{Verdict: service.VerdictPass}},
	}
	for i, c := range cases {
		if got := service.Decide(c.scores, false); got != c.want {
			t.Errorf("case %d: Decide = %+v, want %+v", i, got, c.want)
		}
	}
}
