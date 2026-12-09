// profile.go holds the account profile rules of Phase 3.4 (D-24b, D-27): the
// consent record, the optional name, the home area and the first-time flow
// flag. Every rule lives here; the handlers only decode and encode.
//
// The home area keeps a place name and a geohash cell of precision 5, computed
// here from the picked point. The point itself is never stored. The cell is
// coarse (about 5 km). The name is the place name the person picked, kept as
// sent after the checks below. The home area helper line asks for a town or an
// area; the place search offers only those (kind=area), and since Phase 7.1
// (SC4, "a town or area, never a street") the server also refuses a name whose
// first part is a numbered street address (HomeAreaStreetMessage), so a caller
// that bypasses the search cannot store a house or street address either.

package service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/mmcloughlin/geohash"
	"golang.org/x/text/unicode/norm"

	"pinalert/internal/geocode"
	sqlcgen "pinalert/internal/store/sqlc"
)

// CurrentTermsVersion names the version of the Disclaimer and Policy text a
// person agrees to in the first-time flow. It must change whenever that text
// changes, so everyone is asked again for the new text (D-27). It is the day
// the Policy was last updated in YYYY-MM-DD form and must equal the "Last
// updated" date the Policy shows (TestTermsVersionFollowsPolicyDate).
//
// Phase 7.1 (plan 17, research Pitfall 11): the Policy now names the password
// hash, the public username, the name, the home area name and the username
// screening, so this version moves together with the Policy date and every
// account passes the terms step once more, in the same fill in visit as step 4.
// Phase 5 plan 20 had already set 2026-10-29; nothing was deployed between,
// so no account agreed to the in between text and the date stays the same.
//
// Moved 2026-11-23 (quick 261123-k2n): the Policy now says which text check
// runs, the built in word check or OpenAI's service, so every account agrees
// once more.
//
// Review fix, 2026-11-23: those two Policy texts share this one version,
// which does not follow OPENAI_API_KEY. Once any account exists, switching
// the key on or off changes the text, so move this version and the Policy
// date together on that day (SETUP.md step 7,
// TestTextCheckSwitchNeedsTheTermsVersionMoved).
//
// Amended 2026-12-09 (owner, quick 261210-009): the setup text moved to SETUP.md, so this points there.
//
// Moved 2026-12-01 (owner, quick 261201-jle): every profile is public, so every
// account agrees once more.
//
// Moved 2026-12-02 (owner, quick 261202-fal): the Policy says anyone signed in
// can follow you, whatever your reporter tag, so every account agrees once more.
const CurrentTermsVersion = "2026-12-02"

// HomeAreaCellPrecision is the geohash precision of the stored home area cell.
// Five characters is a cell of about 5 km, the same grid the project uses for
// its diversity weighting, and Phase 3.3 compares these cells.
const HomeAreaCellPrecision = 5

// DisplayNameMaxRunes and HomeAreaNameMaxRunes match the CHECK constraints of
// migration 00008.
const (
	DisplayNameMaxRunes  = 60
	HomeAreaNameMaxRunes = 120
)

// ErrTermsNotAgreed is returned by MarkFirstRunDone when the account has not
// agreed to CurrentTermsVersion: finishing the flow without consent would let
// the onboarding redirect be skipped.
var ErrTermsNotAgreed = errors.New("service: the current terms are not agreed to")

// TermsNotAgreedMessage is the plain sentence shown for ErrTermsNotAgreed.
const TermsNotAgreedMessage = "Agree to the terms first."

// HomeAreaAction says what an update does to the home area.
type HomeAreaAction int

const (
	// HomeAreaUnchanged leaves the stored home area as it is. It is the zero
	// value, so an update that says nothing about the home area changes nothing.
	HomeAreaUnchanged HomeAreaAction = iota
	// HomeAreaClear removes the name and the cell together. Since Phase 7.1
	// (D-15) ValidateProfileUpdate refuses it; the value stays so the clear
	// code below can serve a data repair.
	HomeAreaClear
	// HomeAreaSet stores the place name and the cell computed from the point.
	HomeAreaSet
)

// HomeAreaInput is the picked place as the caller sent it. The point is used
// once to compute the cell and is then discarded.
type HomeAreaInput struct {
	Name string
	Lat  float64
	Lon  float64
}

// HomeAreaChange is the three state home area part of an update.
type HomeAreaChange struct {
	Action HomeAreaAction
	Input  HomeAreaInput
}

// ProfileUpdate is one edit of the profile rows. A nil DisplayName leaves the
// name alone; an empty one after trimming is refused (NameEmptyMessage).
//
// A name is screened against the reserved words and the abuse screen while
// the account's profile_public is true (Phase 9 plan 09-04, research gap G1).
// Since 2026-12-01 every live account is public (quick 261201-jle), so
// UpdateProfile screens every edit of the name.
//
// Amended 2026-10-29 by Phase 7.1 plan 06 (D-07): Username is the public,
// unique name. A nil Username leaves it alone; there is no way to clear one.
// Name and the home area can be changed but no longer emptied (D-15).
type ProfileUpdate struct {
	DisplayName *string
	HomeArea    HomeAreaChange
	Username    *string
}

// ValidatedProfile is a ProfileUpdate after validation: trimmed text and the
// cell. Name nil with SetName true means clear; HomeName and HomeCell are nil
// together when HomeAction is HomeAreaClear. SetUsername says Username holds
// the normalised name to save.
type ValidatedProfile struct {
	SetName     bool
	Name        *string
	HomeAction  HomeAreaAction
	HomeName    *string
	HomeCell    *string
	SetUsername bool
	Username    string
}

// AccountProfile is what the service reads back about one account. Username,
// UsernameScreen and UsernameChangedAt are nil until a username is set.
// UsernameScreen is UsernameScreenClear or UsernameScreenPending.
type AccountProfile struct {
	DisplayName       *string
	HomeAreaName      *string
	TermsVersion      string
	FirstRunDone      bool
	Username          *string
	UsernameScreen    *string
	UsernameChangedAt *time.Time
}

// Zero width joiner and non joiner, the two format characters that real text
// in Indic and Arabic scripts needs.
const (
	zeroWidthNonJoiner = 0x200C
	zeroWidthJoiner    = 0x200D
	viramaCombiningCls = 9
)

// cleanText trims text and reports whether it is free of hidden characters:
// control characters (category Cc) and format characters (category Cf), which
// cover the zero width space, the bidi embedding, override and isolate
// characters and the byte order mark. None of them has a place in a name that
// other people will read.
//
// The two joiners are the one exception, and only in the places where the
// script needs them (the contextual rule of RFC 5892 appendix A.1 and A.2).
// U+200D is allowed only right after a virama (canonical combining class 9),
// as in Malayalam chillu letters and the Marathi eyelash ra. U+200C is allowed
// after a virama, or between two Arabic script letters with any combining
// marks between (Persian and Urdu). A joiner anywhere else, such as inside a
// Latin word where it would make a look alike of another name, is refused.
func cleanText(s string) (string, bool) {
	s = strings.TrimSpace(s)
	runes := []rune(s)
	for i, r := range runes {
		switch {
		case r == zeroWidthJoiner:
			if i == 0 || !isVirama(runes[i-1]) {
				return s, false
			}
		case r == zeroWidthNonJoiner:
			if i == 0 || !(isVirama(runes[i-1]) || betweenArabicLetters(runes, i)) {
				return s, false
			}
		case unicode.IsControl(r) || unicode.Is(unicode.Cf, r):
			return s, false
		}
	}
	return s, true
}

// isVirama reports whether r is a virama, which Unicode marks with canonical
// combining class 9.
func isVirama(r rune) bool {
	return norm.NFC.PropertiesString(string(r)).CCC() == viramaCombiningCls
}

// betweenArabicLetters reports whether the nearest rune before position i that
// is not a combining mark and the nearest one after it are both letters in the
// Arabic script.
func betweenArabicLetters(runes []rune, i int) bool {
	isArabicLetter := func(r rune) bool {
		return unicode.IsLetter(r) && unicode.Is(unicode.Arabic, r)
	}
	before := -1
	for j := i - 1; j >= 0; j-- {
		if !unicode.IsMark(runes[j]) {
			before = j
			break
		}
	}
	after := -1
	for j := i + 1; j < len(runes); j++ {
		if !unicode.IsMark(runes[j]) {
			after = j
			break
		}
	}
	return before >= 0 && after >= 0 && isArabicLetter(runes[before]) && isArabicLetter(runes[after])
}

// hasLetterOrDigit reports whether s holds at least one letter or digit, so a
// name made only of spaces, dots and symbols is not a name.
func hasLetterOrDigit(s string) bool {
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return true
		}
	}
	return false
}

// DisplayNameRuleMessage is the sentence shown when a name breaks the
// character rule: it names what the check really does.
const DisplayNameRuleMessage = "Use at least one letter or number in your name, and no hidden characters."

// ValidateProfileUpdate checks one update and returns the values to store.
// Nothing is written here; a failure names the field the caller sent.
func ValidateProfileUpdate(u ProfileUpdate) (ValidatedProfile, error) {
	var v ValidatedProfile

	// The Username is judged first by the pure rules of plan 04: shape, then
	// reserved. Neither calls the screening provider or writes anything.
	if u.Username != nil {
		name, class := ClassifyUsername(*u.Username)
		switch class {
		case UsernameInvalid:
			return v, ValidationError{Field: "username", Message: UsernameRuleMessage}
		case UsernameIsReserved:
			return v, ValidationError{Field: "username", Message: UsernameReservedMessage}
		}
		v.SetUsername = true
		v.Username = name
	}

	if u.DisplayName != nil {
		name, ok := cleanText(*u.DisplayName)
		if !ok || (name != "" && !hasLetterOrDigit(name)) {
			return v, ValidationError{Field: "display_name", Message: DisplayNameRuleMessage}
		}
		if utf8.RuneCountInString(name) > DisplayNameMaxRunes {
			return v, ValidationError{Field: "display_name", Message: fmt.Sprintf("Keep your name to %d characters or fewer.", DisplayNameMaxRunes)}
		}
		if name == "" {
			// D-15: once step 4 is required the name can be changed, not
			// emptied.
			return v, ValidationError{Field: "display_name", Message: NameEmptyMessage}
		}
		v.SetName = true
		v.Name = &name
	}

	switch u.HomeArea.Action {
	case HomeAreaUnchanged:
		// Nothing to do.
	case HomeAreaClear:
		// D-15, D-06: the home area can be changed, not cleared. The
		// HomeAreaClear value and the code that handles it in UpdateProfile stay
		// in place, reachable only by a data repair that builds a
		// ValidatedProfile by hand (research section 6).
		return v, ValidationError{Field: "home_area", Message: HomeAreaRequiredMessage}
	case HomeAreaSet:
		in := u.HomeArea.Input
		name, ok := cleanText(in.Name)
		switch {
		case !ok || name == "":
			return v, ValidationError{Field: "home_area", Message: "Pick a place for your home area."}
		case utf8.RuneCountInString(name) > HomeAreaNameMaxRunes:
			return v, ValidationError{Field: "home_area", Message: fmt.Sprintf("Keep the place name to %d characters or fewer.", HomeAreaNameMaxRunes)}
		case !finiteIn(in.Lat, -90, 90) || !finiteIn(in.Lon, -180, 180):
			return v, ValidationError{Field: "home_area", Message: "That place has no usable position. Pick another."}
		case homeAreaIsStreet(name):
			return v, ValidationError{Field: "home_area", Message: HomeAreaStreetMessage}
		}
		cell := geohash.EncodeWithPrecision(in.Lat, in.Lon, HomeAreaCellPrecision)
		v.HomeAction = HomeAreaSet
		v.HomeName = &name
		v.HomeCell = &cell
	default:
		return v, ValidationError{Field: "home_area", Message: "Say whether to keep, remove or save the home area."}
	}
	return v, nil
}

// NameEmptyMessage and HomeAreaRequiredMessage are the refusals of the two
// clears (D-15, D-06). HomeAreaStreetMessage is the refusal of a home area
// name that is a street address; the place search never offers one, so only a
// caller that bypasses the search sees it.
const (
	NameEmptyMessage        = "Your name can't be empty."
	HomeAreaRequiredMessage = "Choose a home area."
	HomeAreaStreetMessage   = "Choose a town or area, not a street."
)

// homeAreaIsStreet reports whether the first part of a home area name (before
// the first comma) is a numbered street address, such as "12th Main Road" or
// "Banjara Hills Road No 12". A street word alone never refuses a name,
// because the kind=area search itself offers localities named after roads
// (MG Road, Station Road, Park Street, Grant Road).
func homeAreaIsStreet(name string) bool {
	first, _, _ := strings.Cut(name, ",")
	return geocode.IsNumberedStreetAddress(first)
}

// finiteIn reports whether x is a real number inside [lo, hi].
func finiteIn(x, lo, hi float64) bool {
	return !math.IsNaN(x) && !math.IsInf(x, 0) && x >= lo && x <= hi
}

// ProfileQuerier is the part of the generated queries AccountService uses.
type ProfileQuerier interface {
	AcceptTerms(ctx context.Context, arg sqlcgen.AcceptTermsParams) error
	MarkFirstRunDone(ctx context.Context, id int64) error
	UpdateAccountProfile(ctx context.Context, arg sqlcgen.UpdateAccountProfileParams) error
	GetAccountProfile(ctx context.Context, id int64) (sqlcgen.GetAccountProfileRow, error)
	// Phase 7.1 plan 06 (D-07): the username save, the live check's uniqueness
	// read and the batched read Phases 8 and 9 use.
	SetAccountUsername(ctx context.Context, arg sqlcgen.SetAccountUsernameParams) (int64, error)
	GetAccountIDByUsername(ctx context.Context, username string) (int64, error)
	UsernamesByAccountIDs(ctx context.Context, ids []int64) ([]sqlcgen.UsernamesByAccountIDsRow, error)
	// The four methods below belong to the Reliable reporter alert settings of
	// plan 03.2-13 (NOTIF-05, D-26). Owner decision 2026-11-03, quick 261103-jal
	// (D8): the columns are kept and no longer decide delivery; these methods
	// remain for the distance and for the start point of the Reliable bell row,
	// and the switch they store no longer decides anything.
	GetAlertSettings(ctx context.Context, accountID int64) (sqlcgen.GetAlertSettingsRow, error)
	UpsertAlertSettings(ctx context.Context, arg sqlcgen.UpsertAlertSettingsParams) (sqlcgen.UpsertAlertSettingsRow, error)
	DisableReliableAlerts(ctx context.Context, arg sqlcgen.DisableReliableAlertsParams) error
	GetAccountHomeCell(ctx context.Context, id int64) (*string, error)
	// The two methods below belong to the Critical and Changes phone switches of
	// plan 03.3-12 (PWA-03, PWA-06). Owner decision 2026-11-03, quick 261103-jal
	// (D8): the columns are kept, the stored switches no longer decide delivery,
	// and these methods remain for test seeding and the SQL defaults.
	GetPushKindSettings(ctx context.Context, accountID int64) (sqlcgen.GetPushKindSettingsRow, error)
	UpsertPushKindSettings(ctx context.Context, arg sqlcgen.UpsertPushKindSettingsParams) (sqlcgen.UpsertPushKindSettingsRow, error)
	// Phase 5 (D-11): the switch "Severe official alerts for my area", on for an
	// account with no stored value. Owner decision 2026-11-03, quick 261103-jal
	// (D8): the column is kept and no longer decides delivery; these methods
	// remain for test seeding and the SQL default.
	GetOfficialPushSetting(ctx context.Context, accountID int64) (bool, error)
	UpsertOfficialPushSetting(ctx context.Context, arg sqlcgen.UpsertOfficialPushSettingParams) (bool, error)
}

// AccountService reads and writes the caller's own profile rows. Every method
// takes the account id the gate resolved, never an id from a request body.
type AccountService struct {
	q        ProfileQuerier
	now      func() time.Time
	screener TextScreener
	public   PublicProfileReader
}

// AccountOption configures an AccountService at construction time.
type AccountOption func(*AccountService)

// PublicProfileReader reads whether an account's public profile is on and the
// stored Name, so UpdateProfile knows when an edited Name becomes public.
// *sqlcgen.Queries satisfies it.
type PublicProfileReader interface {
	GetPersonByID(ctx context.Context, id int64) (sqlcgen.GetPersonByIDRow, error)
}

var _ PublicProfileReader = (*sqlcgen.Queries)(nil)

// WithPublicProfileReader sets the reader UpdateProfile uses to screen a Name
// edit while the profile is on (G1). Without one a Name is never screened here,
// the behaviour before Phase 9.
func WithPublicProfileReader(r PublicProfileReader) AccountOption {
	return func(a *AccountService) {
		a.public = r
	}
}

// WithAccountScreener sets the text screener a username goes through on save.
// It is the same screener the report description and the flag note go through
// (the router passes deps.Reports.Screener(); WithFlagScreener has the same
// shape). Without one a username passes the screen, as a note does.
func WithAccountScreener(s TextScreener) AccountOption {
	return func(a *AccountService) {
		a.screener = s
	}
}

// WithAccountClock overrides the clock. Tests use it to pin the time stamped on
// the alert settings; production code never needs it.
func WithAccountClock(fn func() time.Time) AccountOption {
	return func(s *AccountService) {
		s.now = fn
	}
}

// NewAccountService stores the querier. It never dereferences it, so a router
// built with a nil sessions store still constructs.
func NewAccountService(q ProfileQuerier, opts ...AccountOption) *AccountService {
	s := &AccountService{q: q, now: time.Now}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// Profile reads one account's profile rows and onboarding state.
func (s *AccountService) Profile(ctx context.Context, accountID int64) (AccountProfile, error) {
	row, err := s.q.GetAccountProfile(ctx, accountID)
	if err != nil {
		return AccountProfile{}, fmt.Errorf("service: reading account profile: %w", err)
	}
	p := AccountProfile{
		DisplayName:  row.DisplayName,
		HomeAreaName: row.HomeAreaName,
		FirstRunDone: row.FirstRunDoneAt.Valid,

		Username:       row.Username,
		UsernameScreen: row.UsernameScreen,
	}
	if row.UsernameChangedAt.Valid {
		at := row.UsernameChangedAt.Time
		p.UsernameChangedAt = &at
	}
	if row.TermsVersion != nil {
		p.TermsVersion = *row.TermsVersion
	}
	return p, nil
}

// homeAreaCellShape is the shape the accounts table enforces for a stored home
// area cell: five characters of the geohash alphabet.
var homeAreaCellShape = regexp.MustCompile(`^[0-9b-hjkmnp-z]{5}$`)

// HomeAreaCentre answers the centre of the account's stored home area cell, the
// place a page starts its map when the device location is not available. It
// returns ok false, with no error, when the account has no home area (or the
// stored cell is not a valid cell), and an error only when the row cannot be
// read. The answer is the centre of the precision 5 cell, about 5 km wide, and
// never a finer position: the exact point the person picked is not stored.
func (s *AccountService) HomeAreaCentre(ctx context.Context, accountID int64) (lat, lon float64, ok bool, err error) {
	row, err := s.q.GetAccountProfile(ctx, accountID)
	if err != nil {
		return 0, 0, false, fmt.Errorf("service: reading home area cell: %w", err)
	}
	if row.HomeAreaCell == nil {
		return 0, 0, false, nil
	}
	// HomeAreaAnchor is the one decoder of a stored home area cell
	// (alertsettings.go); the Reliable reporter alert uses it too.
	lat, lon, ok = HomeAreaAnchor(*row.HomeAreaCell)
	return lat, lon, ok, nil
}

// AcceptTerms records agreement to CurrentTermsVersion. A repeat call for the
// same version keeps the first agreed time.
func (s *AccountService) AcceptTerms(ctx context.Context, accountID int64) error {
	err := s.q.AcceptTerms(ctx, sqlcgen.AcceptTermsParams{TermsVersion: CurrentTermsVersion, ID: accountID})
	if err != nil {
		return fmt.Errorf("service: recording terms agreement: %w", err)
	}
	return nil
}

// MarkFirstRunDone records that the first-time flow was finished, for an
// account that is not a moderator. It is MarkFirstRunDoneAs with moderator
// false.
func (s *AccountService) MarkFirstRunDone(ctx context.Context, accountID int64) error {
	return s.MarkFirstRunDoneAs(ctx, accountID, false)
}

// MarkFirstRunDoneAs records that the first-time flow was finished. It refuses
// with ErrTermsNotAgreed unless the account agreed to the current version.
//
// Amended 2026-10-29 by Phase 7.1 plan 10 (D-06): after the terms check it also
// refuses with ErrProfileIncomplete unless the account has a username, a name
// and a home area, because step 4 About you is required. The three facts are
// read from the same row the gate reads (presence of each column), so this
// refusal and the OnboardingDone predicate cannot disagree.
//
// Amended 2026-11-24 (owner, quick 261124-v8n): moderator says whether the
// account is a moderator account, which the handler reads from the gate's own
// account (account.Account.ListedModerator), never from the request. For a
// moderator ProfileComplete asks for the name only.
func (s *AccountService) MarkFirstRunDoneAs(ctx context.Context, accountID int64, moderator bool) error {
	p, err := s.Profile(ctx, accountID)
	if err != nil {
		return err
	}
	if p.TermsVersion != CurrentTermsVersion {
		return ErrTermsNotAgreed
	}
	if !ProfileComplete(OnboardingState{
		HasUsername: p.Username != nil,
		HasName:     p.DisplayName != nil,
		HasHomeArea: p.HomeAreaName != nil,
		Moderator:   moderator,
	}) {
		return ErrProfileIncomplete
	}
	if err := s.q.MarkFirstRunDone(ctx, accountID); err != nil {
		return fmt.Errorf("service: marking first run done: %w", err)
	}
	return nil
}

// UpdateProfile validates the update and then writes the rows it names. The
// whole update is validated before any write, so a refusal by the validation
// changes nothing (a Name that loses the race with a change of profile_public is
// the one exception, see the G1 note below). The name and the home area are written by one statement, so a database
// failure changes neither. The answer is the profile as stored afterwards.
func (s *AccountService) UpdateProfile(ctx context.Context, accountID int64, u ProfileUpdate) (AccountProfile, error) {
	return s.UpdateProfileAs(ctx, accountID, u, false)
}

// UpdateProfileAs is UpdateProfile for an account the caller knows to be a
// listed moderator or not. The handler reads moderator from the gate's own
// account (account.Account.ListedModerator), never from the request, as
// MarkFirstRunDoneAs does.
//
// Review fix 2026-12-01 (quick 261201-jle): a listed moderator has no public
// face, so their Name is not put through the public Name screen (G1). It is
// written as screened, because profile_public is true for every live account
// and an unscreened write would never land.
func (s *AccountService) UpdateProfileAs(ctx context.Context, accountID int64, u ProfileUpdate, moderator bool) (AccountProfile, error) {
	v, err := ValidateProfileUpdate(u)
	if err != nil {
		return AccountProfile{}, err
	}
	// G1: a Name that changes while profile_public is true is checked before
	// anything is written (the username write below included), so a refusal by
	// the screen changes nothing. A Name that loses the race with profile_public is
	// the exception (WR-S04, skeptic SK-I01): it is not saved and the person is
	// told to try again, but the username written first and the home area of the
	// same statement have already landed.
	// nameScreened is false only when profile_public was false at the read, so
	// the write below may land only while it is still false (WR-S04).
	nameScreened := true
	if v.SetName && v.Name != nil && !moderator {
		screened, err := s.screenNameEdit(ctx, accountID, *v.Name)
		if err != nil {
			return AccountProfile{}, err
		}
		nameScreened = screened
	}
	// The username is written first: when it fails, the name and the home area
	// of the same request are left unsaved, so the person sees one clear
	// refusal and nothing half applied.
	if v.SetUsername {
		if err := s.saveUsername(ctx, accountID, v.Username); err != nil {
			return AccountProfile{}, err
		}
	}
	setHome := v.HomeAction != HomeAreaUnchanged
	if v.SetName || setHome {
		// Clear leaves the home name and cell nil, which writes NULL to both
		// columns together.
		err := s.q.UpdateAccountProfile(ctx, sqlcgen.UpdateAccountProfileParams{
			SetName:      v.SetName,
			NameScreened: nameScreened,
			DisplayName:  v.Name,
			SetHomeArea:  setHome,
			HomeAreaName: v.HomeName,
			HomeAreaCell: v.HomeCell,
			ID:           accountID,
		})
		if err != nil {
			return AccountProfile{}, fmt.Errorf("service: saving profile: %w", err)
		}
		if v.SetName && v.Name != nil && !nameScreened {
			if err := s.nameLandedOrRefuse(ctx, accountID, *v.Name); err != nil {
				return AccountProfile{}, err
			}
		}
		if v.HomeAction == HomeAreaClear {
			// Phase 7.1 (D-15): ValidateProfileUpdate no longer produces this
			// action, so this branch is reachable only by data repair.
			//
			// With no home area there is no place to measure the Reliable
			// reporter alert from, so it goes off with it (NOTIF-05, UI-SPEC E1).
			// It stays off until the person turns it on again.
			err := s.q.DisableReliableAlerts(ctx, sqlcgen.DisableReliableAlertsParams{AccountID: accountID, Now: s.now().UTC()})
			if err != nil {
				return AccountProfile{}, fmt.Errorf("service: turning the alert off with the home area: %w", err)
			}
		}
	}
	return s.Profile(ctx, accountID)
}

// screenNameEdit applies G1 to one Name edit: with no reader configured, a
// deleted account, a Name that did not change or profile_public false, nothing is
// screened. While it is true the new Name goes through
// ScreenPublicName and a failure becomes a ValidationError on display_name. A
// read error fails the edit (fail closed), it never skips the screen.
//
// The bool says whether the Name counts as screened for the write: false only
// when profile_public was false at the read, which makes the write itself check
// that it is still false (WR-S04, UpdateAccountProfile name_screened).
func (s *AccountService) screenNameEdit(ctx context.Context, accountID int64, name string) (bool, error) {
	if s.public == nil {
		return true, nil
	}
	row, err := s.public.GetPersonByID(ctx, accountID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return true, nil
		}
		return false, fmt.Errorf("service: reading the profile flag: %w", err)
	}
	if !row.ProfilePublic {
		return false, nil
	}
	if row.DisplayName != nil && *row.DisplayName == name {
		return true, nil
	}
	switch ScreenPublicName(ctx, s.screener, name) {
	case PublicNameRefused:
		return false, ValidationError{Field: "display_name", Message: PublicNameEditRefusedMessage}
	case PublicNameUnfinished:
		return false, ValidationError{Field: "display_name", Message: PublicNameUnfinishedMessage}
	}
	return true, nil
}

// nameLandedOrRefuse runs after a Name write that was not screened because
// profile_public was false at the read. The write itself refuses to land on a
// profile that turned public meanwhile; this reads the profile again and, when
// it is public and does not hold the new Name, tells the person to try again
// (WR-S04). A profile still not public, or holding the Name, is fine.
func (s *AccountService) nameLandedOrRefuse(ctx context.Context, accountID int64, name string) error {
	if s.public == nil {
		return nil
	}
	row, err := s.public.GetPersonByID(ctx, accountID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		return fmt.Errorf("service: reading the profile flag after the save: %w", err)
	}
	if row.ProfilePublic && (row.DisplayName == nil || *row.DisplayName != name) {
		return ValidationError{Field: "display_name", Message: PublicNameUnfinishedMessage}
	}
	return nil
}

// saveUsername stores a username that ValidateProfileUpdate already judged
// usable (shape and reserved words). The order is the specification:
//
//  1. The stored username is read. The same name again writes nothing.
//  2. A change inside UsernameRenameGap of the last change is refused with the
//     wait sentence, before any screening call (the first set is free).
//  3. The name goes through ScreenAbuse, never CheckText, with underscores and
//     full stops turned into spaces (UsernameScreenText), because the gibberish
//     prefilter of CheckText rejects a single token such as a name (research
//     Pitfall 1). ScreenAbuse runs one provider call inside InlineScreenTimeout.
//  4. SetAccountUsername writes with the rename gap in SQL. A taken name that
//     lost the race is SQLSTATE 23505, answered with the taken sentence; no row
//     means the gap closed between the read and the write.
//
// D-16, decided here and followed by Phase 8 and Phase 9: a username the
// provider REJECTS is refused at once (ErrUsernameRefused). A username the
// provider cannot judge (borderline, an outage, a spent quota, a timeout) is
// saved with the screen word pending and no message. Reasons: step 4 is
// required for everybody (D-06), so a refusal on a provider outage would stop
// every new person from finishing sign up during exactly the hours the
// provider is down; nothing displays a username in Phase 7.1, so a pending name
// costs nothing now; and a rejected name is still refused. Phase 8, which first
// shows usernames on comments, must show only names whose screen word is clear
// and must re-check pending ones before showing them; Phase 9 does the same for
// profiles (UsernamesFor is the batched read both use).
func (s *AccountService) saveUsername(ctx context.Context, accountID int64, name string) error {
	row, err := s.q.GetAccountProfile(ctx, accountID)
	if err != nil {
		return fmt.Errorf("service: reading the username: %w", err)
	}
	now := s.now().UTC()
	if row.Username != nil {
		if *row.Username == name {
			return nil
		}
		if days, wait := usernameWaitDays(row.UsernameChangedAt, now); wait {
			return ValidationError{Field: "username", Message: UsernameWaitMessage(days)}
		}
	}

	screen := UsernameScreenClear
	switch ScreenAbuse(ctx, s.screener, UsernameScreenText(name)).Outcome {
	case TextRejected:
		return ErrUsernameRefused
	case TextBorderline, TextUnfinished:
		screen = UsernameScreenPending
	}

	rows, err := s.q.SetAccountUsername(ctx, sqlcgen.SetAccountUsernameParams{
		Username:       name,
		UsernameScreen: screen,
		Now:            now,
		ID:             accountID,
		WaitCutoff:     now.Add(-UsernameRenameGap),
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ValidationError{Field: "username", Message: UsernameTakenMessage(name)}
		}
		return fmt.Errorf("service: saving the username: %w", err)
	}
	if rows == 0 {
		// The gap closed between the read and the write (or the account was
		// deleted). Read the change time again for the days left.
		days := int(UsernameRenameGap / (24 * time.Hour))
		if again, rerr := s.q.GetAccountProfile(ctx, accountID); rerr == nil {
			if d, wait := usernameWaitDays(again.UsernameChangedAt, now); wait {
				days = d
			}
		}
		return ValidationError{Field: "username", Message: UsernameWaitMessage(days)}
	}
	return nil
}

// usernameWaitDays says whether a change is still too soon after the last one
// and, when it is, the days left rounded up (at least 1). No recorded change
// means the first change is free.
func usernameWaitDays(changedAt pgtype.Timestamptz, now time.Time) (int, bool) {
	if !changedAt.Valid {
		return 0, false
	}
	left := changedAt.Time.Add(UsernameRenameGap).Sub(now)
	if left <= 0 {
		return 0, false
	}
	days := int((left + 24*time.Hour - 1) / (24 * time.Hour))
	if days < 1 {
		days = 1
	}
	return days, true
}
