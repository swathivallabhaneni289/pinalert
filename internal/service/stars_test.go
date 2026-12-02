package service

import "testing"

func TestStarsText(t *testing.T) {
	cases := []struct {
		points int
		want   string
	}{
		{-5, "0.0"},
		{0, "0.0"},
		{1, "0.0"},
		{34, "1.7"},
		{35, "1.7"},
		{36, "1.8"},
		{69, "3.4"},
		{70, "3.5"},
		{71, "3.5"},
		{99, "4.9"},
		{100, "5.0"},
		{101, "5.0"},
		{400, "5.0"},
	}
	for _, c := range cases {
		if got := StarsText(c.points); got != c.want {
			t.Errorf("StarsText(%d) = %q, want %q", c.points, got, c.want)
		}
	}
}

// TestStarsTextWalkMatchesTag walks every score and proves the shown stars
// and the tag agree: 3.5 stars or more exactly when the tag is Reliable
// reporter (research Pitfall 1, T-09-03).
func TestStarsTextWalkMatchesTag(t *testing.T) {
	for p := 0; p <= 100; p++ {
		reliableStars := StarsTenths(p) >= 35
		reliableTag := reporterTagForScore(p) == ReporterReliable
		if reliableStars != reliableTag {
			t.Errorf("score %d: stars %s (at least 3.5 is %v) but tag %s", p, StarsText(p), reliableStars, reporterTagForScore(p))
		}
	}
}

// TestCombinePoints pins the integer arithmetic of the combined points (D-02,
// research 1.4, review C1): below five raters the outcome is returned as it is,
// from five on the points are half the outcome and half the tapped average,
// rounded half up.
func TestCombinePoints(t *testing.T) {
	cases := []struct {
		name                  string
		outcome, raters, taps int
		want                  int
	}{
		{"four raters keep the outcome", 86, 4, 4, 86},
		{"no raters keep the outcome", 10, 0, 0, 10},
		{"exactly 40 with five fives is 70", 40, 5, 25, 70},
		{"39 with five fives rounds 69.5 up to 70", 39, 5, 25, 70},
		{"38 with five fives stays below the line", 38, 5, 25, 69},
		{"86 with five ones is 53", 86, 5, 5, 53},
		{"100 with five ones is 60", 100, 5, 5, 60},
		{"70 with six two star ratings is 55", 70, 6, 12, 55},
		{"100 with five fives is 100", 100, 5, 25, 100},
		{"0 with five ones is 10", 0, 5, 5, 10},
		{"a score of 0 with five fives is 50", 0, 5, 25, 50},
	}
	for _, c := range cases {
		if got := CombinePoints(c.outcome, c.raters, c.taps); got != c.want {
			t.Errorf("%s: CombinePoints(%d, %d, %d) = %d, want %d", c.name, c.outcome, c.raters, c.taps, got, c.want)
		}
	}

	// The result stays on the 0 to 100 scale for every outcome, every rater count
	// from the minimum to 40 and every possible tap sum.
	for outcome := 0; outcome <= 100; outcome += 7 {
		for raters := MinRatersForStars; raters <= 40; raters++ {
			for taps := raters; taps <= 5*raters; taps += 3 {
				if got := CombinePoints(outcome, raters, taps); got < 0 || got > 100 {
					t.Fatalf("CombinePoints(%d, %d, %d) = %d, outside 0 to 100", outcome, raters, taps, got)
				}
			}
		}
	}
}

// TestTappedHalfStars pins the half star rounding of the tapped part (review W5)
// and its text.
func TestTappedHalfStars(t *testing.T) {
	cases := []struct {
		raters, taps int
		halves       int
		text         string
	}{
		{12, 48, 8, "4.0"},
		{5, 22, 9, "4.5"},
		{5, 21, 8, "4.0"},
		{5, 5, 2, "1.0"},
		{5, 25, 10, "5.0"},
		{0, 0, 0, "0.0"},
	}
	for _, c := range cases {
		got := TappedHalfStars(c.raters, c.taps)
		if got != c.halves {
			t.Errorf("TappedHalfStars(%d, %d) = %d, want %d", c.raters, c.taps, got, c.halves)
		}
		if text := HalfStarsText(got); text != c.text {
			t.Errorf("HalfStarsText(%d) = %q, want %q", got, text, c.text)
		}
	}
	if got := HalfStarsText(-3); got != "0.0" {
		t.Errorf("HalfStarsText(-3) = %q, want 0.0", got)
	}
}

// TestDisplayPoints pins the shown stars of quick 261202-pst (owner 2026-12-02):
// from the first rating, never touching CombinePoints, which the tag reads.
func TestDisplayPoints(t *testing.T) {
	seventyEight := 78
	cases := []struct {
		name    string
		outcome *int
		tally   RatingTally
		ok      bool
		want    *int
	}{
		{"nothing", nil, RatingTally{}, false, nil},
		{"outcome only", &seventyEight, RatingTally{}, false, &seventyEight},
		{"no outcome, one 4", nil, RatingTally{Raters: 1, TapSum: 4, ProfilePublic: true}, true, pointsPtr(80)},
		{"no outcome, 4 and 5 rounds to half stars", nil, RatingTally{Raters: 2, TapSum: 9, ProfilePublic: true}, true, pointsPtr(90)},
		{"no outcome, 22 over 5 is 4.5", nil, RatingTally{Raters: 5, TapSum: 22, ProfilePublic: true}, true, pointsPtr(90)},
		{"outcome and one 5", &seventyEight, RatingTally{Raters: 1, TapSum: 5, ProfilePublic: true}, true, pointsPtr(89)},
		{"outcome and twelve 4s equals CombinePoints", &seventyEight, RatingTally{Raters: 12, TapSum: 48, ProfilePublic: true}, true, pointsPtr(CombinePoints(78, 12, 48))},
		{"a closed profile only lowers", &seventyEight, RatingTally{Raters: 1, TapSum: 5}, true, &seventyEight},
		{"a closed profile with no outcome shows none", nil, RatingTally{Raters: 1, TapSum: 5}, true, nil},
	}
	for _, c := range cases {
		got := DisplayPoints(c.outcome, c.tally, c.ok)
		if (got == nil) != (c.want == nil) || (got != nil && *got != *c.want) {
			t.Errorf("%s: DisplayPoints = %v, want %v", c.name, derefPoints(got), derefPoints(c.want))
		}
	}
}

func derefPoints(p *int) any {
	if p == nil {
		return nil
	}
	return *p
}
func pointsPtr(n int) *int { return &n }
