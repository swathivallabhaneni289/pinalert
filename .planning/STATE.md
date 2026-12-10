---
gsd_state_version: 1.0
milestone: v1.0
milestone_name: milestone
current_phase: 07.1
current_phase_name: password-sign-in-and-usernames
status: completed
stopped_at: "2026-12-09: all 14 phases closed, 7.1 last on the owner's word ('Yeah'), its real code email after launch; the plan wording made neutral again before the push; Supabase migrated to version 35 by the owner (Terminal app, hidden prompt, 2026-12-09 22:26 IST), then main pushed to GitHub with this commit for Render to deploy; launch day: the Resend domain and RESEND_FROM, CONTACT_EMAIL, the moderator account (needs the domain), OFFICIAL_REFRESH_TOKEN, the Policy date with the old list line"
last_updated: "2026-12-09T16:56:51.000Z"
progress:
  total_phases: 14
  completed_phases: 14
  total_plans: 300
  completed_plans: 299
  percent: 100
---

# Project State

## Project Reference

See: .planning/PROJECT.md (updated 2026-10-03)

**Core value:** A report showing "confirmed by N nearby" must be verifiably backed by N
independent nearby confirmations, resistant to trivial gaming.
**Current focus (2026-12-09):** every phase is built and closed (14 of 14). The site is live at
https://pinalert.onrender.com on Supabase, at schema version 35 since the owner ran migrations 32 to 35 on
2026-12-09; main goes to GitHub with the 2026-12-09 push for Render to deploy. What is left is launch day
work: the Resend domain and RESEND_FROM, the moderator account (it needs the domain), CONTACT_EMAIL,
OFFICIAL_REFRESH_TOKEN, the Policy date with the old list line, then the live checks. A phase counts finished only when its VERIFICATION.md says `status: passed`.

## Current Position

Phase: all 14 phases closed (COMPLETE)
Status: 14 of 14 phases closed (1, 1.1, 2, 3, 3.1, 3.2, 3.3, 3.4, 4, 5, 7, 7.1, 8, 9). 7.1 closed 2026-12-09 on the owner's
word ("Yeah"); its real code email waits for the Resend domain. 4 closed 2026-12-09 on the owner's
word ("yes close it"): the contact email goes on Render on launch day, the legal read comes before wide
promotion. 5 closed 2026-12-09 on the owner's
word ("yes close it"); its alerts on the live site and one silent phone alert are checked after launch.
8 and 9 closed 2026-12-09 on the owner's word ("yes close them"); their real phone notes are checked after launch. 3.1 and 3.2 closed 2026-12-07 on the
owner's word (VoiceOver and High Contrast waived everywhere). 3.3 closed 2026-12-08 on the owner's word
("i think notifications will come cause we are getting them on the mac"); its three real phone checks
are done after launch. Still open, check by check:
- 4: CLOSED 2026-12-09. Every owner check passed (the last: the three short looks and the Low data view
  and offline queue, 2026-12-08); the weak network phone check dropped (owner 2026-11-26); the moderation
  score recording no longer applies (built-in word check). The owner chose the contact email (their own
  address, set as CONTACT_EMAIL on Render on launch day, never written in the repository). Before wide
  promotion: a lawyer or mentor reads the Disclaimer and Policy. See owner_closure in 04-VERIFICATION.md.
- 5: CLOSED 2026-12-09. Every check on the test copy passed (the last: the Demo from the sign in page and
  Welcome after the Demo gained Profile, Settings and the tour, owner; the feed unavailable notice, Claude).
  After launch: official alerts arriving on the live site (OFFICIAL_REFRESH_TOKEN on Render and GitHub) and
  one silent alert on a real phone; the NDMA email before wide promotion. See owner_closure in
  05-VERIFICATION.md.
- 7.1: CLOSED 2026-12-09. The sign in pages passed 2026-12-09 in dark mode (owner, on the Mac) and at phone
  size (Claude, WebKit and the iPhone simulator). After launch: a real code email (needs the Resend domain),
  the installed app sign in on a real iPhone, the sign in speed on the live host. Before wide promotion: a
  person reads the four late security fixes. See owner_closure in 07.1-VERIFICATION.md.
- 8 and 9: CLOSED 2026-12-09. Every check passed (the last ones: the WhatsApp preview on the live site,
  owner; the comment box over the phone keyboard, the people list after a restart and the h1 swap, Claude
  in the iPhone simulator and WebKit); forced colours waived; the real phone comment and follow notes after
  launch. See owner_closure in 08-VERIFICATION.md and 09-VERIFICATION.md.
Real phone checks need a second live account, which needs the Resend domain first.

Merged on local main 2026-12-09 (not pushed): blocked people's reports are hidden from the blocker
(261209-bhr); My activity lists the reports you marked resolved in a Marked resolved row, and the line
under each part's title is gone (261209-mrs). Merged 2026-12-08: Skip on the star box keeps the report open
and sits beside the stars; the star box is always in the report card; Share on the report is the icon
alone.

Merged on local main 2026-12-07 and 08 from the owner's checks (not pushed): the bell gets an x on each
row and Clear all, the same on the Updates page (quick 261207-mbh, td2); bell rows about ended reports drop
out (sz9); bell comment rows name the person, plus a liked your comment row (niy) and a new follower row
(imq); the pin card gets a comments button, a More menu holding Stop updates and Flag as a glyph and a
short word, and a wider laptop bubble (ne9, t68 and follow ups); the full report keeps More, its Back is
the arrow alone, and a refresh keeps it open; My activity shows Updates again and is a list of rows that
each open alone with a back arrow on the laptop too (wgp and a follow up); a press on the vote already cast
says "You confirmed this." and the wait between vote changes is one minute with a running timer; the
report's X closes it again; Being checked as words and a tag; the ask on return; reason filters (All plus
one button per reason, with counts) on the moderator's Flagged reports and Flagged comments; the Under
review and Removed windows show the report as its map card.

Progress: [████████████████████] 14/14 phases complete (100%)

## Performance Metrics

**Velocity:**

- Total plans completed: 19
- Average duration: N/A
- Total execution time: 0 hours

**By Phase:**

| Phase | Plans | Total | Avg/Plan |
|-------|-------|-------|----------|
| 01 | 15 | - | - |
| 07 | 4 | - | - |

**Recent Trend:**

- Last 5 plans: N/A
- Trend: N/A

*Updated after each plan completion*

## Accumulated Context

### Decisions

Decisions are logged in PROJECT.md Key Decisions table.
Recent decisions affecting current work:

- Roadmap: Trust mechanic split into two phases (Phase 2 core, Phase 3 hardening) rather than
  merged, because the geohash-precision and confirmer-location-capture decisions Phase 3 resolves
  are load-bearing design choices, not incidental polish (see research SUMMARY.md Phase Ordering
  Rationale).

- Roadmap: Phase 6 (Coordination) depends on Phase 3, not just Phase 2 — triage ordering
  (COORD-04) and field-verified priority (COORD-06) consume the diversity-weighted trust signals
  built in Phase 3.

### Pending Todos

- **[2026-09-16] Real 3D WebGL globe on login screen** — user wants the Phase 1.1 login page's
  flat CSS-masked rotating SVG globe replaced with a genuine 3D render, raised live during Phase 2
  UAT. Not scoped/planned — needs a design pass (new WebGL dependency vs. this project's
  no-build-step stack). See `.planning/todos/pending/2026-09-16-real-3d-webgl-globe-on-login-screen.md`.

- ~~Phase 2 discuss-phase session is paused mid-way~~ — **done 2026-09-12**: resumed and
  completed all 4 originally-selected areas (Confirm/Dispute interaction, Hidden vs Retracted
  triggers, Visibility-state visual treatment, Resolved-marking flow) plus a 5th area
  (Confirmer location-capture method, resolving the open item PROJECT.md flagged for TRUST-03).
  See `.planning/phases/02-trust-mechanic-core-confirm-dispute-visibility/02-CONTEXT.md`.

- ~~Phase 2 needs `/gsd-ui-phase 2`~~ — **done 2026-09-15**: `02-UI-SPEC.md` approved, 6/6
  dimensions passed, 0 recommendations.

- ~~Phase 2 needs `/gsd-plan-phase 2`~~ — **done 2026-09-15**: research complete
  (`02-RESEARCH.md`), pattern map complete (`02-PATTERNS.md`), 8 plans across 7 waves committed
  (`02-01`, `02-02`, `02-03a`, `02-03b`, `02-04`, `02-05`, `02-06`, `02-07`). The initial
  single-shot planner call stalled after 600s with nothing written; recovered by switching to
  chunked mode (one plan per agent call, committed individually) — see `02-PLAN-OUTLINE.md` for
  the full plan breakdown and cross-plan contracts. **Verification: done 2026-09-15** — 7 parallel
  gsd-plan-checker passes (one per wave) over all 8 plans, all passed (1 non-blocking warning
  found and fixed same session). Next: `/gsd-execute-phase 2`.

- ~~Phase 1.1 (Identity & Login) needs its own `/gsd-discuss-phase 1.1` session~~ — **done
  2026-09-10**, see `.planning/phases/01.1-identity-login-mandatory-email-verification/01.1-CONTEXT.md`.

- ~~Phase 1.1 needs `/gsd-plan-phase 1.1`~~ — **done 2026-09-11**: 7 plans across 6 waves,
  gsd-plan-checker VERIFICATION PASSED after 4 revision iterations (D-12/D-13 account-menu and
  merged-Activity-section rework, the "full header everywhere" wave-5/6 swap, and the provisional
  wordmark's removal). Ready for `/gsd-execute-phase 1.1`.

### Blockers/Concerns

- **[2026-09-16] Phase 2 code review WARNING: vote routes have no rate/velocity limit** —
  `02-REVIEW.md` (WR-01): `POST /api/reports/{id}/confirm|dispute|resolve|reopen` carry no
  rate-limiting of any kind, unlike `/api/auth/request-link`. The `votes` table is append-only by
  design (no unique key), and the independence predicate depends on a client-supplied,
  server-unverifiable GPS coordinate — so a single verified account can currently cast unlimited
  votes with no throttle. This bears directly on the Core Value's "resistant to trivial gaming"
  framing. Not a Phase 2 must-have (rate limiting is ROBUST-04, Phase 4's scope) and the phase's
  verifier confirmed it's correctly out of scope here — but worth prioritizing early in Phase 4,
  or as a standalone hardening plan before Phase 4 if it's used in a public demo sooner.

- **[2026-09-16] Verifier escalation: ROADMAP.md's Phase 2 `Mode: mvp` flag vs. non-user-story
  Goal wording** — `02-VERIFICATION.md`'s `mode_guard` frontmatter: the phase is tagged `Mode: mvp`
  but its Goal field is a capability statement, not `As a <role>, I want to <capability>, so that
  <outcome>.` form. The verifier's own guard refused to force the MVP User Flow Coverage table and
  instead verified directly against ROADMAP's 5 explicit numbered Success Criteria (which worked
  fine — 5/5 confirmed). A human should decide: rewrite the Goal line as a user story, or clear the
  `Mode: mvp` flag for this phase, so future verification/planning runs on Phase 2 (e.g. gap
  closure) don't hit the same guard. Non-blocking for now since the direct-Success-Criteria path
  fully substituted.

- ~~**[2026-09-12] Phase 1.1 verification found one gap: SC4/IDENT-04 abuse resistance does not
  hold**~~ — **closed 2026-09-12**: gap-closure plan `01.1-08` (wave 7) replaced chi's deprecated,
  spoofable `middleware.RealIP` with `middleware.ClientIPFromRemoteAddr`, and replaced the
  per-email cooldown's unserialised check-then-insert with a single atomic
  `INSERT ... ON CONFLICT (email) DO UPDATE ... RETURNING` claim (new `email_cooldowns` table).
  Independently re-verified against the live code by a fresh `gsd-verifier` pass (not just trusted
  from the plan's own SUMMARY) — `middleware.RealIP` and `LatestTokenForEmail` are both confirmed
  absent from the codebase, and all 7 adversarial tests (3 forged-header variants, 4 concurrency
  tests) pass. It supersedes two of `01.1-05`'s declared must-haves (the `LatestTokenForEmail` key
  link and the `ORDER BY created_at DESC` artifact string) — recorded in `01.1-08-PLAN.md`'s
  supersession table, not a silent regression.

- **[2026-09-12] SC2/IDENT-02 (real Resend delivery) needs one human check, not a code fix** — no
  test ever makes a live call to Resend by explicit design, so delivery has never been exercised.
  This is the **only remaining item before Phase 1.1 fully closes** — tracked in `01.1-UAT.md`;
  run `/gsd-verify-work 1.1` with a real `RESEND_API_KEY` and a DNS-verified `RESEND_FROM` domain
  to confirm and close it out.

- **[2026-09-10] Resend custom-domain DNS verification is a pre-launch requirement**: Resend's
  sandbox sender (`onboarding@resend.dev`) only delivers to the account owner's own signup email
  until a custom domain is DNS-verified — until then, no real visitor can receive a verification
  link, and since login is mandatory to view anything (D-05), that means an unusable app for
  everyone but the developer. Plan 01.1-03 documents this in README.md as a required pre-launch
  checklist item (add + DNS-verify a domain, then set `RESEND_FROM`), per the user's explicit
  decision to plan for it now rather than defer it. Same category of blocker as the DLT
  registration item below — a real account/DNS-configuration step, not something code can work
  around.

- **[2026-09-10] Access model reversed mid-Phase-2-discussion**: anonymous no-signup posting
  (Phase 1's FOUND-01, shipped and verified) is superseded by mandatory email verification via
  magic link, inserted as new Phase 1.1 before Phase 2. Phone OTP was explicitly rejected — no
  free tier at any real SMS volume, and the cheap route needs India DLT sender registration
  (business paperwork, not just an API key). See PROJECT.md Key Decisions for the full tradeoff
  record.

- ~~Confirmer location-capture method unresolved~~ — **resolved 2026-09-12** during Phase 2's
  discuss-phase session: GPS prompt, asked once per session/device and cached (not IP-derived —
  this project's own CGNAT finding would collapse genuinely-independent nearby voters into one
  cell); a denied prompt blocks the vote rather than accepting it uncounted. See `02-CONTEXT.md`
  D-17/D-18.

- **Geohash cell-size precision has no benchmarked value** — still open for Phase 3's
  diversity-weighting display count (TRUST-05). Note: Phase 2's research (`02-RESEARCH.md`)
  separately picked `voterGeohashPrecision = 7` (~153m cells) for the independence-predicate gate
  only — deliberately distinct from the report's own existing precision-8 geohash column and from
  whatever precision Phase 3 benchmarks for the display curve.

- **India IT Rules 2021 intermediary-liability applicability is LOW confidence** — get an actual
  legal/mentor review before any wide public promotion; not required before initial deploy
  (Phase 4 ships the disclaimer, not a legal clearance).

- **Official feeds (checked 2026-10-03)**: NDMA SACHET (an open RSS of CAP alerts that carries IMD, CWC and state
  warnings) is the first Phase 5 integration, pending a spike on polygons versus area names, the scheduler on a
  sleeping host and NDMA's terms. IMD's own APIs need a key or an allow-listed IP and are not used. GDACS is second.

- **REQUIREMENTS.md coverage count corrected**: the file's own Coverage block stated "27 total"
  v1 requirements, but 33 unique requirement IDs are actually enumerated (FOUND 6, TRUST 9,
  COORD 8, ROBUST 8, OPS 2). All 33 are mapped across the 6 phases above; the stale "27" count
  has been corrected in REQUIREMENTS.md.

- **[Phase 1] Non-blocking security warnings from `01-SECURITY.md`**: three plans (01-03/01-04/
  01-06) claimed a "grep gate on markup-parsing sinks" that was never actually committed as a
  test — the live no-`innerHTML` property currently holds (verified by direct inspection), but
  nothing guards the regression, so a future `el.innerHTML = report.description` would ship
  stored XSS with a green build. `TestVendorMapScriptsLoadInDependencyOrder` also only asserts the
  SRI `integrity="sha256-` prefix, not the actual hash value. Worth a small follow-up plan; not
  urgent since threats_open: 0 at the current ASVS L1 gate.

- **[Phase 1] CI Go-version pin is looser than go.mod**: `.github/workflows/ci.yml` pins
  `go-version: '1.25'` while `go.mod` requires `go 1.26.4`. `GOTOOLCHAIN=auto` downloads the right
  toolchain so CI still runs correctly today, but there's no explicit `toolchain` directive or
  `GOTOOLCHAIN` override — worth tightening so this isn't silently relying on default behavior.

### Quick Tasks Completed

| # | Description | Date | Commit | Directory |
|---|-------------|------|--------|-----------|
| 260921-mf2 | Activity page: replace Back to map text link with a back-arrow icon control, perfect placement | 2026-09-21 | 9719806 | [260921-mf2-activity-page-replace-back-to-map-text-l](./quick/260921-mf2-activity-page-replace-back-to-map-text-l/) |
| 260923-mb0 | Give the map popup the same severity-tinted background the feed row already has | 2026-09-23 | 5ebeda4 | [260923-mb0-give-the-map-popup-the-same-severity-tin](./quick/260923-mb0-give-the-map-popup-the-same-severity-tin/) |
| 260923-qwi | Replace the wordy Theme text label with a two-state sun/moon icon toggle, dropping System mode | 2026-09-23 | 3ace168 | [260923-qwi-replace-the-wordy-theme-text-label-with-](./quick/260923-qwi-replace-the-wordy-theme-text-label-with-/) |
| 260923-rra | Move the theme toggle out of the account menu into a floating button below the report FAB (which moved up to make room) | 2026-09-29 | 3330dda | [260923-rra-move-the-theme-toggle-out-of-the-account](./quick/260923-rra-move-the-theme-toggle-out-of-the-account/) |
| 261008-t9o | Revise Phase 4 plans 04-13 and 04-29 to match the built Phase 3 code | 2026-10-09 | ef3e01f | [261008-t9o-revise-phase-4-plans-04-13-and-04-29-to-](./quick/261008-t9o-revise-phase-4-plans-04-13-and-04-29-to-/) |
| 261010-psc | Stop the page scrolling to the list row when a map pin is clicked (amendment A87) | 2026-10-10 | 69470d6 | [261010-psc-stop-the-page-scrolling-when-a-pin-is-clicked](./quick/261010-psc-stop-the-page-scrolling-when-a-pin-is-clicked/) |
| 261013-ubs | Fix the red GitHub CI cross: truncate the cooldown test time to microseconds (test only) | 2026-10-13 | 874f03e | [261013-ubs-fix-the-red-github-ci-cross-truncate-the](./quick/261013-ubs-fix-the-red-github-ci-cross-truncate-the/) |
| 261209-bhr | A block hides the blocked person's reports from the blocker everywhere, Critical included, one way (owner: "If we blocked it, just keep it hidden. We don't have to see it.") | 2026-12-09 | d6d6ad4e | [261209-bhr-blocked-people-reports-are-hidden](./quick/261209-bhr-blocked-people-reports-are-hidden/) |
| 261209-kdj | On the laptop the person button is a gear whose menu holds Settings and Log out; My profile left it, as Profile in the bar is the one way to the profile (owner: "i think the log out should be there") | 2026-12-09 | 80df2bc5 | [261209-kdj-no-person-button-on-the-real-app-bars](./quick/261209-kdj-no-person-button-on-the-real-app-bars/) |
| 261209-m8f | Your own profile gets the same ... (More) button as other profiles, beside the counts, with Edit profile inside it in place of the Edit profile button (owner: "yes") | 2026-12-09 | f9fb0b92 | [261209-m8f-edit-profile-in-the-more-menu-on-your-ow](./quick/261209-m8f-edit-profile-in-the-more-menu-on-your-ow/) |
| 261209-prv | One command local preview: `make preview` remakes the local database p9_preview with the made up people of cmd/seedprofiles and their reports around Benz Circle, then serves the app at 127.0.0.1:8788 (owner: "yes make the one command"; gsd-fast, no folder) | 2026-12-09 | 35cd70ee | - |
| 261209-swv | The preview's main made up account is swathi.v, shown as Swathi V, in place of ravi.k: cmd/seedprofiles and its test, scripts/preview.sh and the README (owner: "can you change ravi.k to swathi.v?"; gsd-fast, no folder) | 2026-12-09 | b955e88a | - |
| 261210-009 | A professional README: the pitch, the Demo link, the status, 4 Demo screenshots, the problem, what makes it different, key decisions, what was left out on purpose, how it was built and the stack; the setup text moved verbatim to SETUP.md with every pointer and test following it; the launch to-dos in docs/LAUNCH-CHECKLIST.md; the raster scan allows the 4 screenshots by exact path (owner: "fix the README, make it professional") | 2026-12-10 | b70d20f6 | [261210-009-professional-readme-setup-text-moved-to-](./quick/261210-009-professional-readme-setup-text-moved-to-/) |
| 261210-prd | The product requirements document as PRD.md at the root, linked first in the README Documents line, written from the code and .planning and read in full before commit; the launch checklist gains the Nearby read limits (UF-03-04) (owner: "we dont have a project requirement document?"; gsd-fast, no folder) | 2026-12-10 | 0f0ae077 | - |
| 261211-desc | The README's first line is the short description, the same text as the GitHub About box: a live map of emergencies and other local situations, not only floods and cyclones (owner: "it's not just about them. It's about every other emergency or a situation", then "yes"; gsd-fast, no folder) | 2026-12-11 | 735569eb | - |

### Roadmap Evolution

- Phase 03.1 inserted after Phase 3: Report history views (not urgent: placed after Phase 3 because it consumes Phase 3's outcome labels)
- Phase 03.2 inserted after Phase 3: In-app updates and trusted-reporter alerts (placed after Phase 3 because it uses the trust object and reliability tag)
- Phase 5 edited: edited fields: goal, requirements, success_criteria (now leads with NDMA SACHET official alerts, GDACS second)
- Phase 8 edited: edited fields: goal, depends_on, requirements, success_criteria (page and timeline first, comments after Phase 4 moderation)
- Phase 9 added: Followable reporter profiles (opt-in, Reliable reporters only; first to cut)
- Phase 999.3 added: PWA shell and Web Push (backlog)
- Phase 999.4 added: Email digests for updates (backlog)
- Phase 999.5 added: Replay the last 24 hours (backlog)
- Phase 8 edited: review fixes: notify only once Live, views partition, Phase 8 before Phase 6, Phase 5 spike gate, Phase 9 lifecycle
- Phase 4 edited: edited fields: goal, depends_on, requirements, success_criteria (added the Phase 4 scope from 04-CONTEXT.md: moderator screen with the Flag control, Disclaimer and Policy pages, vote throttling, posting and voting on the Low data view; goal reworded as a user story; ROBUST-09 and ROBUST-10 added)

## Deferred Items

Items acknowledged and carried forward from previous milestone close:

| Category | Item | Status | Deferred At |
|----------|------|--------|-------------|
| *(none)* | | | |

## Session Continuity

Last session: 2026-11-03T09:43:07.306Z
Stopped at: context exhaustion at 78% (2026-11-03)
Phase 3 so far: context (D-01 to D-23, R-01 to R-08), research, a draft validation plan (V-01 to V-42) and
the design brief are committed. The popup was then sketched (sketches 001 and 002 in `.planning/sketches/`,
four independent reviews) and the owner chose variant d4, built from their own reference image. Sketch 001 is
closed and committed (`124d34c`). Its README lists where d4 departs from locked decisions D-18, D-19, D-20 and
D-22 and from validation rows V-39 and V-40 (a pill severity label, grey signal words, one disclosure button
instead of per word reasons, a 340px neutral card, an always visible too far sentence, a comments footer whose
backend is Phase 8). The UI contract has to record each of those as an explicit amendment. Sketch 002 (report
page and thread) stays open until Phase 8 (report page and comments) is scoped.

Order of work from here: write the UI contract (`/gsd-ui-phase 3`, which now sees the packaged sketch
findings), then plan (`/gsd-plan-phase 3`). `/gsd-plan-phase 3` exits at the UI gate until a UI-SPEC exists.
Done since the sketch: findings packaged (`93f2088`). On 2026-10-03 the roadmap also gained Phase 3.1 (report
history views), Phase 3.2 (in-app updates and trusted-reporter alerts) and Phase 9 (followable reporter
profiles), Phase 5 now leads with NDMA SACHET alerts, Phase 8 got its goal, dependencies and a timeline-first
split, and three backlog items were captured (PWA and Web Push, email digests, replay). See Roadmap Evolution.

Open items that do not block planning: Phase 2's live retests (`02-UAT.md` is still
`fixes_shipped_pending_retest`; wanted before Phase 3 is executed, because Phase 3 rewrites the popup that the
Mark resolved fix never covered) and Phase 1.1's live Resend delivery check (`01.1-UAT.md`). The `Mode: mvp`
flag on Phase 3 has a Goal that is not written as a user story, the same guard that hit Phase 2, so decide
between rewriting the goal and clearing the flag before planning. Build, review and verification history for
Phases 1.1 and 2 lives in their phase directories and in git history.

Resume file: .planning/phases/03.1-report-history-views/03.1-UI-SPEC.md
