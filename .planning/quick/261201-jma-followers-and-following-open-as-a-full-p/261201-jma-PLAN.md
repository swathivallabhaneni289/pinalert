---
quick_id: 261201-jma
slug: followers-and-following-open-as-a-full-p
date: 2026-12-01
type: quick
must_haves:
  truths:
    - "Tapping Followers or Following on any profile (your own or someone else's) opens a full page at /u/{username}/followers or /u/{username}/following, on the laptop a centred column of about 640px under the app bar, on the phone the whole screen; browser Back returns to the profile"
    - "The page heading reads Followers 12 or Following 100 (the profile's own count); there is a Back control to the profile (laptop: a Back button on the page; phone: the top bar back arrow), and exactly one Back is visible at any width"
    - "A Search this list box filters by name or username as you type through GET /api/people/{username}/followers|following?q=, so it finds people past the loaded rows; it has a clear button and shows No one matches when nothing matches"
    - "Each row shows the letter circle, the name in semibold, @username quieter and the Reliable reporter tag when the person reads Reliable now; the row opens the person's profile; it is 44px or taller; the reader's own row has no button; a person the reader follows has a Following button; a Reliable person the reader does not follow has a Follow button; anyone else has no button"
    - "The list loads 30 at a time with a Show more button; keyboard focus moves to the first new row; the order is today's order (newest follow first, then username)"
    - "The list API takes limit (1 to 50, default 50 when absent so older callers are unchanged) and q (1 to 40 characters after the people search normalising; empty means no filter); a limit outside 1 to 50 or not a whole number is a 400 on field limit; a q over 40 characters is a 400 on field q"
    - "Blocked people never appear (either way), the not found page of a list is byte for byte the profile's not found page for every cause, a person you blocked is also not found here, and both pages pass the per account people read bucket like /u/{username}"
    - "Remove all followers and the and N others line still exist, now on your own Followers page; Settings still opens Muted people and Blocked people in the kept list window"
  artifacts:
    - path: internal/store/queries/people.sql
      provides: "FollowersPage and FollowingPage gain the id, the name, viewer_follows and the optional term filter; the private flag lines stay byte identical"
    - path: internal/store/sqlc/people.sql.go
      provides: "the regenerated rows and params (sqlc generate, never by hand)"
    - path: internal/service/people.go
      provides: "PeopleListQuery, FollowEntry, FollowList, ListFollowers, ListFollowing; Followers and Following kept as thin wrappers"
    - path: internal/api/handlers/people.go
      provides: "limit and q parsing, FollowListEntryResponse, PeopleListResponse.Entries of that type, swag comments"
    - path: internal/api/handlers/people_list_page.go
      provides: "PeopleListPage handler for both page routes"
    - path: internal/api/router.go
      provides: "GET /u/{username}/followers and /following behind PeopleReadPageMiddleware"
    - path: web/templates/people_list_page.html.tmpl
      provides: "the page shell"
    - path: web/static/js/people-list-page.js
      provides: "loading, search, Show more, follow buttons, Remove all followers, Back"
    - path: web/static/css/people-list-page.css
      provides: "the page column, rows, search box, light, dark, forced colours"
    - path: web/templates/person.html.tmpl
      provides: "the two count cells become links to the pages; the list window is no longer included"
    - path: web/static/js/person.js
      provides: "openList removed; a rename rewrites the two count links"
  key_links:
    - from: web/templates/person.html.tmpl
      to: internal/api/router.go
      via: "a#person-followers-button href /u/{username}/followers and a#person-following-button href /u/{username}/following"
    - from: internal/api/router.go
      to: internal/api/handlers/people_list_page.go
      via: "r.With(rateGate.PeopleReadPageMiddleware(page.AssetVersion)).Get(\"/u/{username}/followers\", ...) and /following"
    - from: web/static/js/people-list-page.js
      to: internal/api/handlers/people.go
      via: "GET /api/people/{username}/{kind}?limit=30&after=&q="
    - from: internal/api/handlers/people.go
      to: internal/service/people.go
      via: "PeopleService.ListFollowers and ListFollowing with PeopleListQuery{After, Limit, Q}"
    - from: internal/service/people.go
      to: internal/store/queries/people.sql
      via: "FollowersPage and FollowingPage with Term and the viewer_follows column"
---

# Followers and Following open as a full page

## Why

The owner, 2026-12-01, testing on the laptop as voter.b after following ravi.k: "I just checked
my following list, and that opens like a small pop-up. What if I have like 100 people that I'm
following? ... I think we should make sure it does something which will be easy to see."

A small window does not hold a long list well. Each list gets its own page, with a search box at
the top and room for every row.

## Today (checked 2026-12-01 at 9aa1ceaa)

- The profile header has two count buttons, `#person-followers-button` and
  `#person-following-button` (`web/templates/person.html.tmpl` lines 87 and 88, `aria-haspopup`
  dialog). `person.js` `openList(kind, opener)` opens `window.PinalertPeopleList`
  (`web/static/js/people-list.js`) in `people_list_window.html.tmpl`, which `person.html.tmpl`
  includes (line 212) and loads (line 270).
- Settings no longer has Followers or Following rows (quick 261117-lq0). `settings.html.tmpl`
  still includes the same window, and `settings-people.js` opens it for Muted people and Blocked
  people. So the window and `people-list.js` **stay**.
- Rows in the window today are links: a letter circle, the username and a chevron. The rows have
  no name, no tag and no button. The window also has Show more (cursor `after`, 50 per page),
  the plain "and N others" line (D-03) and, on your own Followers list only, Remove all followers
  with a `.logout-confirm` box.
- The API: `GET /api/people/{username}/followers|following?after=` (`handlers.peopleList` →
  `PeopleService.Followers|Following` → `list` → sqlc `FollowersPage|FollowingPage`, keyset
  `(created_at, username)` both descending, `PeopleListPageSize` 50). Entries are
  `PersonEntryResponse{username}`. `PersonEntry` and `PersonEntryResponse` are shared with the
  Blocked and Muted lists, so they must not grow. `PeopleListResponse` is used only by these two
  routes.
- People search normalising (quick 261130-w8x): `normalisePeopleSearch` in
  `internal/service/people_search.go` drops control characters, trims, drops one leading @,
  collapses spaces and lowercases. The match rule in `SearchPublicPeople` is: the username
  starts with the term, or a word of the name starts with it.
- Follow needs the person to read Reliable reporter (`Follow` returns `ErrCannotFollow`
  otherwise). The profile's rule is `CanFollow = reliable && !following`.
- The "list of 10" in the Phase 9 notes is the bell's list. It is not this list, so 30 rows per
  page does not conflict with it.

## Decisions taken in this plan

1. Pages: `/u/{username}/followers` and `/u/{username}/following`, in the gated group like
   `/u/{username}`. They are registered with `rateGate.PeopleReadPageMiddleware(page.AssetVersion)`
   (router.go WR-E01 explains why an unthrottled page is a bug). The shell is server rendered. The
   rows come from the list API.
2. The page handler reads the head through `people.Profile` (the same not found rules, the
   same evaluate on touch as the profile, and the counts). `ErrPersonNotFound` and
   `BlockedByYou` both render `person.html.tmpl` with exactly the profile's not found view
   model (status 404, `NotFound` true, title "Pinalert: Profile not found", the nav of someone
   else's profile). The body is then byte for byte the body of `/u/{unknown}` for the same
   reader. A person you blocked is not found here because the list API already 404s them, even
   though their profile shows the You blocked box. Any other error renders the profile's
   `LoadFailed` state with `RetryHref` set to the list address. Both pages call
   `personPageHeaders` (no-store, noindex).
3. API `limit`: absent means 50 (today's page, so the 50 then 5 pins stand). A whole number from
   1 to 50 is accepted. Anything else, including 0, 51, -1, `abc` and `3.5`, is a 400 on field
   `limit` with "Limit must be a whole number from 1 to 50." Out of range values are refused,
   never clamped. The page sends 30.
4. API `q`: normalised by `normalisePeopleSearch`. Empty after normalising means no filter. 1 to
   40 characters filters with the same rule as people search (username prefix or name word
   prefix). Over 40 is a 400 on field `q` with "Search text must be 40 characters or fewer."
   While q is set the answer has `others_count` 0 and `others_text` "", because the others
   line belongs to the whole list. The cursor stays bound to the owner and the direction, as
   today. q is not sealed into it, because a cursor only gives a place in the same order.
5. New row types instead of widening the shared ones. Service: `FollowEntry{Username, Name,
   Reliable, Following, CanFollow, IsYou}` and `FollowList{Entries []FollowEntry, OthersCount,
   OthersText, Next}`. Wire: `FollowListEntryResponse` with JSON `username`, `name`,
   `reliable`, `following`, `can_follow` and `is_you`, and `PeopleListResponse.Entries` becomes
   `[]FollowListEntryResponse`. The account id is read in SQL for `LoadReporterSignals` and never
   leaves the server. `CanFollow = Reliable && !Following && !IsYou`. `Reliable` is
   `signals[id].Tag == ReporterReliable` from one batched `LoadReporterSignals` per page.
6. Rows: the profile link and the button are siblings inside the `li`, never a button inside
   the `a`. Name falls back to the username when empty. The tag word is `Reliable reporter`
   (the same as `TAG_RELIABLE` in map-tools.js). The button mirrors the profile's: Follow is
   `btn btn--primary`; Following is `btn` with `aria-pressed="true"`. The same element flips text,
   class and aria-pressed, so focus stays on it. The button also holds a visually hidden
   ` {username}` for screen readers. No confirm on unfollow, as on the profile.
7. Back: on the laptop (900px and wider) a Back button on the page, an `a.btn` with the
   arrow-left icon and the word Back, href `/u/{username}`. Its unmodified click goes
   `history.back()` when the referrer is same origin and its path equals that href. Otherwise
   the link is followed. On the phone the top bar arrow (`navBack("/u/" + PathEscape(username))`)
   is the Back and the page button is hidden. Search never pushes history, so browser Back always
   leaves the page.
8. Nav: your own list is `navFor(NavProfile, navTitle(word), navBack(profile))` and someone
   else's is `navFor(navPerson, navTitle(word), navBack(profile))`. Word is "Followers" or
   "Following". The page title is "Pinalert: {username}, Followers" or
   "Pinalert: {username}, Following".
9. The window and `people-list.js` are kept unchanged byte for byte (Settings uses them for Muted
   people and Blocked people). Their followers and following kinds now have no opener. The
   SUMMARY says so. `people_list_test.mjs` and the round3 pin stay green untouched.
10. Remove all followers and the "and N others" line move onto your own Followers page with
    today's words and the same confirm box pattern. Remove all followers is drawn only on your
    own Followers page.
11. A merge note: quick 261201-jle runs at the same time and edits the private flag lines
    (`a.profile_public`) of these same queries, plus `listOwner` and `publicFace`. Leave those
    lines and functions byte identical, and put every change of this task on separate lines.

## Rules for every task

- Work only in /Users/swathivallabhaneni/code/pinalert/.claude/worktrees/people-pages (`<wt>`
  below; absolute paths, or `(cd <wt> && ...)`). If Write or Edit refuse a path there, edit a
  copy in your own scratch subfolder (for example `<scratch>/jma/`) and `cp` it in. Never touch
  the main checkout or another worktree, never write into a .git folder, never push, merge,
  rebase or stash.
- Do not edit the Policy (`legal_body.html.tmpl`), `settings.html.tmpl`, `settings-people.js`,
  `seedprofiles`, the visibility handler or route, `listOwner`, `publicFace`, or any
  `a.profile_public` line (quick 261201-jle owns them). Add no private profile handling. Do
  not edit `people-list.js` or `people_list_window.html.tmpl`. Touch only the files each task
  lists.
- Databases: only your own fresh local ones named `p9_jma_*`. Before creating one, refuse if it
  exists: `psql -h localhost -d postgres -Atc "SELECT 1 FROM pg_database WHERE datname='p9_jma_t1'"`
  must print nothing; then `createdb -h localhost p9_jma_t1`. Drop it at the end with
  `dropdb -h localhost p9_jma_t1`. Never pinalert_test, pinalert, p9_owner_uat, p9_owner_uat2,
  never a remote database. NewTestDB applies the migrations itself.
- Every `go test` runs under env -i. With a database:
  `env -i PATH="$PATH" HOME="$HOME" TZ=UTC DATABASE_URL='postgres://localhost:5432/p9_jma_t1?sslmode=disable' go test -p 1 -count=1 ...`.
  Without one: `env -i PATH="$PATH" HOME="$HOME" TZ=UTC go test ...`.
- Ports: no port was given, so start no server. The live checks go under open items. Never
  8080, 8090, 8784, 8792, or 8831 to 9059.
- No Python. Go, shell tools and node only. No images in the repo.
- Wording: no long dashes (U+2014, U+2013) anywhere; few plain words on screen; never mention
  job applications, portfolios, recruiters, interviews or hiring.
- House look: real buttons, never underlined text links; 44px targets; visible focus rings;
  light, dark and forced colours; reduced motion (no animation added); the same features on
  phone and laptop, only placement differs; no infinite scroll (Show more).
- Every pinned test you change keeps its meaning and gets a note
  "Amended 2026-12-01 (owner, quick 261201-jma): ..." saying why. New Go and JS comments name
  the quick task and the owner's words.
- Commits are path limited: `git -C <wt> add -- <paths>` then
  `git -C <wt> commit -F <msgfile> -- <paths>` (the message file goes in your scratch folder).
  Subject is `feat(quick-261201-jma): ...` with a short body, and the last line is exactly
  `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`. Never commit STATE.md, ROADMAP.md,
  REQUIREMENTS.md, images or scratchpad files.

## Task 1 (tracer): a profile count opens the list page and its first rows come from the API

The one path end to end: a tap on a profile count goes to `/u/{username}/followers` (rate gated,
server rendered shell), whose script reads `GET /api/people/{username}/followers?limit=30`, the
service runs the extended `FollowersPage` and the first rows are drawn with the name, the
handle, the tag and the right button. Tests first: write them, run them, see them fail (a
compile failure counts as red), then write the code.

Read first: `internal/api/handlers/people.go` (lines 75 to 360), `internal/service/people.go`
(lines 60 to 72, 168 to 190, 640 to 830), `internal/store/queries/people.sql` (lines 217 to 303),
`internal/service/people_search.go`, `internal/api/handlers/person_page.go`,
`internal/api/router.go` (lines 1083 to 1178), `internal/api/handlers/people_e2e_test.go`
(helpers `p907Server`, `p907Person`, `p907Reporter`, `p907Get`, `p907Do`, `p907ErrorOf`, and
`TestPeopleLists`, `TestPeopleJSONOmitsIdentifiers`, `TestPeopleRateLimits`),
`internal/api/handlers/person_page_e2e_test.go` (`TestPersonPageNotFoundIsUniform`),
`web/templates/person.html.tmpl`, `web/static/js/person.js` (lines 945 to 1082),
`web/person_contract_test.go` (lines 238 to 270), `web/person_test.mjs` (the harness).

Files:
- internal/store/queries/people.sql (FollowersPage and FollowingPage only)
- internal/store/sqlc/people.sql.go (generated by `sqlc generate`)
- internal/service/people.go
- internal/api/handlers/people.go
- internal/api/handlers/people_list_page.go (new)
- internal/api/handlers/people_list_page_e2e_test.go (new)
- internal/api/router.go (two route lines and their comment)
- internal/api/handlers/swagger_test.go (pin the two new params)
- docs/docs.go, docs/swagger.json, docs/swagger.yaml (generated by `make swag`)
- web/templates/people_list_page.html.tmpl (new)
- web/static/js/people-list-page.js (new: first page load and row drawing only in this task)
- web/static/css/people-list-page.css (new: the basics only in this task, the 640px column at
  900px and wider, the row flex line and the 44px row link)
- web/people_list_page_test.mjs (new)
- web/templates/person.html.tmpl, web/static/js/person.js, web/static/css/person.css
- web/person_contract_test.go, web/person_test.mjs
- Fallback: if `go test ./web/` fails in this task only because a contract list
  (`layout_rules_contract_test.go`, `noise_words_contract_test.go`) wants the new template,
  script or CSS listed, add that one entry here with its Amended note instead of waiting for
  Task 2.

Tests first (`people_list_page_e2e_test.go`, using the p907 helpers):
- `TestFollowListAPI`:
  - Rich rows: the owner is a Reliable public reporter. Its followers are a Reliable reporter
    the viewer follows (`following` true, `can_follow` false), a Reliable reporter the viewer
    does not follow (`can_follow` true), a plain person (`reliable` false, `can_follow` false),
    and the viewer (`is_you` true, `following` false, `can_follow` false). `name` is the
    display name.
  - No entry holds an id key, and the answer passes the banned list of
    `TestPeopleJSONOmitsIdentifiers`.
  - q: q `ra` and q `@RA` (normalised) find by username prefix. q `kumari` finds by a name word.
    q `zz` gives an empty `entries`, `others_count` 0 and `others_text` "". q of only spaces is
    unfiltered. 41 characters is a 400 on field q.
  - A person the viewer blocked, and a person who blocked the viewer, both following the owner,
    never appear, even with a q that matches them.
  - limit: with 35 followers, `limit=30` gives 30 rows and a `next`; `after=next&limit=30` gives
    5 rows and no `next`, with no overlap and today's order. `limit` of 0, 51, -1, abc and 3.5
    is each a 400 on field limit. No limit still gives 50 (the existing `TestPeopleLists` stays
    green unchanged).
  - q with Show more: `q` plus `after` continues within the filtered set.
- `TestPeopleListPage`:
  - Both kinds on someone else's profile and on your own: 200, text/html, Cache-Control
    no-store, X-Robots-Tag noindex. The main has `data-kind`, `data-username` and `data-self`.
    The heading holds the word and the profile's count (`Followers` then `12` in
    `#people-page-count`). The Back link has href `/u/{username}`. The search input has
    `maxlength="40"` and the label Search this list. The page loads `people-list-page.js`.
  - Your own Followers page has `id="people-page-remove-all"` and `id="people-page-confirm"`.
    Someone else's Followers page and your own Following page have neither.
  - Not found: for the same reader, `/u/nobody/followers`, `/u/nobody/following`, a person who
    blocked the reader, a person the reader blocked, and (seeded by SQL) a deleted account and a
    username still being checked each answer 404 with a body byte equal to `/u/nobody`.
  - Signed out, the page answers the same status and Location as a signed out `/u/{username}`.
  - The rate gate: with a tiny PeopleRead limit (as `TestPeopleRateLimits` or
    `people_page_rate_e2e_test.go` builds it), the page answers the same 429 page as the
    profile.
- `TestPersonPageCountsLinkToListPages`: `/u/{rep}` holds
  `<a id="person-followers-button"` with href `/u/{rep}/followers` and
  `<a id="person-following-button"` with href `/u/{rep}/following`, holds no
  `aria-haspopup` on them, and does not hold `id="people-list-window"`.
- `swagger_test.go`: pin that both list routes document the query params `limit` and `q` (add
  rows next to the existing ones; status lists unchanged).
- `web/person_contract_test.go` around line 246: amend the pin. person.html.tmpl no longer
  includes the window or loads people-list.js, and settings.html.tmpl still includes the window
  and loads the script (keep its meaning: the window is still served where it is used).
- `web/person_test.mjs`: the harness builds the two count cells as links with hrefs. A
  `pinalert:username-changed` event to `asha_new` rewrites both hrefs to
  `/u/asha_new/followers` and `/u/asha_new/following`. The existing count redraw test stays
  green.
- `web/people_list_page_test.mjs` (new, created here, grown in Task 2): the fake DOM harness in
  the style of `web/people_list_test.mjs`. The first load sends exactly
  `GET /api/people/{u}/{kind}?limit=30`. It draws rows as described in decision 6 (link href
  `/u/{name}`, disc letter, name or username fallback, `@name`, tag only when reliable, no
  button for `is_you`, Following with aria-pressed true for `following`, Follow for
  `can_follow`, none otherwise), and no markup sink is used.

Action:
- SQL, per decision 11: in `FollowersPage` and `FollowingPage` the select list gains `a.id`,
  `a.display_name` and
  `EXISTS (SELECT 1 FROM account_follows v WHERE v.follower_id = sqlc.arg(viewer_id)::bigint AND v.followee_id = a.id AND v.ended_at IS NULL) AS viewer_follows`.
  Add one new predicate line, placed after the closing line of the block NOT EXISTS and
  before the `after_at` line:
  `AND (sqlc.narg(term)::text IS NULL OR starts_with(a.username, sqlc.narg(term)::text) OR strpos(' ' || lower(coalesce(a.display_name, '')), ' ' || sqlc.narg(term)::text) > 0)`.
  ORDER BY, LIMIT and every `a.profile_public` line are unchanged. Update the two query comments
  in one added line each. Run `sqlc generate` and commit its output only.
- Service, per decision 5: add `PeopleListMaxLimit = 50` beside `PeopleListPageSize` and keep
  `PeopleListPageSize` at 50. Add `PeopleListQuery{After string; Limit int; Q string}` and the
  types `FollowEntry` and `FollowList`. Add `ListFollowers` and `ListFollowing`, which validate
  first. Limit 0 means `PeopleListPageSize`. Outside 1 to `PeopleListMaxLimit`, return
  `ValidationError{Field: "limit", Message: PeopleListLimitMessage}`. q goes through
  `normalisePeopleSearch`. Over `PeopleSearchMaxRunes`, return `ValidationError{Field: "q",
  Message: PeopleListSearchTextMessage}`. Empty q gives a NULL term. Rework `list` to take the
  query, read `limit+1` rows, batch `LoadReporterSignals` over the page ids with `s.now().UTC()`,
  and fill the new fields. When q is set it skips `CountNamedFollowers|Following` and
  `FollowCounts` and answers others 0. `Followers(ctx, viewer, username, after)` and
  `Following(...)` keep their signatures and map `FollowList` to `PeopleList` (username only), so
  every existing service test compiles and passes unchanged. Do not touch `listOwner`.
- Handler: `peopleList` reads `limit` (empty is 0; an `strconv.Atoi` failure writes the same
  400 field limit sentence) and `q`, and calls the new methods (`peopleFailure` already maps a
  `ValidationError` to a 400). Add `FollowListEntryResponse` and make
  `PeopleListResponse.Entries` that type. Leave `PersonEntryResponse` and
  `BlockedPeopleResponse` unchanged. Swag comments on both routes: add
  `@Param limit query int false "1 to 50, default 50"` and
  `@Param q query string false "Filter by name or username, up to 40 characters"`, and reword the
  description: pages of up to 50, each named person with name, reliable, following, can_follow
  and is_you. Run `make swag` and check the docs diff touches only these two routes and their
  definitions (local swag is 1.16.4; if it rewrites unrelated parts, keep only the hunks for
  these routes).
- Page handler `PeopleListPage(tmpl, people, cfg PageConfig, followers bool)` in
  `people_list_page.go`, per decisions 2 and 8. Its view model holds AssetVersion, Chrome
  (`cfg.Chrome.withDefaults().withMenuFor(acc)`), Nav, PageTitle, Kind, Word, Username, IsSelf
  and Count. Render into a buffer and write once, as `PersonPage` does. No swag annotation (it
  serves text/html). Router: two lines next to `/u/{username}` with
  `rateGate.PeopleReadPageMiddleware(page.AssetVersion)`, and a comment naming the quick task and
  the owner's words.
- Template `people_list_page.html.tmpl`: the head and app shell of `person.html.tmpl` (app_head,
  main, auth, chrome, modal, app-bar, phone CSS, plus `people-list-page.css`, created in this
  task with the basics and finished in Task 2; app_topbar, `#notice-live`, `review_ask_box.html.tmpl`, app_bottombar,
  account-menu.js, app-bar.js and updates.js). Inside `.app-content` is
  `<main id="people-page" class="people-page" data-kind data-username data-self>` with:
  - the Back link `#people-page-back`;
  - `<h1 id="people-page-title" tabindex="-1">` with `<span id="people-page-word">` and
    `<span id="people-page-count">`;
  - on someone else's list only, `<p class="people-page__whose">@{username}</p>`;
  - a `div role="search"` with a visually hidden `<label for="people-page-search">Search this
    list</label>`, `<input type="search" id="people-page-search" maxlength="40"
    autocomplete="off" autocapitalize="off" spellcheck="false" placeholder="Search this
    list">` and `<button type="button" id="people-page-search-clear" aria-label="Clear search"
    hidden>` with the x icon;
  - `<p class="inline-error" id="people-page-error" role="alert" hidden>`;
  - a skeleton `#people-page-loading`;
  - `<ul id="people-page-rows" class="people-page__list" hidden>`;
  - `<p id="people-page-none" hidden>No one matches</p>`;
  - `<p id="people-page-others" hidden>`;
  - `<button class="btn" id="people-page-more" hidden>Show more</button>`;
  - on your own Followers page only, `<button class="btn" id="people-page-remove-all"
    hidden>Remove all followers</button>`, and at body level a
    `<dialog id="people-page-confirm" class="logout-confirm">` with today's words ("Remove all
    followers?", "Everyone who follows you stops following. Your profile stays on.", Cancel,
    Remove all, `#people-page-confirm-error`);
  - the empty state `#people-page-empty` with `#people-page-empty-title` tabindex -1 and
    `#people-page-empty-line`;
  - the load error state `#people-page-load-error` with "Couldn't load this list" and
    `#people-page-retry` Try again.
  Every value goes through html/template escaping.
- `people-list-page.js` (this task): an IIFE `window.PinalertPeopleListPage` that reads the main's
  data attributes. It loads page one with `limit=30` (10s timeout, as people-list.js) and draws
  rows per decision 6 with createElement and textContent only, with an encodeURIComponent
  address. It shows the empty state words of today's window (`emptyWords` in people-list.js:
  copy, do not import) or the load error state. Export `init` for the tests.
- `people-list-page.css` (this task, basics only): the column is `max-width: 640px;
  margin-inline: auto` at 900px and wider and full width below. Rows are a flex line with the
  row link at least 44px (`--touch-target-min`), with no underline and a focus ring. Use the
  app's tokens. Task 2 finishes the rest.
- Entry points: in `person.html.tmpl` the two count cells become
  `<a id="person-followers-button" class="person-count" href="/u/{{.Profile.Username}}/followers" aria-label="...">`
  (and following). Same ids, same inner spans and same aria-label, with no `aria-haspopup`.
  Remove `{{template "people_list_window" .}}` and its comment, and the `people-list.js` script
  tag. In `person.js` remove `openList`, its two click wirings and its export. In the existing
  `pinalert:username-changed` listener, set both hrefs to `/u/` + encodeURIComponent(next) +
  `/followers|/following`. In `person.css`, `.person-count` gets `text-decoration: none` and
  `color: inherit` so the link looks exactly like the cell did. Its focus ring and 44px rule are
  unchanged and also apply to the link.

Verify:
- `psql -h localhost -d postgres -Atc "SELECT 1 FROM pg_database WHERE datname='p9_jma_t1'"`
  prints nothing, then `createdb -h localhost p9_jma_t1`.
- `(cd <wt> && sqlc generate && git diff --stat -- internal/store/sqlc)` shows only people.sql.go.
- `(cd <wt> && env -i PATH="$PATH" HOME="$HOME" TZ=UTC DATABASE_URL='postgres://localhost:5432/p9_jma_t1?sslmode=disable' go test -p 1 -count=1 ./internal/api/handlers/ -run 'TestFollowListAPI|TestPeopleListPage|TestPersonPageCountsLinkToListPages|TestPeopleLists|TestPeopleJSONOmitsIdentifiers|TestPeopleRateLimits|TestPersonPage|TestSwagger')`
- `(cd <wt> && env -i PATH="$PATH" HOME="$HOME" TZ=UTC DATABASE_URL='postgres://localhost:5432/p9_jma_t1?sslmode=disable' go test -p 1 -count=1 ./internal/service/ -run 'People')`
- `(cd <wt> && env -i PATH="$PATH" HOME="$HOME" TZ=UTC go test -count=1 ./web/ ./internal/api/ && env -i PATH="$PATH" HOME="$HOME" TZ=UTC go vet ./...)`
- `(cd <wt> && node --test web/person_test.mjs web/people_list_page_test.mjs web/people_list_test.mjs web/settings_people_test.mjs)`

Done: a tap on either count of any profile opens its list page; the first 30 rows show with
name, handle, tag and the right button; the API takes limit and q with the caps above; every
not found cause is the profile's 404 bytes; the pages are rate gated; all listed tests pass.
Commit: `feat(quick-261201-jma): followers and following open as their own page`.

## Task 2: search, Show more, follow buttons, Remove all followers, Back and the look

Builds out from the proven page. Node tests first (red), then the script, then CSS and pins.

Read first: `web/static/js/people-list.js` (load, startAgain, Show more focus, Remove all
followers, refusalLine, rejectionLine, request), `web/static/js/person.js` (`toggle` lines 476
to 547), `web/static/css/person.css` (lines 185 to 215 and 850 to 960, the people-row rules and
the 900px queries), `web/static/css/auth.css` (`.logout-confirm`), `web/static/css/phone.css`
(`.app-topbar__back`), `web/layout_rules_contract_test.go` (`TestNewControlsMeetTouchTarget`,
`TestNewScriptsUsePlainPunctuation`), `web/noise_words_contract_test.go`, and the Task 1 files.

Files:
- web/static/js/people-list-page.js
- web/static/css/people-list-page.css (created in Task 1; finished here: search box, clear
  button, forced colours, Back visibility)
- web/templates/people_list_page.html.tmpl (only if the CSS needs a class hook)
- web/people_list_page_test.mjs
- web/people_list_page_contract_test.go (new)
- web/layout_rules_contract_test.go, web/noise_words_contract_test.go (list entries only)

Tests first (`web/people_list_page_test.mjs`, with a fake `setTimeout` the test flushes):
- Search: typing `ra` sends nothing at once. After the 300ms pause it sends one
  `GET ...?limit=30&q=ra` (encodeURIComponent). Typing again before an answer drops the older
  answer (a sequence number). An empty answer with q shows `#people-page-none` "No one matches",
  says it on `#notice-live`, and hides the others line and Show more. An empty answer without q
  shows the empty state words instead. The clear button is hidden while the box is empty and
  shown once it holds text. Clear empties the box, hides itself, puts focus in the box and
  reloads unfiltered. Enter runs the search at once. Nothing touches `history`.
- A 429 or 409 answer shows the server's sentence in `#people-page-error` (refusalLine).
  Offline shows the offline line.
- Show more: shown only when `next` is non empty. It sends `after=<next>&limit=30` and the
  current q. It is disabled and aria-busy while loading. It appends, and focus goes to the
  first new row's link (or back to Show more when none). A 400 refused cursor starts again from
  the top and shows the server's sentence once (as people-list.js startAgain).
- Follow: a click posts `POST /api/people/{name}/follow` once. On 2xx the same button becomes
  Following (class `btn`, aria-pressed true) with focus still on it, and `#notice-live` says
  "You followed {name}." Unfollow mirrors it ("You unfollowed {name}."). After unfollowing a
  person who is not Reliable, the button is removed and focus goes to that row's link. On your
  own page, a follow or unfollow then reads `GET /api/people/{you}` and redraws
  `#people-page-count` from `followers_count` or `following_count` for the page's kind. A 409
  shows the server's sentence and leaves the button.
- Remove all followers (own Followers page only): the click opens the box with focus on its
  title. Nothing is sent until Remove all is pressed. Then one POST to
  `/api/me/followers/remove-all`; on success the box closes, rows clear, the empty state shows
  with focus on its title, the count reads 0 and "No one follows you now." is said. A failure
  shows the sentence inside the box. Escape while sending does nothing.
- The others line: plain text, never focusable, shown only without q.
- Back: an unmodified click with a same origin referrer whose path is `/u/{name}` calls
  `history.back()` and prevents the default. Otherwise, or with a modifier key, the link is
  followed.
- No `innerHTML`, `outerHTML`, `insertAdjacentHTML` or `document.write` in the source.

Contract pins (`web/people_list_page_contract_test.go`, new; each with the quick task note):
- The template holds the label "Search this list", `maxlength="40"`, the clear button's
  `aria-label="Clear search"`, "No one matches", `Show more`, the Back link, and the
  `.logout-confirm` dialog guarded by the own Followers condition.
- `people-list-page.css`:
  - at 900px and wider the column is centred with a max width of 640px, and the Back button is
    shown;
  - below 900px the column is full width and the page Back is hidden;
  - row links, the clear button and the search input reach `--touch-target-min` (44px);
  - `:focus-visible` rings on the row link, the clear button and the input;
  - a `prefers-color-scheme: dark` block and a `forced-colors: active` block;
  - no `animation` or `transition` without a `prefers-reduced-motion` guard;
  - no `text-decoration: underline`.
- Amend `layout_rules_contract_test.go`: add `people-list-page.js` to the plain punctuation list
  and `.people-page__link` and `.people-page__clear` to the touch target list. Amend
  `noise_words_contract_test.go`: add the new template and script. Each gets a note
  "Amended 2026-12-01 (owner, quick 261201-jma): ...". No other entry changes.

Action:
- Grow `people-list-page.js` to pass the tests above. Port `request`, `refusalLine`,
  `rejectionLine`, `startAgain` and the Remove all followers flow from people-list.js by copying
  them (people-list.js stays byte identical). Keep one `loadSeq`, and reset `next` whenever q
  changes. The search pause is 300ms. The maxlength 40 in the template keeps q within the API
  cap. The button flip follows decision 6 and the count redraw follows the follow test above.
- `people-list-page.css`:
  - Use the app's existing tokens (the colour and spacing variables person.css uses) so light,
    dark and forced colours follow the app.
  - The column is `max-width: 640px; margin-inline: auto` at 900px and wider. Below 900px it is
    full width with the page padding phone.css gives other pages.
  - Rows are a flex line of at least 56px. The link takes the remaining width and holds the 40px
    disc, then the text block (the name at font-weight 600, `@username` in the quieter text
    colour on its own line, both ellipsised), then the tag chip. The button sits at the end, at
    least 44px tall. Rows are separated by a hairline.
  - The search box is full width, at least 44px, with the clear button inside its end, 44 by 44.
  - The Back button shows at 900px and wider and is hidden below.
  - Nothing is underlined. Every interactive part has a visible focus ring. In forced colours,
    use system colours for borders and the focus ring.

Verify:
- `(cd <wt> && node --test web/people_list_page_test.mjs web/person_test.mjs web/people_list_test.mjs web/settings_people_test.mjs)`
- `(cd <wt> && env -i PATH="$PATH" HOME="$HOME" TZ=UTC go test -count=1 ./web/)`
- Final gate on the same database:
  `(cd <wt> && env -i PATH="$PATH" HOME="$HOME" TZ=UTC DATABASE_URL='postgres://localhost:5432/p9_jma_t1?sslmode=disable' go test -p 1 -count=1 ./... && for f in web/*_test.mjs; do node --test "$f" || echo "FAIL $f"; done)`.
  It must print no FAIL. Then `dropdb -h localhost p9_jma_t1`.
- `grep -rn $'—\|–' <the new and changed files>` prints nothing.

Done: on the laptop and the phone, the list page searches as you type with a clear button and No
one matches, loads 30 more per Show more with focus on the first new row, follows and unfollows
from the rows, keeps Remove all followers and the others line on your own Followers page, and
has one Back at each width; every test and pin passes. Commit:
`feat(quick-261201-jma): search, show more and follow on the people list page`.

## Threats

| ID | Category | Component | Severity | Disposition | Mitigation |
|----|----------|-----------|----------|-------------|------------|
| T-jma-01 | Information disclosure | list page and API | high | mitigate | Head through `people.Profile`; every not found cause, and a person you blocked, renders the profile's 404 bytes; SQL keeps the block either way predicate; entries carry no account id (`TestPeopleJSONOmitsIdentifiers` list) |
| T-jma-02 | Denial of service / scraping | the page routes and q typing | medium | mitigate | `PeopleReadPageMiddleware` on both pages, `PeopleReadMiddleware` on the API as today; limit capped at 50; q capped at 40; a 300ms search pause |
| T-jma-03 | Tampering | q and limit | medium | mitigate | q normalised and passed as a bound parameter (starts_with and strpos treat _ and % as plain); limit parsed as a whole number in range or refused with a 400 |
| T-jma-04 | Tampering (XSS) | rows drawn by the script | high | mitigate | createElement and textContent only, addresses through encodeURIComponent, a node test that bans markup sinks; the shell is html/template escaped |
| T-jma-05 | Tampering | the cursor | low | accept | The sealed cursor stays bound to owner and direction; q is not sealed in, because a cursor only gives a place in the same order |

## Open items to report in the SUMMARY (do not build here)

- Stale wording after the merge: the Remove all followers confirm copied here says "Your
  profile stays on.", which describes the public switch that quick 261201-jle removes. jle does
  not know about the new template. At the merge, give `people_list_page.html.tmpl` whatever
  wording jle gives the window's confirm box. Do not change it in this task.
- Which files were kept: `people_list_window.html.tmpl` and `people-list.js` stay because
  Settings opens Muted people and Blocked people with them. Their followers and following kinds
  now have no opener. Trimming them is not part of this task.
- The merge with quick 261201-jle: if `internal/store/queries/people.sql` conflicts, merge the
  .sql by hand, keeping jle's private flag lines and this task's added lines. Then rerun
  `sqlc generate`. Never hand resolve `internal/store/sqlc/people.sql.go`.
- Live checks for the owner (no port was given, so no server was started): on the laptop in
  Safari and in the iPhone simulator, as voter.b: open Following from the profile; search
  ravi; Show more on a long list; follow and unfollow from a row; on your own Followers page,
  Remove all followers; check Back on both sizes and the browser Back.
