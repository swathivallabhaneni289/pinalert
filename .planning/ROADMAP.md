# Roadmap: Pinalert

## Overview

Pinalert started as six vertical slices (extended since, see the last paragraph below), each one something a real visitor can try end-to-end.
Phase 1 gets the base reporting loop live (submit, view, expire) with the anonymous session
identity, API docs, and CI in place from day one, since retrofitting the schema/session model
later is expensive. Phase 2 builds the Core Value itself — confirm/dispute voting resolved by a
single, concurrency-safe `VisibilityResolver` — as its own complete slice, gated by an
independence predicate before any weighting refinement is layered on. Phase 3 hardens that same
trust display against trivial gaming (diversity-weighted counts, split confidence/reliability
signals) as a dedicated slice, because the geohash-precision and confirmer-location-capture
decisions it resolves are genuinely load-bearing, not incidental polish. Phase 4 makes the app
survive real conditions — degraded networks, abuse pressure, legal exposure. Phase 5 solves the
empty-map-on-first-visit problem with official alerts (NDMA SACHET, in an Alerts view and banner), GDACS pins on the map and a working demo. Phase 6 (coordination: safety check-ins, needs and
offers, triage, responder claims, receipts) was removed on 2026-10-16 by the owner's decision that
Pinalert informs people a situation is happening and does not arrange help; its shareable card
moved to Phase 8.

Added 2026-10-03, after the Phase 3 popup sketch: Phase 3.1 (report history views) and Phase 3.2
(in-app updates and trusted-reporter alerts) sit right after Phase 3 because they consume its trust
object, outcome labels and reliability tag. Phase 5 now leads with NDMA SACHET alerts. Phase 8
(report page and comments) ran before Phase 6 because Phase 6's receipts and shareable cards linked to its
page (Phase 6 was removed on 2026-10-16 and the shareable card now lives in Phase 8), and Phase 9 (followable reporter profiles) comes last. Suggested cut order if time runs short, from the
2026-10-03 independent reviews: Phase 9 first, then the Reliable-reporter filter and alerts (NOTIF-04 and
NOTIF-05) from Phase 3.2, then the comments half of Phase 8, then the GDACS pins in Phase 5. Email digests
stay in the backlog.

## Phases

**Phase Numbering:**

- Integer phases (1, 2, 3): Planned milestone work
- Decimal phases (2.1, 2.2): Urgent insertions (marked with INSERTED)

Decimal phases appear between their surrounding integers in numeric order.

- [x] **Phase 1: Foundation — Report & Map** - Anonymous visitors can submit and view location-tagged reports on a live map, with read-time auto-expiry, OpenAPI docs, and CI in place. (original 10 plans completed 2026-09-06; reopened for the vector basemap migration, plans 01-11/01-12; gap-closure round 2 (01-13) fixed the solid-black-icon defect; gap-closure round 3 (01-14) landed 2026-09-09 — raised glyph ink coverage and fixed badge contrast across all 18 severity/age/theme pairings; gap-closure round 4 (01-15) landed 2026-09-09 — live-tested fix for dark-mode category-tile glyph color, the actual root cause 01-14's stroke-width diagnosis missed, plus two caching-bug fixes; see `01-UAT.md`) (all 15 plans complete; UAT passed 10/10 with 0 open issues; verification passed including MVP-mode User Flow Coverage, security SECURED with 0 open threats, Nyquist validation compliant) (completed 2026-09-10) — **note:** this phase's anonymous/no-signup access model (FOUND-01) was superseded 2026-09-10 by Phase 1.1's mandatory login decision; the shipped code is unaffected, but the product's access model changes starting Phase 1.1
- [x] **Phase 1.1: Identity & Login — Mandatory Email Verification** *(INSERTED 2026-09-10 — urgent insertion, decided during Phase 2 discussion)* - A visitor must verify an email address via a magic link before they can submit a report or cast a confirm/dispute vote; supersedes Phase 1's anonymous-access model. (completed 2026-09-12)
- [x] **Phase 2: Trust Mechanic Core — Confirm/Dispute & Visibility** - Users can confirm/dispute reports through one shared, concurrency-safe visibility resolver with a provisional gate and resolved marking. (original 8 plans completed 2026-09-15; **reopened 2026-09-17** for gap-closure round 1 — a human UAT walkthrough found 6 gaps, 3 major and 3 minor, all diagnosed in `02-UAT.md`: the inline resolve confirmation never replaced the button row, its prompt was illegible in the map popup, a Safari Back navigation showed a stale feed after Reopen, the Activity page had no way back to the map, plus two user-requested scope changes — a persisting "Show disputed" filter and an in-app light/dark toggle. Plans 02-08, 02-09 and 02-10, all wave 8, mutually parallel, executed and merged 2026-09-18; gap-closure round 2, plans 02-11 to 02-14, wave 9, merged 2026-09-23) **All 15 plans complete. The live UAT passed 12 of 12 on 2026-10-06 and the verification report was re-run and returned `passed` (21 of 21, with eight accepted limitations written down in `02-VERIFICATION.md`).** The security review (`/gsd-secure-phase 2`) closed on 2026-10-07 with `threats_open: 0` against the plan-time register (`02-SECURITY.md`). The code review's CR-01 (no vote throttle, voter location cannot be proven) sits outside that register, is not accepted, and stays open, tracked in Phase 4 (ROBUST-04) and Phase 3 (TRUST-05, TRUST-07). (completed 2026-10-07)
- [x] **Phase 3: Trust-Model Hardening — Diversity-Weighted Trust** - "Confirmed by N nearby" and the reliability/currency signals reflect distinct nearby corroboration, resistant to trivial gaming. (31 plans, completed 2026-10-13)
- [x] **Phase 3.1: Report history views** *(INSERTED 2026-10-03)* - A reader can switch the list and map between Active, Resolved, Disputed and Past reports, search another area, and filter by category and severity. (completed 2026-12-07, owner closure: VoiceOver, High Contrast and the stranger read waived)
- [x] **Phase 3.2: In-app updates and trusted-reporter alerts** *(INSERTED 2026-10-03)* - A signed-in person is told inside the app when a report they care about changes, and can ask to hear when a Reliable reporter posts nearby. (completed 2026-12-07, owner closure: VoiceOver waived, phone look accepted)
- [x] **Phase 3.4: App layout** *(INSERTED 2026-10-16, runs before 3.2; the 3.1 and 4 hands-on tests wait until it is built (owner, 2026-10-16))* - Every screen rebuilt from the approved clickable mockup (sketch 007): Nearby, Official alerts and My activity as the main places, the phone list as a sheet over the map, one Settings page, a two pane Post a report on the laptop, and a first-time flow with the disclaimer agreed, the same features on phone and laptop. (44 plans, completed 2026-10-22)
- [x] **Phase 3.3: Installable app and phone alerts** *(INSERTED 2026-10-15)* - The site can be installed to the home screen, and an installed phone can be notified, even with the site closed, for five kinds: critical reports near the person's home area (a town or area the person chose), on by default; severe official alerts for the area, on by default and switched on by Phase 5; and, off by default, changes to reports the person posted or voted on, a Reliable reporter posting near them, and someone they follow posting. (completed 2026-12-08, owner closure: the real phone alerts are checked after launch)
- [x] **Phase 4: Robustness — Real-World Resilience** - The app stays usable on degraded networks, under abuse/moderation pressure, and with clear legal footing. (completed 2026-12-09, owner closure: the contact email is set on Render on launch day; a lawyer or mentor reads the legal pages before wide promotion)
- [x] **Phase 5: Official Feed & Demo Mode** - First-time visitors see official alerts (NDMA SACHET, including IMD and CWC) in an Alerts view and banner, GDACS pins on the map, and a working demo immediately, instead of an empty product. (completed 2026-12-09, owner closure: official alerts arriving on the live site and one silent alert on a real phone are checked after launch)
- **Phase 6 (REMOVED 2026-10-16): Coordination** - Removed by the owner: Pinalert informs people that a situation is happening, it does not arrange help. Safety check-ins, needs and offers, the rescue team list, responder claims and the receipt code are dropped; the shareable card moved to Phase 8. The number is kept as a gap so Phases 7, 8 and 9 keep theirs.
- [x] **Phase 7: Address search box for report location** - A reporter can type an address to place the report pin, alongside the draggable pin. (4 of 4 plans complete, UAT 6 of 6 passed, security review closed) (completed 2026-09-29)
- [x] **Phase 7.1: Password sign in and usernames** *(INSERTED 2026-10-25, split out of Phase 8 at planning)* - A person signs up with an email, a password and one typed 6-digit code, signs in with the password, and gives a required Username, Name and Home area in step 4; builds after Phase 5 and before Phase 8. (completed 2026-12-09, owner closure: a real code email, the installed app sign in on a real iPhone and the sign in speed are checked after launch)
- [x] **Phase 8: Report page and comments** - A reader can open any report into its own page with the trust block and a history timeline, and later read and add moderated comments. (completed 2026-12-09, owner closure: the real phone comment note is checked after launch)
- [x] **Phase 9: Followable reporter profiles** - Reporters who opt in and have earned the Reliable tag can be followed (their Followers and Following lists are public, owner decision 2026-10-16), and followers are told when they post. First to cut if time runs short. Amended 2026-12-02 (owner, quick 261202-fal): every live account can be followed, whatever its tag. (completed 2026-12-09, owner closure: the installed phone follow note is checked after launch)

Build order (owner, 2026-10-16): sign off 3.1 and 4, then 3.4, 3.2, 3.3, 5, 8, 6, 9; the explainer video last.
Planning note, 2026-10-25: Phase 6 is removed, and Phase 7.1 (split out of Phase 8 under 08-CONTEXT D-11) builds right after 5 and before 8, so the order after 3.3 is 5, 7.1, 8, 9.

## Phase Details

### Phase 1: Foundation — Report & Map

**Goal**: As a visitor, I want to submit a location-tagged emergency report and see it alongside other nearby reports on a live map, so that I can report and track emergencies without needing to create an account.
**Mode:** mvp
**Depends on**: Nothing (first phase)
**Requirements**: FOUND-01, FOUND-02, FOUND-03, FOUND-04, FOUND-05, FOUND-06, OPS-01, OPS-02
**Success Criteria** (what must be TRUE):

  1. A first-time visitor is automatically issued an anonymous session (cookie/localStorage, no signup) and can immediately submit a report.
  2. A visitor can submit a report with location, category (flood/earthquake/fire/storm-cyclone damage/road blocked/power outage/shelter open/rescue needed/other — 9 categories), severity, and description; a shelter-open report additionally records a capacity status (Available/Limited/Full/Closed) with an optional headcount.
  3. A visitor can view a feed of reports filtered to those near their current location (bounding-box + Haversine, not a full-table scan) and see the same reports as pins on a Leaflet/OpenStreetMap map.
  4. A report stops appearing in the feed once its expiry time passes, checked live on every read — not solely dependent on a background sweep job.
  5. The JSON API is documented via a browsable OpenAPI/Swagger spec at a stable URL, and every push runs automated tests, `go vet`, and a build check via CI.

**Plans**: 15/15 plans complete
Plans:
**Wave 1**

- [x] 01-01-PLAN.md — Repo scaffold, schema migration, test-DB infrastructure, GitHub Actions CI (wave 1)
- [x] 01-02-PLAN.md — Design system: complete token layer, dark mode, 9 committed category glyphs (wave 1)

**Wave 2** *(blocked on Wave 1 completion)*

- [x] 01-03-PLAN.md — Server slice: anonymous HMAC session, submit, nearby feed, proven end to end (wave 2)

**Wave 3** *(blocked on Wave 2 completion)*

- [x] 01-04-PLAN.md — Browser slice: page shell, shared client store, live Leaflet map, minimal submit — walking skeleton closes (wave 3)

**Wave 4** *(blocked on Wave 3 completion)*

- [x] 01-05-PLAN.md — Full submission modal: 3×3 category grid, accessible severity slider, shelter capacity, validation (wave 4)
- [x] 01-06-PLAN.md — Feed list: severity-first ordering, age-ramp desaturation, map/list sync, view toggle, states (wave 4)
- [x] 01-07-PLAN.md — OpenAPI/Swagger docs at a stable URL with a drift guard (wave 4)

**Gap closure** *(from `01-UAT.md`; run via `/gsd-execute-phase 01 --gaps-only`)*

- [x] 01-08-PLAN.md — Guard the modal backdrop's `[hidden]` display rule (UAT Test 1 blocker) and restyle the severity slider track/thumb (wave 1)
- [x] 01-09-PLAN.md — Give the primary map container a self-resolving viewport height so Leaflet has an area to paint tiles into (UAT Test 1 retest blocker), locked by a CSS contract test (wave 1)
- [x] 01-10-PLAN.md — Enable retina tile fetching on both Leaflet tile layers so map labels are sharp on HiDPI displays (UAT Test 1 cosmetic follow-up), locked by a JS contract test (wave 1)

**Vector basemap migration** *(deliberate quality upgrade chosen by the user, researched in `01-11-RESEARCH.md`; NOT gap closure — run via `/gsd-execute-phase 01`)*

- [x] 01-11-PLAN.md — Load the MapLibre GL renderer and the Leaflet bridge as SRI-pinned vendor tags in dependency order, locked by a template contract test, and update the stack documentation (wave 1)
- [x] 01-12-PLAN.md — Swap both Leaflet basemaps to the OpenFreeMap liberty vector style via the bridge, with a WebGL-gated fallback to the existing OpenStreetMap raster layer, locked by a rewritten JS contract test (wave 2)

**Gap closure (round 2)** *(from `01-UAT.md` Tests 2 and 6; run via `/gsd-execute-phase 01 --gaps-only`)*

- [x] 01-13-PLAN.md — Recolour the nine category glyphs through a CSS mask so page CSS reaches them, fixing solid-black icons in dark mode across map pins, feed rows and the modal grid, locked by two contract tests (wave 1)

**Gap closure (round 3)** *(from `01-UAT.md`'s two `status: diagnosed` gaps on Tests 2 and 6, diagnosed in `.planning/debug/category-glyph-legibility.md`; run via `/gsd-execute-phase 01 --gaps-only`)*

- [x] 01-14-PLAN.md — Give the nine glyphs enough ink to be identifiable at the 17.6px feed-row size and give every badge glyph a 3:1 foreground across all 18 severity/age/theme pairings, locked by two computed gates (stroke width per render context, WCAG contrast matrix); folds in 01-REVIEW.md WR-01 (wave 1)

**Gap closure (round 4)** *(live-tested fixes from a real-browser UAT walkthrough on 2026-09-09; 01-14's stroke-width diagnosis proved insufficient in practice — the actual fix was category-tile glyph color, not thickness; documented retroactively per the project's process-deviation convention, see `01-15-PLAN.md`)*

- [x] 01-15-PLAN.md — Fix category-tile glyph color in dark mode (`.category-tile .icon-glyph` / `--selected` counter-rule), revert the unrequested map/feed stroke-width thickening, reduce oversized badge glyphs (55%→48%), and fix two independent caching bugs (stale server processes, unversioned static asset URLs) via an `AssetVersion` cache-busting mechanism and dev-mode `Cache-Control: no-store` (wave 1)

**UI hint**: yes

### Phase 1.1: Identity & Login — Mandatory Email Verification

*(INSERTED 2026-09-10.)* Decided mid-way through discussing Phase 2: the user raised a real
concern that fully anonymous voting is gameable (multiple devices/sessions from one person), and
after weighing it against the independence predicate (distinct session + distinct geohash cell)
already planned for Phase 2, decided the accountability gap was worth closing with mandatory
login rather than relying on location-diversity alone. Phone OTP was ruled out on cost grounds
(no free tier at any real volume; the cheap route additionally requires India DLT sender
registration) — see Key Decisions in PROJECT.md for the full tradeoff discussion. This phase must
land before Phase 2, because Phase 2's vote/independence design is now built against verified
accounts, not anonymous sessions.

**Goal**: As a visitor, I want to verify my email with a magic link before I can report or vote, so that every report and vote is tied to an accountable, verified identity.
**Mode:** mvp
**Depends on**: Phase 1
**Requirements**: IDENT-01, IDENT-02, IDENT-03, IDENT-04, IDENT-05
**Success Criteria** (what must be TRUE):

  1. A visitor cannot submit a report or cast a confirm/dispute vote without first verifying an
     email address by clicking a magic link sent to it.

  2. Verification-email delivery works through a free-tier transactional email provider (e.g.
     Resend), within its free quota — no paid SMS or phone verification path exists in this phase.

  3. A verified user can view a profile page listing their own submitted reports and their
     voting/confirm-dispute activity.

  4. Verification-email requests are rate-limited per email address and per IP (30-60 second
     resend cooldown), so the email-sending endpoint can't be trivially abused for spam or cost
     inflation.

  5. The Phase 1 session-cookie mechanism continues to carry identity underneath the new
     verified-account gate — Phase 2's votes/reports still key off `session_id` as designed, just
     now backed by a verified account rather than an anonymous one.

**Decided in `01.1-CONTEXT.md`** (discussed 2026-09-10): magic link over a typed code; link
expires after 5 minutes; login is required to view anything, not just to act; the landing screen
shows a continuous rotating-globe background with the login form already interactive on top;
sessions are long-lived (reuses Phase 1's existing 1-year cookie), support simultaneous
multi-device login, and have an explicit logout; no account-recovery mechanism exists for v1 —
losing email access means verifying a new one and starting fresh.

**Plans**: 8/8 plans complete
Plans:
**Wave 1**

- [x] 01.1-01-PLAN.md — Request a magic link: identity schema, token primitives, mailer seam, login gate screen (wave 1)

**Wave 2** *(blocked on Wave 1 completion)*

- [x] 01.1-02-PLAN.md — Click the link and get in: atomic single-use consumption, account/session binding, five outcome screens (wave 2)
- [x] 01.1-03-PLAN.md — Real Resend delivery, fail-fast mailer loader, and the pre-launch domain-verification note (wave 2)

**Wave 3** *(blocked on 01.1-02)*

- [x] 01.1-04-PLAN.md — The gate closes: requireVerifiedAccount middleware, route regrouping, API reference realigned (wave 3)

**Wave 4** *(blocked on Wave 3 completion)*

- [x] 01.1-05-PLAN.md — Abuse resistance: per-email cooldown, per-IP token bucket, live resend countdown (wave 4)

**Wave 5** *(blocked on Wave 4 completion)*

- [x] 01.1-06-PLAN.md — Shared header partial rendered on every gated page: account menu with verified address, Activity item, immediate logout (D-12) (wave 5)

**Wave 6** *(blocked on Wave 5 completion)*

- [x] 01.1-07-PLAN.md — Profile page under that shared header, with one merged Activity section listing the account's reports across devices, plus the logout endpoint (wave 6)

**Wave 7** *(gap closure — blocked on Wave 6 completion)*

- [x] 01.1-08-PLAN.md — Gap closure for SC4/IDENT-04: un-forgeable per-IP limiter key (drops chi's deprecated header-trusting middleware) and an atomic `email_cooldowns` claim replacing the TOCTOU-racy per-address cooldown, both proven by tests that fail against the pre-fix tree (wave 7)

**UI hint**: yes

### Phase 2: Trust Mechanic Core — Confirm/Dispute & Visibility

**Goal**: A user can confirm or dispute a report, and the resulting Hidden/Provisional/Live/Retracted visibility is computed by one shared, concurrency-safe resolver everywhere it's shown.
**Mode:** mvp
**Depends on**: Phase 1.1
**Requirements**: TRUST-01, TRUST-02, TRUST-03, TRUST-04, TRUST-06, TRUST-08, TRUST-09, UX-01
**Success Criteria** (what must be TRUE):

  1. A user can confirm or dispute another user's report, and concurrent votes submitted on the same report at the same time never silently lose an update, verified by an automated concurrency test.
  2. A newly submitted non-critical report displays as "provisional" until a second independent confirmation arrives; a critical/rescue-needed report publishes at full visibility immediately, with no gate.
  3. Only a vote from a distinct verified account AND a distinct geohash cell counts toward that independent confirmation — a report's self-declared severity affects triage sort order only and can never by itself unlock full visibility.
  4. A report's visibility state (Hidden/Provisional/Live/Retracted) is identical everywhere it's shown — feed, map, triage view, and shareable card — because one shared resolver function computes it.
  5. A user (the reporter or a nearby confirmer) can mark a report resolved, removing it from the live feed.

**Plans**: 15/15 plans complete

**Wave 1** *(parallel — zero file overlap, neither depends on the other)*

- [x] 02-01-PLAN.md — The pure `Resolve()` resolver: Hidden/Provisional/Live/Retracted decided in exactly one place, critical bypass over both gates, Hidden fully reversible from live tallies, retract/reopen never latching (D-05..D-09, D-14, D-16) (wave 1)
- [x] 02-02-PLAN.md — Append-only vote log with no shared mutable counter to race on: N concurrent casts from N accounts all land, latest row per (report, account, kind) wins, content and resolution votes never interfere (TRUST-09, D-02) (wave 1)

**Wave 2** *(blocked on Wave 1 completion)*

- [x] 02-03a-PLAN.md — `VotingService.CastVote`: voter geohash cell computed server-side from raw lat/lon, self-vote block scoped to content votes only, expired-report rejection, one shared independence helper (D-03, D-13, D-17) (wave 2)

**Wave 3** *(blocked on 02-03a)*

- [x] 02-03b-PLAN.md — The four vote routes mounted inside the existing verified-account gate from one `handlers.CastVote` factory, with the OpenAPI spec regenerated so OPS-01 stays truthful (wave 3)

**Wave 4** *(blocked on Wave 3 completion)*

- [x] 02-04-PLAN.md — Feed and map return the identical resolver-computed visibility: Retracted never appears, Hidden only under `?show_disputed=true`, plus `your_vote` and `is_own_report` for the client (D-03, D-08, D-10, D-11, D-12) (wave 4)

**Wave 5** *(blocked on Wave 4 completion)*

- [x] 02-05-PLAN.md — First user-clickable increment: Confirm/Dispute on the feed row and the map pin popup from one shared builder, GPS captured once per session with a hard block on denial, nothing rendered until the server answers (D-01, D-02, D-04, D-17, D-18) (wave 5)

**Wave 6** *(blocked on Wave 5 completion)*

- [x] 02-06-PLAN.md — Trust state made legible: Provisional rows and pins dimmed *and* labelled "Unconfirmed", one "Show disputed reports" toggle revealing outlined rows *and* pins from one shared query param, and an empty result that explains itself (D-09, D-10, D-11) (wave 6)

**Wave 7** *(blocked on Wave 6 completion)*

- [x] 02-07-PLAN.md — A report can be taken out of the live feed and put back: "Mark resolved" with an inline destructive confirmation on both surfaces and outcome copy driven by the server's own answer, plus the Activity page's real trust state and "Reopen · not actually resolved" (D-12, D-13, D-15, D-16) (wave 7)

**Gap closure (round 1)** *(from `02-UAT.md`'s six `status: failed` gaps, diagnosed 2026-09-17; the three plans share zero files and run in parallel. Run via `/gsd-execute-phase 02 --gaps-only`)*

- [x] 02-08-PLAN.md — The inline resolve confirmation actually replaces the button row on both surfaces (the base vote-button rule was the one `display` rule in `trust.css` missing its `:not([hidden])` guard), and the Leaflet popup gets a theme-aware surface so its prompt is legible — the popup had been a white box in dark mode since Phase 1 (wave 8)
- [x] 02-09-PLAN.md — The feed refetches when Safari restores it from the back-forward cache, `GET /api/reports` declares itself uncacheable, and the "Show disputed reports" filter is carried in the page URL so a reload keeps the view (a user-requested reversal of the spec's deliberate no-persistence scoping, amended on `02-UI-SPEC.md`) (wave 8)
- [x] 02-10-PLAN.md — The Activity page gets a "Back to map" link, and a three-state System/Light/Dark control in the account menu writes the root `data-theme` attribute Phase 1's `main.css` was already built to read, applied before first paint on every full page including the logged-out ones (wave 8)

**Gap closure (round 2)** *(from `02-UAT.md`'s six `status: failed` gaps, diagnosed live 2026-09-22; the four plans share zero files and run in parallel. Run via `/gsd-execute-phase 02 --gaps-only`)*

- [x] 02-11-PLAN.md — Both map surfaces (the primary map and the report modal's pin-drop map) resolve their OpenFreeMap basemap style from the live theme and re-style it on a toggle via a root-attribute observer, leaving `theme.js` byte-identical; the WebGL-less raster fallback stays light in every theme as an explicitly accepted limitation (wave 9)
- [x] 02-12-PLAN.md — "Show disputed reports" becomes a true partition rather than an additive reveal: `ListableInFeed` returns Live and Provisional only when the flag is off and Hidden only when it is on, with the two test suites, the research diagram and the regenerated OpenAPI spec brought onto the exclusive contract (**resolves backlog Phase 999.2**) (wave 9)
- [x] 02-13-PLAN.md — Provisional dimming strengthened from the intermediate age-ramp mix to 80 percent toward stale with a neutral row wash, behind a new perceptual-distance gate written to fail first against the shipped value, plus the defensive hidden-attribute guard on the Mark Resolved rule (cause still unconfirmed) (wave 9)
- [x] 02-14-PLAN.md — The two mechanical `site-design-rules.md` violations: ten user-visible long dashes rewritten in plain punctuation across nine files (including a third copy of the rate-limit message the debug sweep missed), and the two pill-shaped controls de-pilled, behind a standing gate. The broad polish items are deferred to `/gsd-ui-phase` (wave 9)

**UI hint**: yes

### Phase 3: Trust-Model Hardening — Diversity-Weighted Trust

**Goal**: As a person reading the feed during an emergency, I want to see how many different nearby people confirmed or disputed each report, and whether it is still current and its reporter reliable, so that a few accounts cannot make a weak report look well corroborated.
**Mode:** mvp
**Depends on**: Phase 2
**Requirements**: TRUST-05, TRUST-07
**Success Criteria** (what must be TRUE):

  1. The feed displays "confirmed by N nearby" computed from the count of distinct confirming geohash cells/sessions — using a deliberately chosen, documented geohash precision — not the raw number of votes cast.
  2. A report displays two distinct trust signals side by side: a fast-decaying "is this still current" confidence score and a slow-decaying "is this source reliable" score.

**Plans**: 31/31 plans executed (verified 9 of 9, the owner's hands-on checks 11 of 11, completed 2026-10-13)
**UI hint**: yes

Plans:
**Wave 1**

- [x] 03-01-PLAN.md: A vote cast from more than 1 km from the report is refused by `CastVote` before anything is written, for all four... (wave 1)
- [x] 03-02-PLAN.md: Geohash precision 7 is a tested, documented choice: a seeded witness simulation bounds the distinct cells a 300 m... (wave 1)
- [x] 03-03-PLAN.md: Every judged outcome and every reporter rating is decided by pure functions: the classifier reuses `Resolve` with... (wave 1)

**Wave 2** *(blocked on Wave 1 completion)*

- [x] 03-04-PLAN.md: A voter more than 1 km away gets HTTP 403 with field `location` and the fixed too far sentence, and the browser... (wave 2)
- [x] 03-05-PLAN.md: One server built `Trust` object carries the distinct confirming and disputing place counts N and M, their capped... (wave 2)
- [x] 03-06-PLAN.md: The latest expired reports of a batch of reporter accounts are read in one bounded, index backed query keyed by the... (wave 2)

**Wave 3** *(blocked on Wave 2 completion)*

- [x] 03-07-PLAN.md: `GET /api/reports` and every vote response carry the same `trust` object with both counters and their sentences, the... (wave 3)
- [x] 03-08-PLAN.md: Every trust object carries the still current band, a 0 to 100 score that stays null until 2 distinct places have... (wave 3)
- [x] 03-09-PLAN.md: One vote control builder serves the feed row, the popup and the Activity page: icon and label spans on every vote... (wave 3)

**Wave 4** *(blocked on Wave 3 completion)*

- [x] 03-10-PLAN.md: A reporter's rating is composed from their bounded history rows and current votes into the reporter signal (tag,... (wave 4)
- [x] 03-11-PLAN.md: Vote buttons share one outlined style on all three surfaces with 20px glyphs, an inverted pressed fill, a destructive... (wave 4)

**Wave 5** *(blocked on Wave 4 completion)*

- [x] 03-12-PLAN.md: Every read path loads the reporter history once per request, so the feed, the vote response and the Activity page... (wave 5)
- [x] 03-13-PLAN.md: A reader sees the trust block on every feed row and map popup: two counters always shown, the still current word and... (wave 5)

**Wave 6** *(blocked on Wave 5 completion)*

- [x] 03-14-PLAN.md: The feed and every vote response expose the still current and reporter signals in the pinned wire shape, equal... (wave 6)
- [x] 03-15-PLAN.md: A reporter sees the same trust block on each of their own reports on the Activity page, rendered from the server's... (wave 6)
- [x] 03-16-PLAN.md: Every feed row and Activity row names its severity in a visible rounded label read before the title, read only labels... (wave 6)
- [x] 03-18-PLAN.md: Once the viewer's location is known, Confirm, Dispute and Mark resolved on a report farther than the server's radius... (wave 6)

**Wave 7** *(blocked on Wave 6 completion)*

- [x] 03-17-PLAN.md: Opening a pin shows one neutral popup card, built once and updated in place on every poll, with the close button... (wave 7)

**Wave 8** *(blocked on Wave 7 completion)*

- [x] 03-19-PLAN.md: A keyboard or screen reader user can open a pin with Enter or Space, land in a named popup dialog, close the panel... (wave 8)

**Wave 9** *(blocked on Wave 8 completion)*

- [x] 03-20-PLAN.md: The trust model is documented end to end, the earlier UI contracts point at this one, regenerated code matches its... (wave 9)

**Wave 10** *(gap closure)*

- [x] 03-25-PLAN.md: After Mark resolved from the map popup at default motion focus lands on the map container, the earlier too far refusal line clears with the hint, and V-42 step 8(f) says a tap refreshes the fix silently (gap closure, wave 10)

**Wave 11** *(gap closure)*

- [x] 03-26-PLAN.md: A feed row opens its map popup once so focus stays on the popup card and Escape returns it to the row, and a poll that removes the report whose popup holds focus moves focus to a row or the map, never the page body (gap closure, wave 11)

**Wave 12** *(gap closure)*

- [x] 03-27-PLAN.md: Small fixes bundle: a mouse close of a pin opened popup returns focus to the marker in WebKit too, an unknown category shows Other instead of raw text, NaN lat, lon and radius_km are a 400 field error, a vote without coordinates is a 400 unless it is the reporter's own resolve or reopen, and three files are gofmt clean (gap closure, wave 12)

**Wave 13** *(gap closure)*

- [x] 03-21-PLAN.md: The Phase 3 UI contract records the trust block redesign as explicit amendments A75 to A84: reporter words beside the state label, no underline anywhere, a hover fill, a chevron cue, label to words and heading to title spacing, wording unchanged (gap closure, wave 13)

**Wave 14** *(gap closure)*

- [x] 03-22-PLAN.md: The trust toggle underlines nothing: a hover fill, the existing press fill, a chevron that says the block opens, and a wrapping face that never splits a count from its word (gap closure, wave 14)

**Wave 15** *(gap closure)*

- [x] 03-23-PLAN.md: The reporter words sit as plain text beside the state label on the feed row, the map popup and the Activity page, 8px from the label, with 16px (popup) or 8px (rows) between the heading and the title (gap closure, wave 15)

**Wave 16** *(gap closure)*

- [x] 03-24-PLAN.md: The trust model document says where the two signals sit after the redesign (gap closure, wave 16)

**Wave 17** *(gap closure)*

- [x] 03-28-PLAN.md: The trust panel uses the shorter wording from sketch 003 (the caveat once, no people in, shorter still current and reporter lines), and every test, document, swagger example and Phase 4 anchor that quotes the old sentences follows it (gap closure, wave 17)

**Wave 18** *(gap closure)*

- [x] 03-29-PLAN.md: The time based still current labels say what they describe (Report up to date, Report getting old, Report needs re-confirming), and every test, document, swagger example and Phase 4 text that quotes the old words follows (gap closure, wave 18)

**Wave 19** *(gap closure)*

- [x] 03-30-PLAN.md: The panel sentences say people at different spots and never places, shorter, with no caveat, and every line that was filled stays filled (gap closure, wave 19)

**Wave 20** *(gap closure)*

- [x] 03-31-PLAN.md: The owner's chosen tick mark card: a facts list on the trust object, an always open card on the map popup and the same tick rows in the feed and Activity row panels, with the distance for the reader's own position and a fade line (gap closure, wave 20)

### Phase 03.1: Report history views (INSERTED)

**Goal:** A reader can switch the list and the map between Active, Disputed and Past reports with one tab strip, so resolved and expired reports stay visible as clearly labelled history instead of vanishing, and can check another area or narrow the list by category. The report rows in the list get smaller, and a mistaken Mark resolved can be taken back. Raised by the owner on 2026-10-03 while looking at the main screen, which today offers only the live list and a "Show disputed reports" checkbox, and reshaped by the owner's answers of 2026-10-13 and 2026-10-14 (see 03.1-CONTEXT.md). Inserted right after Phase 3 because it consumes Phase 3's outcome labels and trust object, not because it is urgent.
**Requirements**: HIST-01, HIST-02, HIST-03, HIST-04, HIST-05, HIST-06, HIST-08, HIST-09
**Depends on:** Phase 3, Phase 7
**UI hint**: yes
**Success Criteria** (what must be TRUE):

  1. The list has one tab strip (Active, Disputed, Past) at its top, on the laptop and on the phone, in place of the disputed checkbox. The map shows the same set as the list, and Active is the default.
  2. The three tabs are a disjoint partition: Active (Live and Provisional), Disputed (Hidden) and Past (closed by people or expired, in the last 7 days, shown as a Resolved group and an Expired group). A report closed and then expired stays in Resolved, and a hidden report that expires moves to Past. Resolved rows say who closed them (the reporter alone or independent confirmers) and show the Phase 3 counters, so self-resolving cannot hide a dispute. Expired rows carry an outcome label, with a neutral "Expired" for critical and rescue-needed reports that expire unconfirmed. Voting stays in Active and Disputed, so a Hidden report can still be confirmed back, and is off in Past, except for the take back and the reopen in criterion 7.
  3. When no active reports exist, the panel says what happened recently using real counts only, and links to the Past tab.
  4. A reader can search for a place on the main map and see reports for that area, and can narrow the list by category with chips that hide nothing unless tapped. A severity filter is built only if the owner asks.
  5. Every view takes its states from the single visibility resolver, and no history view ever changes an Active count.
  6. Report rows are compact on every screen size: the laptop list uses the phone card, so at least five rows fit on an 800px tall screen, and Confirm, Dispute and Mark resolved are in the opened report, not on the row.
  7. A person who marked a report resolved by mistake can take that mark back from the opened report, at most twice per report, and the poster's Reopen counts against the same limit. A short Undo follows the Yes. A faded report cannot be changed, and a take back never changes anyone's reporter rating.
  8. A finished Rescue report shows its spot at about 1 km accuracy, labelled "Approximate location", and no description text. A live Rescue report, and finished Flood, Shelter and Power reports, stay exact.
  9. Every criterion above holds at phone width (320, 360 and 390 px) as well as on the laptop.

**Scope notes** (starting points for discuss-phase, not decisions):

  1. The tab strip sits at the top of the list, where the checkbox is now, on every screen size, and the phone bottom bar stays Feed and Activity. The `show_disputed` flag becomes a single `view` setting, and the map follows the list.
  2. New read queries sit beside the pinned `NearbyReports` query, which must not change. Outcome labels reuse Phase 3's outcome rules, so history cannot disagree with the reporter rating.
  3. "Check another area" reuses Phase 7's address search on the main map. The category filter is chips that hide nothing unless tapped, separate from Phase 6's volunteer triage view.
  4. Care points: finished rescue-needed reports show a coarse location (about 1 km, labelled Approximate location) and no description text, past reports are never mixed into Active or its counts, keep the window short (7 days), and show no invented numbers.
  5. D-12 amendment to record in discuss-phase: Retracted reports now appear in the Resolved group of the Past tab (never in Active or its counts), where D-12 had them leave the live feed and map entirely. Finished rescue-needed rows are coarsened server side before they leave the API.
  6. One panel state model: this phase owns the list panel's state (view, tab and filters kept in the URL) so Phases 3.2, 5 and 9 plug their tabs and filters into it, and deep links such as /?view=resolved&report=ID work. The default tab is called Nearby once other tabs exist. Phase 3's outcome classifier must be exposed as a reusable pure function that can return the neutral outcome. HIST-05 reuses Phase 7's geocoder, which has a process-wide limit of 1 Nominatim request per second, so reader searches need their own budget (or a cache) so they cannot starve reporters' address search.
  7. Only the report rows change size. The rest of the page is not redesigned here (backlog 999.10 holds the page wide design pass), and My votes and the six tab Activity page already exist (quick task 261013-wm5). The take back of a mistaken Mark resolved must not travel through the `reopen` vote value, see 03.1-CONTEXT.md "Conflicts and risks".

**Plans**: 16/16 plans complete

Plans:
**Wave 1**

- [x] 03.1-01-PLAN.md: Pure history functions: ViewOf, ClosureOf, the history words and the finished Rescue coarsening
- [x] 03.1-02-PLAN.md: The take back in the voting service: the neutral value, the limit of two, the undo count query
- [x] 03.1-03-PLAN.md: The reader place search lane on the geocoder: no waiting, a cache, a per account budget
- [x] 03.1-04-PLAN.md: History store queries: expired in the window, open in the area, one report by id
- [x] 03.1-05-PLAN.md: The tab strip, the view state in the store and the address, the list pane markup

**Wave 2** *(blocked on Wave 1 completion)*

- [x] 03.1-06-PLAN.md: The history service: the Past page, recent counts, report links, viewer fields on every read
- [x] 03.1-07-PLAN.md: The Activity page: Reopen follows the limit, voted finished Rescue cards are coarsened
- [x] 03.1-08-PLAN.md: The take back route, the place search route and the one geocoder client
- [x] 03.1-09-PLAN.md: Compact report rows (size A) on every width, no control in a row

**Wave 3** *(blocked on Wave 2 completion)*

- [x] 03.1-10-PLAN.md: GET /api/reports view, category and report parameters, the leak tests, the swagger freeze
- [x] 03.1-11-PLAN.md: Map tools: the place search box, category chips, the place and filter lines

**Wave 4** *(blocked on Wave 3 completion)*

- [x] 03.1-12-PLAN.md: Past tab cards, the recent counts empty state, report links on screen
- [x] 03.1-13-PLAN.md: The map follows the tab: finished pins, the label, the finished popup, the approximate zoom
- [x] 03.1-14-PLAN.md: The take back in the opened report and the short Undo after Yes, mark resolved
- [x] 03.1-15-PLAN.md: TRUST-MODEL.md and the handoff file for Phases 3.2, 4, 5, 8 and 9

**Wave 5** *(blocked on Wave 4 completion)*

- [x] 03.1-16-PLAN.md: The final gate: full suite, generated code, dashes, images, contrast

### Phase 03.4: App layout (INSERTED)

**Goal:** Rebuild where everything lives and how every screen looks, on the phone and the laptop, from the owner's approved clickable mockup (sketch 007, approved 2026-10-16), so the phone and the laptop offer exactly the same features, nothing is repeated, hidden off the edge or covered, and reporting from a phone is the quickest path. Promotes backlog 999.10. **Runs before Phase 3.2, and the Phase 3.1 and Phase 4 hands-on tests wait until it is built so they are walked once on the new layout (owner, 2026-10-16)** (it reworks parts of both, and 3.2 builds its bell, Updates and Settings rows into this layout); the number is out of order on purpose.
**Requirements**: LAYOUT-01, LAYOUT-02, LAYOUT-03, LAYOUT-04, LAYOUT-05, LAYOUT-06, LAYOUT-07, LAYOUT-08, LAYOUT-09
**Depends on:** Phase 3.1, Phase 4
**UI hint**: yes (the design contract is sketch 007 plus `03.4-CONTEXT.md`)
**Success Criteria** (what must be TRUE):

  1. Three main places on both sizes, Nearby, Official alerts and My activity: a phone bottom bar with a fourth Report item, a laptop top bar with Post a report, search, the bell, the light and dark button and a person menu (My profile, Settings, Log out). The phone has a search row with the bell and the Settings gear, and no light and dark button.
     (Amended 2026-10-16 by Phase 3.4, owner decision, see 03.4-CONTEXT D-26: My profile in the person menu arrives with Phase 9, because profiles are Phase 9; until then the menu holds Settings and Log out.)

  2. Nearby has one Show menu (All, Confirmed, Disputed, plus the Reliable tick from 3.2); disputed reports sit labelled at the bottom of All without changing the resolver; on the phone the list is a sheet over the map (short, half, full; scrolling up grows it); tapping a report shows its pin and tapping a pin shows its report, on both sizes.
  3. My activity holds Updates, Posted by you, You confirmed, You disputed and Ended nearby (3.1's Past content): on the phone a short list whose rows open their own screens with Back; on the laptop the parts stacked with aligned columns; every feature of today's Activity page kept.
  4. Post a report opens full screen on the phone and as a two pane window on the laptop (map left, form right), closes with the X only, shows a chosen severity by its own soft colour, and shows a "Call 112 first" box only for Critical (Rescue needed was retired for new reports on 2026-10-16 and Traffic took its tile, owner decision).
  5. One Settings page (gear on the phone, person menu on the laptop) with About you, Phone notifications, People and reports, About Pinalert (Disclaimer, Policy, Low data view) and Account sections, each row appearing only when its feature exists.
  6. After the first sign in, a five step flow: Welcome, Disclaimer and policy read and agreed (Disagree points to the Demo), Your location, About you, Alerts (the last step arrives with 3.3).
     (Amended 2026-10-16 by Phase 3.4, owner decision, see 03.4-CONTEXT D-27 and the orchestrator's sequencing decision 5: four steps render in 3.4, the Alerts step arrives with Phase 3.3, and the Disagree message reads "You need to agree to use Pinalert." until Phase 5 adds the sentence about the Demo.)

  7. The laptop shows the unofficial notice strip on the Nearby and Post a report pages only (owner, 2026-10-16, see 03.4-CONTEXT D-29); the phone does not (owner decision, departs from ROBUST-08, see 03.4-CONTEXT D-30); Disclaimer and Policy open in one reader.
  8. The owner's rules hold on every screen: same features on both sizes, one way to close, nothing repeated, nothing off screen, chosen items never outlined in black, no faded text, laptop pages full width.

**Scope notes** (decisions are in `03.4-CONTEXT.md`; two small owner questions are open there, O-1 and O-2):

  1. Reworks built code: Phase 3.1's tab strip, Past tab and phone bottom bar; Phase 4's disclaimer bar on every page and account menu; quick tasks 261013-lrw and 261013-wm5. Contract tests that pin them get a dated amendment note naming the owner decision.
  2. Builds places and empty states only; the bell and Updates (3.2), phone notifications (3.3), Official alerts content and the Demo button (5) and profiles (9) fill them later. This phase also stores the name, the home area and the What is happening pick (03.4-CONTEXT D-24b, 2026-10-16), which 3.3 then uses.
     (Amended 2026-10-16 by Phase 3.4, owner decision, see 03.4-CONTEXT O-1, O-2 and D-24b: O-1 and O-2 were answered on 2026-10-16, so no owner question is open before planning. O-1: the strip is laptop only, on Nearby and Post a report, and the "Not confirmed yet" line under Post report is built on neither size. O-2: the chosen category tile is the soft grey fill with no dark border. The What is happening picks are placed and stored in 3.4 and used in 3.3. Two small owner questions are still pending and are not decided here: whether Earthquake should be a tile in Post a report, and whether a confirmed Critical report belongs in Show: Confirmed.)

**Plans:** 44/44 plans complete (plan 38 was stopped in favour of plan 39 and never built; the owner closed the phase on 2026-10-22: "we can close it")

Plans:
**Wave 1**

- [x] 03.4-01-PLAN.md: Migration 00008 (consent, first run, name, home area cell, reports.happening), the account service, the three /api/me routes and the onboarding redirect behind a switch
- [x] 03.4-03-PLAN.md: New tokens and icons, one list of places drawn into the phone bottom bar and the laptop top bar, Report and Post a report replace the floating button

**Wave 2** *(blocked on Wave 1 completion)*

- [x] 03.4-02-PLAN.md: The all view, the server authored Confirmed field with a truth table over every resolver step, happening on a new report (Critical only)
- [x] 03.4-04-PLAN.md: The person menu (Settings, Log out), the bell with an empty list, the Official alerts page with an honest empty state, the Settings page shell

**Wave 3** *(blocked on Wave 2 completion)*

- [x] 03.4-05-PLAN.md: The laptop strip on Nearby only, the old bar removed, the light and dark button in the laptop top bar, the Phase 4 SC7 note in the bar tests
- [x] 03.4-06-PLAN.md: Settings About you: Name and Home area with their edit windows

**Wave 4** *(blocked on Wave 3 completion)*

- [x] 03.4-07-PLAN.md: My activity: five parts, the phone list and part screens, the laptop stack with columns, old links still work
- [x] 03.4-08-PLAN.md: One reader for Disclaimer and Policy, full width standalone pages, the terms version

**Wave 5** *(blocked on Wave 4 completion)*

- [x] 03.4-09-PLAN.md: Post a report: phone sheet and laptop two pane window, X only, eight tiles from one constant, severity boxes, queued items reopen cleanly
- [x] 03.4-10-PLAN.md: The first-time flow at /welcome (Welcome, Disclaimer and policy, Your location, About you) and the gate switched on

**Wave 6** *(blocked on Wave 5 completion)*

- [x] 03.4-11-PLAN.md: The list head and Show menu, the disputed group, the Traffic chip, Past retired from Nearby
- [x] 03.4-12-PLAN.md: The Call 112 box and the What is happening picks for Critical

**Wave 7** *(blocked on Wave 6 completion)*

- [x] 03.4-13-PLAN.md: The phone list sheet over the map, the map resize, the chosen row and pin, the grey disputed pin
- [x] 03.4-14-PLAN.md: Ended nearby from the position kept in the browser, finished report links land on their row

**Wave 8** *(blocked on Wave 7 completion)*

- [x] 03.4-15-PLAN.md: Search a place in the Nearby top bar, the chosen chip soft fill, phone notices inside the sheet
- [x] 03.4-19-PLAN.md: Gap closure: the take back of a mistaken Mark resolved on Ended nearby rows (03.1 D-22, 03.4 D-21), found after plan 14

**Wave 9** *(blocked on Wave 8 completion)*

- [x] 03.4-16-PLAN.md: Rule guards, the three mockup overrides as tests, the dated notes (docs closing plan), full gate
- [x] 03.4-20-PLAN.md: Gap closure: the laptop Nearby two columns (420px list on the left, map on the right, only the cards scroll) and the pin to row scroll on the laptop (UI-SPEC 2a, D-17), found after plan 13

**Wave 10** *(blocked on Wave 9 completion)*

- [x] 03.4-17-PLAN.md: Browser check harness updated for the new layout (outside the repo, backed up first)

**Wave 11** *(blocked on Wave 10 completion)*

- [x] 03.4-18-PLAN.md: Harness layout walk in Chromium and WebKit at 320, 360, 390 and 1280, light and dark
- [x] 03.4-21-PLAN.md: Gap closure: laptop Nearby 2px taller than the window, the ResizeObserver loop error at large text, My activity labels breaking inside a word at 320px (plan 17 findings 1, 4 and 5)
- [x] 03.4-22-PLAN.md: Gap closure: at large text the phone My activity card drops the distance under What happened, so the label breaks between words (plan 17 finding 5, which plan 21 could not fix inside its file list)
- [x] 03.4-23-PLAN.md: Gap closure: a mouse wheel or trackpad over the phone layout's list sheet grows it to Full first and shrinks it at the top of the list, as the mockup and UI-SPEC 2b say (plan 18 finding T18.6d2)

**Wave 12** *(code review fixes, after Wave 11)*

- [x] 03.4-24-PLAN.md: Code review part 1: names refuse invisible and format characters, the profile save is all or nothing, the home area comment is true
- [x] 03.4-25-PLAN.md: Code review part 2: finished report links work without a saved position, the kept position is per account, reader Tab order, Settings late saves, menus and focus
- [x] 03.4-26-PLAN.md: Code review part 3: forced colours glyphs and chosen cue, clipped focus rings, the Nearby h1, one banner, legal text contrast, the strip link touch target

**Wave 13** *(skeptic follow up, after Wave 12)*

- [x] 03.4-27-PLAN.md: Skeptic follow up: names with Indic and Persian joiners save, every kept position has an owner, a reopened Settings window shows the saved value

**Waves 14 to 17** *(owner viewing session, 2026-10-17 and 18)*

- [x] 03.4-28-PLAN.md: The owner's Disclaimer and Policy text, step 3 as three cards, home area suggestions while typing (areas only), step 3 fills in the area
- [x] 03.4-29-PLAN.md: Visual audit fixes (spacing, contrast, sizes, overlaps), Earthquake as the ninth tile, the How serious check mark
- [x] 03.4-30-PLAN.md: Move back and forth between the first time steps (Back, the step list, browser back)
- [x] 03.4-31-PLAN.md: A clear look for the Disclaimer and Policy, the numbers card, the Disagree box, step 3 wording
- [x] 03.4-32-PLAN.md: Keep a neighbourhood the map data lacks as the home area, placed in the right town

**Waves 18 to 24** *(owner's second test pass, 2026-10-18 to 21)*

- [x] 03.4-33-PLAN.md: Step 3 is only Allow location or Not now; the place is typed once in step 4; the map starts at the home area when location is off
- [x] 03.4-34-PLAN.md: The home area search finds neighbourhoods the map data lacks, with or without a comma, and by PIN code
- [x] 03.4-35-PLAN.md: A typed neighbourhood survives a slow or failing Photon, with no wrong Not found line
- [x] 03.4-36-PLAN.md: Location is asked once per account in a browser, then the kept fix is reused; Back to my location asks again
- [x] 03.4-37-PLAN.md: The phone list sheet steps aside for an opened report
- 03.4-38-PLAN.md: Stopped on 2026-10-19 in favour of plan 39 and never built
- [x] 03.4-39-PLAN.md: The locked sketch 008 report view now (phone full screen, laptop beside the map) without the Phase 8 parts, and a tidy phone top row
- [x] 03.4-40-PLAN.md: The phone top controls float over the map, no white band
- [x] 03.4-41-PLAN.md: A report address opens the phone report view on a fresh page load (a load order race in app.js)

**Waves 25 and 26** *(owner's second test pass, 2026-10-21 and 22)*

- [x] 03.4-42-PLAN.md: No underlined links or actions anywhere; Confirm and Dispute look the same until one is pressed
- [x] 03.4-43-PLAN.md: Settings as a grouped list, with Log out on the laptop too
- [x] 03.4-44-PLAN.md: The Low data view in clear blocks, Back and Reload in a top row
- [x] 03.4-45-PLAN.md: The Low data view uses the whole laptop screen, a filled Report an emergency button, Flag as a calm last row

**Fixes outside the numbered plans** *(the owner's last looks, 2026-10-21 and 22; each gated on a fresh database, see 03.4-VERIFICATION.md)*

- [x] c6d47af: the Show menu mount asks for the list again when it changes the read after a request has left
- [x] 66a194a, 7eb5a67: the Low data view's laptop top bar (Back and Reload left, Report an emergency right at the phone button's size), denser phone cards with Flag in the corner, the app's anticlockwise Reload glyph
- [x] ec54c04, 36e0054: the laptop Settings on the full width grid of sketch 008 with bordered boxes; the line under each section heading on the laptop only
- [x] ee26d75, 98d22f5, 34b8fae: Log out asks first in a small box that only Cancel or Log out answer, with no button chosen when it opens

### Phase 03.2: In-app updates and trusted-reporter alerts (INSERTED)

**Goal:** A signed-in person is told inside the app when something changes on a report they care about, and can ask to hear when a Reliable reporter posts nearby, so they know the current situation without reopening the app and hunting for it. Raised by the owner on 2026-10-03, and earlier in Phase 1.1 as "notify a reporter when someone confirms or disputes their report". Inserted right after Phase 3 because the updates are worded from Phase 3's trust object and the alerts use Phase 3's public reliability tag.
**Requirements**: NOTIF-01, NOTIF-02, NOTIF-03, NOTIF-04, NOTIF-05
**Depends on:** Phase 3, Phase 3.1, Phase 3.4 (added 2026-10-16: 3.2 builds its bell, Updates and Settings rows into the 3.4 layout)
**UI hint**: yes
**Success Criteria** (what must be TRUE):

  1. A bell at the top right on the phone and beside the person menu on the laptop (owner decision 2026-10-16) shows an unread count that rides on the existing 30 second refresh, and opens a short list of the latest 10 updates with See all updates, which opens My activity, Updates; tapping an update opens that report in the view it now belongs to (a deep link such as /?report=ID that opens the report on Nearby, or under My activity, Ended nearby once it has ended; amended 2026-10-16 for the Phase 3.4 layout).
  2. A user follows a report automatically when they posted it or voted on it, and can mute any report.
  3. Updates about a followed report are sent for state changes only (the report reaches Live, is hidden by disputes, is resolved, or is within 1 hour of expiring), at most one per report per hour, in anonymous wording built from the same server trust object as the popup, never naming a voter, an account or a location. Every decision calls the single visibility resolver.
  4. A reader can filter the feed to Reliable reporters only (critical reports always stay visible, as do Rescue needed reports stored before that category was retired for new reports on 2026-10-16), and can opt in to an update when a Reliable reporter posts within the distance chosen in Settings (1, 2, 5 or 10 km) from the person's home area. The note comes as soon as the report is posted, critical or not, while it shows in the feed (Live or Provisional, never Hidden or Withheld), marked "Not confirmed yet" until people nearby confirm it, and the same note then reads as confirmed (owner amendment 2026-10-18, top of 03.2-CONTEXT.md; this replaces "non-critical reports notify only once they are Live").

**Scope notes** (starting points for discuss-phase, not decisions):

  1. Comment events plug in when Phase 8 ships (commenting will make the user follow the report). Email digests are separate later work (see the backlog); Web Push is Phase 3.3, which turns these updates into phone notifications.
  2. Care points: notification volume can be used to harass a reporter (dispute spam), so batch and cap per recipient. A notification must never show more than the feed does: report changes still wait for Live, and the Reliable reporter note comes at posting only because Provisional reports already show in the feed, dimmed and labelled "Not confirmed yet" (owner amendment 2026-10-18). The Reliable tag now grants reach and is farmable (Phase 3 D-03 prices gaming at extra verified accounts plus a claimed location), so cap how many alerts one reporter can trigger per recipient per hour, and treat burst detection (TRUSTX-03) as a dependency before the alert rule is widened beyond the in-app bell.
  3. Anchors and clocks: the server stores no user location except the home area the person chooses (a town or area, never a street, never taken from GPS silently; owner decision 2026-10-16, 03.2-CONTEXT D-20), and the Reliable reporter alert distance is measured from that home area (How far from my home area in Settings: 1, 2, 5 or 10 km); in this phase alerts arrive only while the app is open. The host sleeps, so time based events ("within 1 hour of expiring") are evaluated lazily on the bell refresh, not by a scheduler. Events come from the append-only vote log and report timestamps, so nothing latches (Phase 2 D-08).
  4. Data: an updates table with read state, a mutes table, and hourly cap bookkeeping. Implicit followers are derived from existing tables (the reporter through sessions, voters through votes). On a small deployment most reporters show New reporter (D-13), so the Reliable-only filter and alerts may run on an empty set until Phase 5's demo accounts exist. If the phase runs long, split NOTIF-04 and NOTIF-05 into a later phase.
  5. Settings live on a Settings page of their own, opened from the gear on the phone and from Settings in the laptop person menu (owner decision 2026-10-16, 03.4 D-25), not in the account menu: in-app always on, email and push optional later. The Reliable-reporter alerts use the public tag only and expose no identity. Phase 3 D-14 keeps the tag display only inside Phase 3; here the filter and the alert rule are opt-in user choices and must never hide or reorder a report by default.

**Plans:** 17 plans in 7 waves (planned 2026-10-18; plan check passed), plus gap fixes 18 and 19 after verification. Built 2026-10-19 to 2026-10-21 on a side branch while Phase 3.4 was open, merged to main 2026-10-22 after 3.4 closed (908c84d). VERIFICATION is human_needed: the owner's visual check comes after the Phase 3.1 and 4 hands-on tests.

Plans:
**Wave 1**

- [x] 03.2-01-PLAN.md: Storage: migration 00009 with every table and column, the queries, sqlc and store tests
- [x] 03.2-02-PLAN.md: The decision core (TDD): DecideUpdate, MayNotifyAboutReport with a kind, the update words

**Wave 2** *(blocked on Wave 1 completion)*

- [x] 03.2-03-PLAN.md: UpdatesService: Refresh, List and MarkRead
- [x] 03.2-04-PLAN.md: MuteService
- [x] 03.2-05-PLAN.md: viewer_follows and viewer_muted on the feed
- [x] 03.2-06-PLAN.md: Session revocation and the sign in rotation for Log out of all devices

**Wave 3** *(blocked on Wave 2 completion)*

- [x] 03.2-07-PLAN.md: HTTP for updates, mutes and the muted list; My activity Updates data; the Settings muted count

**Wave 4** *(blocked on Wave 3 completion)*

- [x] 03.2-08-PLAN.md: The bell count and list, updates.js, updates.css and the Updates part
- [x] 03.2-09-PLAN.md: Delete my account on the server (default Option A, pending owner confirmation)
- [x] 03.2-10-PLAN.md: kept_by_reliable_filter on the server and the Reliable reporter test seed

**Wave 5** *(blocked on Wave 4 completion)*

- [x] 03.2-11-PLAN.md: The Mute control in the opened report
- [x] 03.2-16-PLAN.md: The Log out of all devices route and the sign in status line

**Wave 6** *(blocked on Wave 5 completion)*

- [x] 03.2-12-PLAN.md: Settings: People and reports, and the Account rows and windows
- [x] 03.2-13-PLAN.md: Reliable reporter alerts on the server: the alert step, alert settings and PATCH /api/me/alerts
- [x] 03.2-14-PLAN.md: The Only Reliable reporters tick in the Show menu

**Wave 7** *(blocked on Wave 6 completion)*

- [x] 03.2-15-PLAN.md: Settings Notifications rows
- [x] 03.2-17-PLAN.md: Reliable reporter alert end to end test and the trust model note

**Gap fixes** *(after verification, 2026-10-21)*

- [x] 03.2-18: Signing in from a logged out browser always gets a fresh session, so a copied cookie stays dead (verification W1)
- [x] 03.2-19: The Reliable reporter note counts toward the one update per report per hour (verification W3)

### Phase 03.3: Installable app and phone alerts (INSERTED)

**Goal:** A person near an emergency is told on their phone, even with the site closed, so they do not have to be looking at the website to know. The site becomes an installable web app (home screen icon, opens like an app), and an installed phone can be notified for five kinds (owner decision 2026-10-16): critical reports near the person's home area (a town or area the person chose), on by default; severe official alerts for the area, on by default and switched on by Phase 5; and, off by default, changes to reports the person posted or voted on, a Reliable reporter posting near them, and someone they follow posting. Raised by the owner on 2026-10-15 ("people will not be opening these websites, they should know the situation is going on"). Chosen over a native app (a second codebase, store fees, review delays) and over paid SMS or WhatsApp (outside the free only budget). Promotes backlog 999.3 and builds PWA-03, with PWA-06's part for Phase 3.2 updates.
**Requirements**: PWA-03, PWA-06 (the Phase 3.2 updates part; official alerts stay with Phase 5)
**Depends on:** Phase 3.2 (the updates and the Reliable alert rule it delivers), Phase 3 (the provisional gate and the single visibility resolver)
**UI hint**: yes
**Success Criteria** (what must be TRUE):

  1. The site can be installed to the home screen on Android, laptop and iPhone, opens like an app, and shows a short "Install to get alerts" prompt on iPhone where a notification only works after install.
  2. A signed in person can opt in to phone notifications; "near" means within the distance they choose in Settings (1, 2, 5 or 10 km) of their home area (set in the first-time flow or in Settings, About you; a town or area, never an exact position). Only that home area is stored, and removing it in Settings deletes it (owner decision 2026-10-16, 03.3-CONTEXT D-21).
  3. A phone notification goes out only for the kinds the person has switched on in Settings, Notifications (the section's name since 2026-10-18; its device switch is "On this device") (owner decision 2026-10-16, five kinds): critical reports (Rescue needed retired for new reports, owner decision 2026-10-16) within the chosen distance of the home area (on by default), severe official alerts for the area (on; the push plumbing is this phase's, Phase 5 adds the row and switches it on), changes to reports they posted or voted on (off), a Reliable reporter posting near them (off), and someone they follow posting (off; live with Phase 9's follows). A report notification goes out only after the same visibility resolver that decides the feed says the report may be shown. It never bypasses the provisional gate, is capped per person per hour, and carries no voter, account or exact location.
  4. Tapping a notification opens that report in the view it now belongs to (a /?report=ID style link from Phase 3.1).
  5. The in-app bell from Phase 3.2 keeps working for anyone who has not installed or has refused notifications, and a refused or unsupported device sees a plain message instead of a broken switch.
  6. The app's own Allow or Not now box asks on first sign in (3.4 first-time flow, step 5) before the browser's prompt, and a notification shows the What is happening pick from Post a report (Critical only), an area or landmark name, the distance and "Not confirmed yet" where it applies, never the reporter's own words (03.3-CONTEXT D-09 to D-16).

**Scope notes** (starting points for discuss-phase, not decisions):

  1. This is a privacy change: the site stores a location only as the home area the person chose (optional, shown and editable, saved only on Continue, removable in Settings); phone alerts use it only when phone notifications are on. Say so in plain words.
  2. Web Push needs HTTPS in production, a service worker and VAPID keys (library chosen in the stack notes: webpush-go). The keys are secrets and stay out of the repo.
  3. iOS 16.4 or later delivers push only to a site added to the home screen. Safari has no Background Sync, so the offline report queue stays on the IndexedDB baseline.
  4. Care points: alert volume (cap per person per hour and per report), the farmable Reliable tag (the Reliable reporter kind is off by default; TRUSTX-03 burst detection is still a dependency before that rule reaches push, so the plan either records the gap with per reporter caps or holds the kind, see 03.3-CONTEXT), and a notification must be sent from the same decision the feed uses.
  5. Email digests (999.4) and official alerts by push (Phase 5 content) stay out of this phase.

**Owner decisions (2026-10-18), details in 03.3-CONTEXT "Owner amendments, 2026-10-18":**

  - No buzzes anywhere: every phone notification is silent, no sound and no vibration, the critical one included (iPhone's own settings decide the sound; the site can only ask for silence).
  - The Reliable reporter kind is built, not held: a quiet note at posting, marked "Not confirmed yet" and updated in place once people nearby confirm, on Phase 3.2's single rule (03.2 D-29). This settles scope note 4's hold or build choice.
  - "Someone I follow posts" is not a Settings switch: Phase 9 puts a per person Notify me bell on the followed person's profile.

**Plans:** 22/22 plans executed (15 planned, plus 7 gap closure plans from the owner checks of 2026-10-27 and 2026-10-28; the owner re-tests in the final check session)

Plans:

**Wave 1**

- [x] 03.3-01-PLAN.md: Storage, migration 00011 (push subscriptions, outbox, report area name, the two new switches, home cell index), queries and sqlc
- [x] 03.3-02-PLAN.md: Push transport, endpoint allowlist, guarded client, webpush-go wrapper, VAPID keys from env
- [x] 03.3-03-PLAN.md: Notification kinds, caps and every lock screen word in one Go builder (test first)
- [x] 03.3-04-PLAN.md: Installable app, icon drawn in Go, manifest, service worker, public routes
- [x] 03.3-05-PLAN.md: The shared head block on every page
- [x] 03.3-06-PLAN.md: notify.js (device state, turn on and off) and the Install to get alerts guide
- [x] 03.3-07-PLAN.md: Reverse lookup of a report's area name, never blocking a post

**Wave 2** *(blocked on Wave 1 completion)*

- [x] 03.3-08-PLAN.md: Subscription service and the three routes
- [x] 03.3-09-PLAN.md: Who gets a notification, through the resolver and 3.2's rule, queued in the outbox

**Wave 3** *(blocked on Wave 2 completion)*

- [x] 03.3-10-PLAN.md: Every way of signing out stops this device's or every device's notifications
- [x] 03.3-11-PLAN.md: The send worker and the server wiring
- [x] 03.3-12-PLAN.md: The Critical and Changes switches on the server
- [x] 03.3-13-PLAN.md: Step 5 Alerts of the first-time flow

**Wave 4** *(blocked on Wave 3 completion)*

- [x] 03.3-14-PLAN.md: Settings, Notifications rows (On this device, Critical, Changes)

**Wave 5** *(blocked on Wave 4 completion)*

- [x] 03.3-15-PLAN.md: End to end proof, trust model and push docs, the owner's device checks

**Gap closure** *(owner checks 4, 7 and 8; merged 2026-10-28, review fixes 66f0883f and 966c7b6f)*

- [x] 03.3-16-PLAN.md: A Critical alert is never held by the hourly limit, and Apple endpoints get the first push about a report only
- [x] 03.3-17-PLAN.md: The first page after signing in registers the device again, without Settings
- [x] 03.3-18-PLAN.md: The now disputed phone note goes out only for a report that was confirmed before
- [x] 03.3-19-PLAN.md: The sign up alerts pop-up names the home area, asks for it when missing, and offers Reliable reporter alerts
- [x] 03.3-20-PLAN.md: The Tell you when this report changes? pop-up after the first post or vote
- [x] 03.3-21-PLAN.md: Nearby and Low data render that pop-up while Changes is off
- [x] 03.3-22-PLAN.md: The docs for the four gaps and the full gate

### Phase 4: Robustness — Real-World Resilience

**Goal**: As a person reading or reporting during an emergency, often on a weak phone connection, I want to keep reading, posting and confirming reports when the signal is bad, knowing abusive posts are screened out and that the site says plainly it is unofficial, so that the reporting loop keeps working and I am not misled about what Pinalert is.
**Mode:** mvp
**Depends on**: Phase 1, Phase 2, Phase 3, Phase 3.1
**Requirements**: ROBUST-01, ROBUST-02, ROBUST-03, ROBUST-04, ROBUST-08, ROBUST-09, ROBUST-10
**Success Criteria** (what must be TRUE):

  1. A user on a degraded connection can switch to a low-bandwidth, text-only feed view with no map or photos, and can post a report and confirm or dispute one from it.
  2. A report submitted while offline is queued on-device (IndexedDB) and automatically sent once connectivity returns.
  3. A submitted report's text is automatically screened before publishing: clearly abusive text is rejected with the form kept open, and borderline text posts normally and is listed for moderators. If the check cannot finish, a critical or rescue-needed report stays visible while the check retries, and any other report is held off every feed until the check finishes.
  4. Rapid repeated submissions, votes, vote changes and flags from the same verified account are throttled, with a message that says how long to wait, before a shared IP is penalized, so many legitimate phones behind one carrier-grade NAT IP aren't collectively blocked.
  5. Every page displays a persistent disclaimer that Pinalert is unofficial, not affiliated with any government agency, and not a substitute for calling emergency services.
  6. A moderator (the owner, or anyone on the server list) can open a screen that everyone else gets a plain 404 for, see automatically flagged posts, user flags and posts whose text check has not finished, and Keep or Remove any post; any signed-in reader can flag a post with a reason from a quiet control, and a flag alone never hides a post.
  7. A public Disclaimer page and a public Policy page, readable without logging in, state what Pinalert is not, the emergency numbers, what is screened and kept, and how to complain or ask for removal, and both are linked from the bar on every page.
     (Amended 2026-10-16 by Phase 3.4, owner decision, see 03.4-CONTEXT D-29, D-30 and D-31: SC7 is retired as worded. The bar on every page is replaced by the laptop strip on Nearby and Post a report only, and the phone has no strip. Disclaimer and Policy are reached from the strip's Read the disclaimer link, Settings, About Pinalert, the first-time flow, the login screen and one reader. The Phase 3.1 and Phase 4 hands-on tests are walked once, on the new layout, after Phase 3.4 is built.)

**Plans**: 29/29 plans complete
**UI hint**: yes

### Phase 5: Official Feed & Demo Mode

**Goal**: A first-time visitor lands on a populated, working map immediately, with real official alerts and hazard pins plus a working demo, instead of an empty product.
**Mode:** mvp
**Depends on**: Phase 1, Phase 2, Phase 3, Phase 3.1
**Requirements**: ROBUST-05, ROBUST-06, ROBUST-07, ALERT-01, ALERT-02, ALERT-03, ALERT-04
**Success Criteria** (what must be TRUE):

  1. The map view shows official pins ingested from the GDACS open-data feed alongside crowd reports, and an Alerts view lists the official alerts that cover the reader's district, ingested from NDMA's SACHET feed (IMD, CWC and state authority alerts). Official items are unaffected by crowd confirm/dispute votes.
  2. Official items carry a visibly distinct authority badge, so they're never confused with crowd reports or demo-mode reports, and each shows its issuer, when it was issued and when it expires. Expired alerts disappear.
  3. A banner appears at the top of the list only when a Severe or Extreme official alert covers the reader's area, and the app shows when each official feed was last checked and says plainly when one is unavailable, so a stale alert never looks current.
  4. A first-time visitor sees a seeded past-event timeline populating the feed and map immediately, and can press "simulate a report" to try the confirm/dispute flow themselves.
  5. The sign in page shows a real 3D Earth (NASA satellite pictures) turning slowly behind the sign in card, in place of today's flat spinning picture. The form works before the globe arrives and never moves because of it, the globe stands still under reduce motion, and Low data view or a device that cannot draw it downloads nothing for it and shows no globe.

**Scope notes** (added 2026-10-03 after a feasibility check, starting points for discuss-phase):

  1. SACHET first, GDACS second. Checked 2026-10-03: SACHET's India-wide RSS (`sachet.ndma.gov.in/cap_public_website/rss/rss_india.xml`) answered without a key, declares itself public domain, links each item to a CAP 1.2 message, and carried 99 alerts that day. IMD's own APIs need a key or an allow-listed IP, and SACHET already carries IMD and CWC alerts, so the IMD APIs are not used.
  2. The spike is a gate with three written outputs before planning: (a) the scheduler, because the free host sleeps and cold-starts (a lazy refresh on request with a stored last-checked time, or an external cron calling a protected endpoint), (b) the boundary data: some alerts carry a polygon and some only area names (for example mandals), so name-only alerts need a district and mandal gazetteer, with a fallback for alerts that cannot be placed (list the reader's state-level alerts, never drop them silently, especially Extreme ones), and (c) the GDACS storage decision (the reports table has a required session id and no source column). Also settle the fetch model (does the RSS item carry severity, expiry, issuer and area, or does each alert need its own CAP fetch), CAP Update and Cancel handling, and a fallback lifetime when expires is missing. Alerts can arrive in regional languages with an English headline. Confirm NDMA's terms before wide promotion.
  3. An alert covers an area and a validity window, not a point, so it gets its own table and not the `reports` table. The feed sends no CORS headers, so the Go poller fetches it server side. Point in polygon is done in Go (no PostGIS). The poller must make failure visible through the "last checked" line.
  4. Read only: no confirm or dispute controls, never mixed into crowd counts. The Alerts tab and the banner sit in the list panel beside Nearby. Shading the affected areas on the map comes later.
  5. Optional later: an Open-Meteo rain outlook line (free for non-commercial use, credit required). The "replay the last 24 hours" time slider is in the backlog and would extend this phase's demo.
  6. Demo mode must be decided here: login is required to view anything (Phase 1.1 D-05), so a first-time visitor sees the login screen, not the demo. A likely answer is a separately entered, read-only or sandboxed /demo route exempt from the login gate (an amendment to D-05 plus an update to the pinned exempt-route test), with fixtures kept out of the live tables and exempt from the 1 km and self-vote rules by construction, so seeded rows never leak into real counts or reporter tags. Resend domain verification is a prerequisite of the first public share.

**Owner decisions (2026-10-16):**

  - Demo: a Demo button on the login screen opens a sandboxed practice copy with no login, so nothing touches real reports or ratings. The sample is the 2024 Vijayawada floods along the Budameru, with real place names on the map and made-up reports, each visibly marked Demo, and no real people or real reports.
  - Severe or Extreme official alerts (NDMA SACHET, IMD, CWC) covering the person's home area buzz the phone, on by default with a switch in Settings. The push plumbing comes from Phase 3.3; this phase adds the Settings row and turns the alerts on. (Amended 2026-10-18 by the owner: no buzzes anywhere, so this notification is silent, see 05-CONTEXT D-11.)
  - Official alerts is a main place of the app, built by Phase 3.4 and filled by this phase, in place of the Alerts tab in the list panel that scope note 4 describes.
  - The explainer video comes after the project is finished: Claude designs and renders it (60 to 90 seconds, captions, the app's look, the house rules), the owner approves it, and it goes on YouTube as unlisted, linked next to the Demo button on the login screen and in the README.

**Owner decisions (2026-10-17):**

  - The sign in page globe is built in this phase ("add that task to phase 5"). From the clickable mockup `.planning/sketches/009-login-globe/`: placement A, the globe behind the card ("i like A"), and the realistic Earth, NASA Blue Marble pictures from NASA GIBS ("yes i like the earth"; free, no key, a credit line, no uptime guarantee), drawn by the maplibre-gl 5.24.0 the map page already loads, one turn every 2 minutes with India in the middle at the start. It overrides the Phase 1.1 UI-SPEC's ban on WebGL and CDN libraries on the sign in page (todo `.planning/todos/pending/2026-09-16-real-3d-webgl-globe-on-login-screen.md`). The sketch README's "For the build" list (21 items: load order, Low data, failure paths, reduce motion, credits, the tests that pin today's globe, CSP, Policy wording) is the starting point for planning.
  - Engineering notes, not the owner's words: NASA's tile server forbids browser caching, so the pictures (measured 100 to 250 KB in the first seconds, about 380 KB for a full turn on a laptop) download on every visit; whether our server may keep a copy is checked against NASA's terms at planning (sketch README item 21). Phase 8 later replaces the sign in card (note 6, Create account and Sign in with a password); the globe sits behind whichever card is there, so whichever of 5 and 8 is planned second builds on the other's `login_gate.html.tmpl`.

**Owner decisions (2026-10-17 and 2026-10-18 discuss round), details in `05-CONTEXT.md`:**

  - In the Demo a visitor can do everything on pretend data, including posting a practice report that pretend neighbours confirm within seconds; nothing is saved.
  - The Demo is offered as "Try the demo · Disclaimer · Policy" on the sign in screen and as a button beside Continue on step 1 Welcome of the first-time flow.
  - Only the Demo, Disclaimer, Policy and Phase 8's shared report page open without an account.
  - The official alert banner stays at the top of the Nearby list as one slim still line (level icon, "Cyclone warning · Krishna district", chevron), not over the map.
  - Official alert phone notifications are silent.

**Plans**: 22/22 plans complete (built 2026-10-28 and 29 by pinalert-6d, waves 1 and 2, and pinalert-3b, waves 3 to 10; code review, two fix rounds and two skeptic passes done; verification human_needed, waiting for the owner's checks in 05-VERIFICATION.md)
**UI hint**: yes

Plans:
**Wave 1**

- [x] 05-01-PLAN.md: District and state lookup for any point in India, from embedded LGD boundary data (wave 1)
- [x] 05-02-PLAN.md: The NDMA SACHET reader, RSS list plus each CAP message, normalised and size guarded (wave 1)
- [x] 05-03-PLAN.md: The Demo sandbox, a per visit in memory world running the real report and voting services (wave 1)
- [x] 05-04-PLAN.md: The globe pictures served from memory, and one session skip rule set for sessionless routes (wave 1)

**Wave 2** *(blocked on Wave 1 completion)*

- [x] 05-05-PLAN.md: Official alerts fetched, placed on districts or a state, and stored with honest freshness (wave 2)
- [x] 05-06-PLAN.md: The Vijayawada flood sample and the pretend neighbours voting through the real rules (wave 2)
- [x] 05-07-PLAN.md: The turning Earth behind the sign in card, and Try the demo in the sign in links row (wave 2)

**Wave 3** *(blocked on Wave 2 completion)*

- [x] 05-08-PLAN.md: The gated official alerts API with its freshness states and the D-16 banner rule (wave 3)

**Wave 4** *(blocked on Wave 3 completion)*

- [x] 05-09-PLAN.md: The Official alerts page filled, with every honest state and the details disclosure (wave 4)
- [x] 05-10-PLAN.md: The Demo API for visitors with no account, writing nothing (wave 4)
- [x] 05-11-PLAN.md: Official phone alert storage and queuing, with the D-16 rule and the home area match (wave 4)

**Wave 5** *(blocked on Wave 4 completion)*

- [x] 05-12-PLAN.md: The protected refresh endpoint, the ticker and the GitHub cron (wave 5)
- [x] 05-13-PLAN.md: Demo Nearby: browse, confirm, dispute and the Too far to vote message (wave 5)
- [x] 05-14-PLAN.md: The Severe official alerts switch in Settings and on the step 5 card (wave 5)

**Wave 6** *(blocked on Wave 5 completion)*

- [x] 05-15-PLAN.md: The one line Nearby banner, silent when the feed cannot vouch for it (wave 6)
- [x] 05-16-PLAN.md: The official push worker, silent, and the /alerts tap target (wave 6)
- [x] 05-17-PLAN.md: The practice report climbing to Confirmed as pretend neighbours vote (wave 6)
- [x] 05-18-PLAN.md: The Demo in the first-time flow, beside Continue and in the Disagree box (wave 6)

**Wave 7** *(blocked on Wave 6 completion)*

- [x] 05-19-PLAN.md: The Demo's Official alerts, sample banner and My activity (wave 7)

**Wave 8** *(blocked on Wave 7 completion)*

- [x] 05-20-PLAN.md: End to end proof, docs, Policy credits and the final browser pass (wave 8)

**Wave 9** *(blocked on Wave 8 completion)*

- [x] 05-21-PLAN.md: GDACS on the server: fetch, store, freshness and the pins API (wave 9)

**Wave 10** *(blocked on Wave 9 completion)*

- [x] 05-22-PLAN.md: GDACS pins and their read only card on the map, and the GDACS last checked line (wave 10)

### Phase 6 (REMOVED 2026-10-16): Coordination, Safety, Needs, and Response

**Status:** Removed by the owner on 2026-10-16, before any discussion or planning. The owner: "we can't help them, this app is to inform people." This matches the first-time welcome text approved in Phase 3.4 ("Pinalert cannot send help. It tells you a situation is happening.").

**What happened to its parts:**

  - Dropped: "I'm safe" check-ins and search by name or area (COORD-01, COORD-02; also a name search would show people who never chose to be public), needs and offers (COORD-03), the rescue team triage list (COORD-04), "responding" with an ETA (COORD-05), "contacted at HH:MM" (COORD-06; no phone numbers are stored, so nobody could phone the reporter), and the receipt code (COORD-07; login is required since Phase 1.1, so My activity, Posted by you already shows a report's status).
  - Moved to Phase 8: the shareable card with only a live status link (COORD-08), because the card links to the report's own page.

The number 6 is kept as a gap so Phases 7, 8 and 9 keep their numbers, folders and references.

## Progress

**Execution Order:**
Phases execute in the owner's build order (2026-10-16): 1 → 1.1 → 2 → 3 → 3.1 → 4 → 3.4 → 3.2 → 3.3 → 5 → 7.1 → 8 → 9; the explainer video last (3.1 and 4 are signed off before 3.4 starts, and 3.2 and 3.3 build into the 3.4 layout; Phase 7 shipped early; Phase 6 was removed on 2026-10-16 and its shareable card moved to Phase 8; Phase 9 is the first to cut)

| Phase | Plans Complete | Status | Completed |
|-------|----------------|--------|-----------|
| 1. Foundation — Report & Map | 15/15 | Complete    | 2026-09-10 |
| 1.1 Identity & Login — Mandatory Email Verification | 8/8 | Complete   | 2026-09-12 |
| 2. Trust Mechanic Core — Confirm/Dispute & Visibility | 15/15 | Complete | 2026-10-07 |
| 3. Trust-Model Hardening — Diversity-Weighted Trust | 31/31 | Complete | 2026-10-13 |
| 3.1 Report history views | 16/16 | Complete | 2026-12-07 |
| 3.2 In-app updates and trusted-reporter alerts | 19/19 | Complete | 2026-12-07 |
| 3.3 Installable app and phone alerts | 22/22 | Complete | 2026-12-08 |
| 3.4 App layout | 44/44 | Complete | 2026-10-22 |
| 4. Robustness — Real-World Resilience | 29/29 | Complete | 2026-12-09 |
| 5. Official Feed & Demo Mode | 22/22 | Complete | 2026-12-09 |
| 6. Coordination (removed 2026-10-16, share card moved to Phase 8) | - | Removed | - |
| 7. Address search box for report location | 4/4 | Complete | 2026-09-29 |
| 7.1 Password sign in and usernames | 23/23 | Complete | 2026-12-09 |
| 8. Report page and comments | 20/20 | Complete | 2026-12-09 |
| 9. Followable reporter profiles | 29/29 | Complete | 2026-12-09 |

## Backlog

### Phase 999.1: Address search box for report location (PROMOTED to Phase 7, 2026-09-23)

**Status:** Promoted to Phase 7 after the user called it "one of the most important things" and
asked for it to be planned during Phase 2 UAT round 3 continuation. Kept here rather than deleted
so a reader of the backlog's history sees where it went.

**Goal:** [Captured for future planning] Add a text/address search box for setting a report's
location, using OSM Nominatim geocoding (free, no API key) to jump the map/pin to the typed
address — kept alongside the existing draggable pin for fine-tuning, not replacing it. Surfaced
during Phase 2 UAT re-verification (2026-09-18): the current submission flow is 100% map-interaction
(GPS auto-fill, drag, tap-to-place), with no way to type an address.
**Requirements:** TBD
**Plans:** 0 plans

Plans:

- [x] 04-01-PLAN.md
- [x] 04-02-PLAN.md
- [x] 04-03-PLAN.md
- [x] 04-04-PLAN.md
- [x] 04-05-PLAN.md
- [x] 04-06-PLAN.md
- [x] 04-07-PLAN.md
- [x] 04-08-PLAN.md
- [x] 04-09-PLAN.md
- [x] 04-10-PLAN.md
- [x] 04-11-PLAN.md
- [x] 04-12-PLAN.md
- [x] 04-13-PLAN.md
- [x] 04-14-PLAN.md
- [x] 04-15-PLAN.md
- [x] 04-16-PLAN.md
- [x] 04-17-PLAN.md
- [x] 04-18-PLAN.md
- [x] 04-19-PLAN.md
- [x] 04-20-PLAN.md
- [x] 04-21-PLAN.md
- [x] 04-22-PLAN.md
- [x] 04-23-PLAN.md
- [x] 04-24-PLAN.md
- [x] 04-25-PLAN.md
- [x] 04-26-PLAN.md
- [x] 04-27-PLAN.md
- [x] 04-28-PLAN.md
- [x] 04-29-PLAN.md

- [ ] TBD (promote with /gsd-review-backlog when ready)

### Phase 999.2: "Show disputed reports" as an exclusive filter (RESOLVED, promoted 2026-09-22)

**Status:** Promoted into Phase 2 gap-closure round 2 as plan `02-12-PLAN.md`, after the user raised
the same objection a second time during UAT round 3 (2026-09-21/22). Do not promote again. Kept here
rather than deleted so a reader of the backlog's history sees where it went.

**Goal:** [Captured for future planning] Change "Show disputed reports" from an additive reveal
(adds Hidden reports on top of the normal feed, per D-10) to an exclusive filter that shows ONLY
actually-disputed reports when checked. Surfaced during Phase 2 UAT re-verification (2026-09-18):
user found it confusing that a fresh, zero-vote Provisional report (which is visible in the
default feed regardless of the toggle) also appears when the toggle is checked, since nothing
distinguishes "here because you asked for disputed" from "here anyway." Not a bug — current
behavior matches documented D-10 — but a real UX objection to that design.
**Requirements:** TBD
**Plans:** 0 plans

Plans:

- [ ] TBD (promote with /gsd-review-backlog when ready)

### Phase 999.3: PWA shell and Web Push for updates and official alerts (PROMOTED, 2026-10-16: install and push to Phase 3.3, severe official alert push to Phase 5)

**Note 2026-10-15, updated 2026-10-16:** the install step and phone push moved into Phase 3.3. Pushing Severe or Extreme official alerts no longer stays here: the owner decided it for Phase 5 on 2026-10-16 (on by default with a Settings switch, using the push plumbing from 3.3; see PWA-06). Keep from this entry for 3.3: drop a stored subscription when its endpoint answers 410 Gone. The permission ask right after a person posts was replaced by the owner's ask on first sign in (03.3-CONTEXT D-09, now step 5 of the 3.4 first-time flow, 03.4 D-27).

**Goal:** [Captured for future planning] Make the app installable (service worker, manifest, install to Home Screen) and deliver Phase 3.2's updates and Severe official alerts for the reader's district as Web Push (VAPID keys, `webpush-go`, stored subscriptions that are removed when an endpoint answers 410 Gone). Ask for permission on first sign in (step 5, Alerts, of the Phase 3.4 first-time flow). iPhones only receive web push in an installed app (iOS 16.4 and later), so the install step comes first. Raised by the owner on 2026-10-03; relates to the deferred PWA-03, PWA-04 and PWA-06. Severe or Extreme alerts only. Push text is built from the trust object at send time and links to the live report, so it never carries a count that can go stale.
**Requirements:** PWA-06 (v2)
**Plans:** 0 plans

Plans:

- [ ] TBD (promote with /gsd-review-backlog when ready)

### Phase 999.4: Email digests for updates (BACKLOG)

**Goal:** [Captured for future planning] Opt-in digests of Phase 3.2's updates (for example "3 updates on your reports") sent through Resend. Blocked until a sending domain is DNS verified, because the sandbox sender reaches only the account owner, and the free tier is about 100 sends a day, so batch rather than send one email per event. Magic links already spend that quota, so a digest run must never starve logins. Digest text is built from the trust object at send time and links to the live report. Raised by the owner on 2026-10-03.
**Requirements:** PWA-07 (v2)
**Plans:** 0 plans

Plans:

- [ ] TBD (promote with /gsd-review-backlog when ready)

### Phase 999.5: Replay the last 24 hours (BACKLOG)

**Goal:** [Captured for future planning] A time slider that rebuilds the map as it looked at any past moment. A report's state is a pure function of its votes (Phase 2 D-08) and the vote log keeps every vote with its timestamp, so no new storage is needed. It strengthens Phase 5's demo mode and needs the history queries from Phase 3.1. Raised by the owner's discussion on 2026-10-03.
**Requirements:** HIST-07 (v2)
**Plans:** 0 plans

Plans:

- [ ] TBD (promote with /gsd-review-backlog when ready)

### Phase 999.6: Report form: a tap on the map should move the pin (BACKLOG)

**Goal:** [Captured for future planning] On the report form's small map, a tap anywhere moves the pin in every case. Today the tap handler is only registered when location is off (`showLocationDenied` in `web/static/js/modal.js`), so with location on the pin can only be dragged. Raised by the owner during Phase 2 UAT on 2026-10-06 (finding F1 in `02-UAT.md`). Small, one quick task.
**Requirements:** TBD
**Plans:** 0 plans

Plans:

- [ ] TBD (promote with /gsd-review-backlog when ready)

### Phase 999.7: Address search: look near the reader first and retry with fewer words (DONE as quick task 261016-adr, 2026-10-16)

**Goal:** [Captured for future planning] Phase 7's address search finds nothing for longer addresses (Nominatim needs every word to exist) and ranks results worldwide ("Ring Road" returned five roads in Hanoi). Send `countrycodes=in`, look in a box around the pin first and widen only when empty, then retry once with the leading words dropped and label it a closest match; keep the one request per second policy limit; evaluate Photon if results stay poor. Raised by the owner on 2026-10-06 (finding F2 in `02-UAT.md`, with the evidence). The owner should approve the behaviour first.
**Requirements:** TBD
**Plans:** 0 plans

Plans:

- [ ] TBD (promote with /gsd-review-backlog when ready)

### Phase 999.8: Long dashes in the generated API reference (DONE as quick task 261030-5my, 2026-10-30)

**Goal:** [Captured for future planning] `docs/docs.go`, `docs/swagger.json` and `docs/swagger.yaml` carry long dashes copied from handler comments, and `/swagger` is public. Rewrite the source comments in plain punctuation, run `make swag`, and extend the standing dash test (`web/design_rules_contract_test.go`) to scan the generated docs. Found by the Phase 2 verification review on 2026-10-07 (finding F6). Small, one quick task.
**Requirements:** TBD
**Plans:** 0 plans

Plans:

- [ ] TBD (promote with /gsd-review-backlog when ready)

### Phase 999.9: Location permission prompt on every page reload (BACKLOG)

**Goal:** [Captured for future planning] `centerOnVisitor()` in `web/static/js/map.js` asks the browser for location on every load, and Safari does not remember the answer for plain http test addresses. Options: leave as is, check the Permissions API and start on the fallback centre until the reader taps a locate button, or remember the last known position. Owner decision, not urgent. Raised on 2026-10-06 (finding F4 in `02-UAT.md`).
**Requirements:** TBD
**Plans:** 0 plans

Plans:

- [ ] TBD (promote with /gsd-review-backlog when ready)

### Phase 999.10: App-wide design pass (PROMOTED to Phase 3.4, 2026-10-16)

**Note 2026-10-16:** this owner priority item is covered by sketch 007 (`.planning/sketches/007-app-layout/`, approved 2026-10-16) and Phase 3.4 (`.planning/phases/03.4-app-layout/03.4-CONTEXT.md`); do not promote it again.

**Goal:** [Captured for future planning] Make the whole app look intentionally designed: a radius, shadow and motion token scale, smooth restrained transitions on buttons and surfaces, background and surface elevation, and light and dark polish across every page. Phase 3's UI contract already redesigns the popup card, vote buttons, trust block and Activity rows, so this covers everything else. The owner said on 2026-10-06 "we should concentrate on the designing part of this project too". Where it goes is undecided: recommended right after Phase 3, so the new popup is styled once. Open part of gap `ui-visual-polish` (see `.planning/debug/ui-visual-polish.md` and `02-UAT.md` finding F5). Needs `/gsd-ui-phase` first.
**Requirements:** TBD
**Plans:** 0 plans

Plans:

- [ ] TBD (promote with /gsd-review-backlog when ready)

### Phase 999.11: Report submission accepts missing coordinates as 0,0 (DONE as quick task 261030-5tq, 2026-10-30)

**Goal:** [Captured for future planning] A report posted without a latitude or longitude, or with null for either, is refused with a 400 that names the missing field, the way the vote endpoints already answer "latitude is required." Today `POST /api/reports` decodes a null or absent coordinate to 0 and files the report at 0,0: `SubmitReportRequest` holds plain float64 fields in `internal/api/handlers/reports.go` (lines 50 and 52, copied at lines 276 and 277) and `internal/service/report.go` only range checks them. Found by the plan 03-31 browser run and confirmed by the Phase 3 re-verification on 2026-10-13. It is an input validation gap and not a trust rule, so it fits Phase 4's robustness scope. The fix is pointer fields in the request type and a 400 in the handler, with the contract test written first.
**Requirements:** TBD
**Plans:** 0 plans

Plans:

- [ ] TBD (promote with /gsd-review-backlog when ready)

### Phase 999.12: A fresh confirmation keeps a report alive longer (DONE as quick task 261030-64q, 2026-10-30)

**Goal:** [Captured for future planning] A report fades at the `expires_at` it was given when it was created, and confirming it again does not move that time, so the popup says only "Fades in 7 hrs." The picture the owner chose said "unless confirmed again", which is not true today. Decide whether a confirmation from a new spot should extend a report's life, by how much, and under what cap so a crowd cannot keep a false report alive, or whether the line stays as it is. This changes the trust model (`docs/TRUST-MODEL.md`) and the expiry sweep, so it needs the owner's decision before it is planned. Raised by the plan 03-31 build on 2026-10-13.

**Owner decision (2026-10-18, "do it like how you suggested"):** yes, re-confirming keeps a report alive, as the product description promises ("Reports auto-fade unless re-confirmed"). The rule:

  - Each confirmation from a new spot (a confirm cell that has not confirmed this report before, the same independence rule as "confirmed by N nearby") pushes the fade time back.
  - There is a hard limit, so a group cannot keep a false report alive forever. A dispute never extends a report.
  - Details (Claude's call, not asked): the new fade time is that confirmation's time plus the report's normal lifetime (8 hours, or 24 for a Critical report, `defaultExpiry` and `criticalExpiry` in `internal/service/report.go`), never earlier than the current fade time, and never later than 24 hours after posting (48 hours for a Critical report). Taking a confirmation back does not shorten the life again. Mark resolved still ends a report at once.
  - Show the promise in the popup's fade line ("unless confirmed again"), update `docs/TRUST-MODEL.md`, and check what moves with `expires_at`: the read-time expiry, the sweep, Past and Ended nearby (Phase 3.1), and the reliability judging, which waits for expiry (Phase 3 D-11).
  - Build as its own small task after Phase 3.2 is built, because both change the vote path.

**Requirements:** TBD
**Plans:** 0 plans

Plans:

- [ ] TBD (promote with /gsd-review-backlog when ready)

### Phase 7: Address search box for report location

**Goal:** Add a text/address search box for setting a report's location, using OSM Nominatim
geocoding (free, no API key) to jump the map/pin to the typed address, kept alongside the
existing draggable pin for fine-tuning, not replacing it. Surfaced during Phase 2 UAT
re-verification (2026-09-18) and repeated by the user during Phase 2 UAT round 3 continuation
(2026-09-23, "we don't know if it's where we're going... it's like randomly picking up a place
depending on the location where I'm in, but we need to have that description for the location
also mentioned properly when the person is making a report"): the current submission flow is
100% map-interaction (GPS auto-fill, drag, tap-to-place), with no way to type an address.
**Requirements**: TBD (promoted backlog item, not tied to a REQUIREMENTS.md id; the traceable unit
is 07-CONTEXT.md's decisions D-01 through D-04, carried in each plan's `requirements` field)
**Depends on:** Phase 1 (the report-submission modal and its map already exist there; this phase
only adds a search input alongside them, it does not need Phase 6's coordination features)
**Plans:** 4/4 plans complete

Plans:
**Wave 1**

- [x] 07-01-PLAN.md — internal/geocode rate-limited Nominatim proxy client plus the GET /api/geocode handler (wave 1)
- [x] 07-02-PLAN.md — search box markup and styling in the report modal, with hidden-guard and stacking contract tests (wave 1)

**Wave 2** *(blocked on Wave 1 completion)*

- [x] 07-03-PLAN.md — route registration inside the verified-account gate, server wiring, and the regenerated API spec (wave 2)

**Wave 3** *(blocked on Wave 2 completion)*

- [x] 07-04-PLAN.md — debounced client-side search wiring, suggestion-to-pin placement, and the teardown and sink contract tests (wave 3)

### Phase 07.1: Password sign in and usernames (INSERTED)

**Goal:** A person creates an account with an email and a password, types a 6-digit code emailed once to prove the address, and signs in afterwards with the email and password only; a forgotten password is reset with the same kind of typed code, and no link is sent anywhere. Step 4 of the first-time flow (About you) asks for a Username, a Name and a Home area, all three required with no Skip, and accounts made with the old emailed link fill in what is missing, including a password, once at their next sign in. Split out of Phase 8 at planning on 2026-10-25 under 08-CONTEXT D-11, because Phase 8's comments and Phase 9's profiles both need the username, and replacing the whole sign in deserves its own security review. The decisions are 08-CONTEXT D-07 to D-11 and ROADMAP Phase 8 scope notes 5 and 6; nothing new was asked.
**Requirements**: IDENT-06, IDENT-07 (IDENT-06 amends IDENT-01 and IDENT-04 under 08-CONTEXT D-10; IDENT-07 is the required step 4 of 08-CONTEXT D-08 and D-09)
**Depends on:** Phase 3.4 (the first-time flow and step 4), Phase 4 (the screening check and the limiter the username reuses), Phase 5 (the sign in screen's globe and the "Try the demo · Disclaimer · Policy" row, 05-CONTEXT D-03 and D-14, which must survive the new card)
**UI hint**: yes
**Success Criteria** (what must be TRUE):

  1. The sign in page offers Create account and Sign in. Create account takes an email and a password, emails a 6-digit code once, and the person types it in; Sign in takes the email and the password only. No email link exists anywhere, and the email never appears in a page address.
  2. Passwords are stored with a slow hash; codes are short lived, single use and stored hashed; wrong tries are limited per account and per device in a way that does not lock out everyone behind one shared carrier address (CGNAT); a wrong email or password both say "Email or password is wrong", and a known email gets the same "we sent a code" screen as an unknown one.
  3. A forgotten password is reset with a typed code of the same kind.
  4. Step 4 requires Username (unique, public, checked live for available, taken, wrong characters or kept for official use such as police, ndma, imd, govt, and screened like other free text), Name and Home area (a town or area, never a street), with no Skip; the Username can be changed later in Settings with the same live check.
  5. An account made with the old link sets a password and fills in any missing step 4 field once, at its next sign in, in a single pass, so nobody is stopped twice.
  6. The Phase 5 globe, the Low data panel and the "Try the demo · Disclaimer · Policy" row keep working on the new sign in card.
  7. On an iPhone or iPad Safari tab, sign up ends with a small box showing how to add Pinalert to the Home Screen; once Pinalert is opened from the Home Screen and signed in, it asks about alerts once, so nobody has to find Settings (owner, 2026-10-28, D-17).

**Plans:** 23 plans

Plans:

**Execution waits for:** Phase 5 merged on main, and the owner's look at the clickable sign in mockup `.planning/sketches/010-password-sign-in/` (scope note 6). Changes from that viewing come in as a plan revision. Plans 13b and 13c also wait for the 3.3 gap fix for test 4 (alerts asked in the flow) to be merged.

**Wave 1**

- [x] 07.1-01-PLAN.md: Storage in one migration: password, username and screening columns, auth codes, auth throttles, the send counter, session revocation for accounts with no password (wave 1)
- [x] 07.1-02-PLAN.md: argon2id hashing, the password rule (8 characters plus a common password list), the 6 digit code and its keyed hash (wave 1)
- [x] 07.1-03-PLAN.md: The four auth emails with no link, and the daily send ceiling with a share kept for reset codes (wave 1)
- [x] 07.1-04-PLAN.md: Username rules, reserved official words, and the one onboarding predicate (wave 1)

**Wave 2** *(blocked on Wave 1 completion)*

- [x] 07.1-05-PLAN.md: CredentialService: sign up, typed code, sign in, resend and reset, with the same answer for every branch (wave 2)
- [x] 07.1-06-PLAN.md: Username save and live check, Name and Home area that cannot be cleared, numbered street addresses refused (wave 2)

**Wave 3** *(blocked on Wave 2 completion)*

- [x] 07.1-07-PLAN.md: The six public sign in routes with CSRF, strict JSON, device and network limits, and wiring (wave 3)

**Wave 4** *(blocked on Wave 3 completion)*

- [x] 07.1-08-PLAN.md: The end to end sign in helpers moved to the new flow with unchanged signatures (wave 4)

**Wave 5** *(blocked on Wave 4 completion)*

- [x] 07.1-09-PLAN.md: The security end to end suite: enumeration, limits, codes, CSRF, fixation, reset, no email in any address (wave 5)
- [x] 07.1-10-PLAN.md: Step 4 required on the server and the one time fill in for old accounts (wave 5)
- [x] 07.1-11-PLAN.md: The new sign in card on Phase 5's page, and one row of buttons under it (owner, 2026-10-27) (wave 5)

**Wave 6** *(blocked on Wave 5 completion)*

- [x] 07.1-10b-PLAN.md: A session on an account with no password is treated as signed out (wave 6)
- [x] 07.1-12-PLAN.md: auth.js as the panel state machine, with the code paste handler (wave 6)
- [x] 07.1-13-PLAN.md: Step 4 About you required in the first-time flow, with the shared live check (wave 6)
- [x] 07.1-14-PLAN.md: The emailed link's routes removed; an old link lands on sign in with a plain line (wave 6)

**Wave 7** *(blocked on Wave 6 completion)*

- [x] 07.1-14b-PLAN.md: The link half of the auth service, tokens and the link email removed (wave 7)
- [x] 07.1-13b-PLAN.md: iPhone or iPad Safari tab: sign up ends with the Home Screen install steps; guide step 3 says sign in and tap Allow (owner, 2026-10-28) (wave 7)
- [x] 07.1-15-PLAN.md: Settings, About you: the Username row and window; Name and Home area cannot be emptied (wave 7)

**Wave 8** *(blocked on Wave 7 completion)*

- [x] 07.1-14c-PLAN.md: The link limiter settings removed (wave 8)
- [x] 07.1-16-PLAN.md: The link token table dropped and the two link pages deleted (wave 8)

**Wave 9** *(blocked on Wave 8 completion)*

- [x] 07.1-14d-PLAN.md: API reference wording without the link (wave 9)
- [x] 07.1-13c-PLAN.md: The installed iPhone app asks about alerts once on Nearby, with the sign up words (owner, 2026-10-28) (wave 9)

**Wave 10** *(blocked on Wave 9 completion)*

- [x] 07.1-17-PLAN.md: Docs, the Policy and terms bump, the final gate and the owner's checks (wave 10)

### Phase 8: Report page and comments

**Goal:** A reader can open any report from the map popup or the feed into its own page, see the same trust block, and see how the report's trust changed over time. Once Phase 4's moderation and rate limiting exist, they can also read and add short comments, so the discussion about a situation stays inside the verified feed. Raised by the owner during Phase 1.1 and again after the Phase 3 popup sketch, and was deferred in PROJECT.md until moderation and free text abuse were scoped, so that scoping is the first job of this phase's discussion. The page ships first with a history timeline built from the vote log (posted, confirmed from N places, disputed, resolved), which has no free text. Comments follow.
**Requirements**: PAGE-01, PAGE-02, COORD-08 (the shareable card, moved here from the removed Phase 6 on 2026-10-16)
**Depends on:** Phase 3 (page and timeline), Phase 4 (comments only), Phase 7.1 (the username shown on comments; the password sign in, the required step 4 and the username moved there at planning on 2026-10-25 under 08-CONTEXT D-11, so this phase no longer builds them)
**UI hint**: yes
**Success Criteria** (what must be TRUE):

  1. Tapping a report in the feed, or the popup's footer, opens that report's own page showing the same trust block as the popup, with a way back to the map.
  2. The page shows a timeline of how the report's trust changed (posted, confirmed from N places, disputed, resolved), built from the vote log, with no names or locations of voters.
  3. A signed-in user can read and add short comments on a report page. Every comment passes the moderation check and a per account rate limit, and comment text never reaches the page through a markup parsing sink.
  4. The popup footer shows a real comment count only, never a count the backend cannot supply.
  5. Anyone can share a report, for example into a WhatsApp group, as a card that carries only a link to the report's live status, never a baked in confirmation count or a "verified" claim in the image, so a forward that is later disputed or resolved shows the current state when opened (COORD-08, moved from the removed Phase 6 on 2026-10-16).

**Scope notes** (starting points for discuss-phase, not decisions):

  1. Design starting points: sketch 002 (`.planning/sketches/002-full-report-view-and-thread/`) and decisions 4 to 6 in `.planning/sketches/REVIEWS.md` (page or side panel, trust numbers on the page, composer or read only).
  2. Phase 3 supplies the trust block and trust object the page reuses, and Phase 4 supplies the moderation and rate limiting free text needs. If comments are wanted before Phase 4, pull that work forward in discuss-phase.
  3. The d4 popup's comments footer needs a defined state until this phase ships (hidden, or shown without a made up count). Comment events then plug into Phase 3.2's updates.
  4. Phase 4 as written screens report text with a category based pending rule and rate limits report submission. Comments and nicknames (Phase 9) need a reusable text moderation hook with a held state that is not tied to report categories, plus a per account limiter, so either Phase 4 gains that criterion or this phase builds it.
  5. Owner decisions, 2026-10-17, from the clickable mockup (`.planning/sketches/008-report-page/`, inside the approved 3.4 layout), **locked by the owner the same day** ("yes i like it lets lock this"; changes go back to the owner first): on the laptop the report opens beside the map in place of the Nearby list (B), with every pin still on the map; the phone opens a full screen page. The page uses the popup's trust block as shipped (sketch 003 H). Comments are wanted, shown clearly on the report page in an Instagram like layout, with a thumbs up like after Reply instead of a heart (one per account, comments only, never feeding any trust number): the same list on the phone and the laptop under a "Comments" heading, each with a round picture, username, time, words and Reply, replies folded behind "View N replies" with one level only, and one box where Reply fills in @username; on the laptop the box is pinned to the bottom of the panel, on the phone it sits after the last comment. A phone preview with a separate comments sheet was tried and dropped as clumsy. Tapping a pin on the map opens its report straight away, on the phone and the laptop alike; on the laptop it opens beside the map, and the phone report page's map keeps every pin so another pin opens that report, the same as the laptop. Names: every commenter has a username that everyone sees, as on Instagram; the Username is unique and public, the Name stays optional and profile only (Phase 9). The username is editable in Settings and checks as you type (available, taken, wrong characters, or kept for official use such as police, ndma, imd, govt), and is screened like comments. Sign up requires all three (owner, 2026-10-17): step 4 of the first-time flow, which runs after the first sign in, asks for the Username (live check), the Name and the Home area (a town or area, never a street), with no Skip; sign in is required to view anything since Phase 1.1 (router: GET / and GET /api/reports are gated), so this means everyone fills in all three before seeing any report, and the owner was asked on 2026-10-17 whether that still stands (an earlier note here said reading stays open without an account, which was wrong); earlier accounts fill in the missing ones once at their next sign in. This phase does it all at once (agreed with the 3.4 session on 2026-10-17): 3.4 stays as built with Skip and an optional name and home area (03.4 D-27 step 4, D-24b), and this phase turns step 4 required for all three fields, adds the username and its check, and runs the one-time fill-in for earlier accounts, so step 4 changes once and nobody fills it in twice.
  6. Sign up and sign in with a password, owner decisions 2026-10-17 (this note was first written the same evening with an email link and no passwords, commit 41c904b; the owner then changed it). The owner's words: "i want a clean sign up without complicating anything it should be an easy way to sign up and sign in", then "lets not have any link. lets just have a password", then "lets do what you recommended - check email once at sign uo". So: the sign in page offers two clear choices, Create account and Sign in, replacing today's single "Verify your email to continue" form. Create account asks for an email and a password; the email is checked once, at sign up, with a 6-digit code sent to it that the person types in (no link to click), and then the first-time flow runs (step 4 as in note 5). Sign in asks for the email and the password, nothing else. A forgotten password is reset with the same kind of typed code. No emailed link anywhere. This replaces the clickable link from Phase 1.1 (IDENT-01 in `REQUIREMENTS.md` and the Access model in `PROJECT.md` are updated when this is planned; IDENT-01's original assumption was a typed code). Built with this phase's step 4, and planning may split the sign in change into its own phase because it replaces the whole sign in; how the page looks is shown to the owner in a mockup before building. Engineering notes, not the owner's words: passwords are stored only as a slow hash (argon2id or bcrypt); wrong passwords are rate limited per account and per device, mindful of shared carrier IPs (CGNAT); the sign in error never says whether the email has an account ("Email or password is wrong"), and Create account with a known email shows the same "we sent a code" screen while the email itself says the account exists; codes are short lived, single use, limited tries and stored hashed; accounts made with the old link set a password once at their next sign in through the same code, folded into note 5's one-time fill-in so nobody is stopped twice. The sign in rough edges listed in sketch 009 (`.planning/sketches/009-login-globe/README.md`, "More, from reading the code") mostly belong to the link flow and go away with it; the owner decides on any left when this phase is planned.

**Owner decisions (2026-10-17 and 2026-10-18 discuss round), details in `08-CONTEXT.md`:**

  - A shared link opens a small public page for that one report with no sign in: what it is, the rough area, whether it is still happening, confirmed, disputed or over, how many nearby confirmed it and when; never comments, names or the exact spot; "Sign in to see more" at the bottom.
  - Step 4 requirement confirmed: Username, Name and Home area are all required with no Skip (the owner kept Name required, Instagram style), and an account stays required to use the site.

**Plans:** 20 plans

Plans:

**Execution waits for:** Phases 5 and 7.1 merged on main. The laptop uses default A (08-CONTEXT D-18): the popup as built plus an Open report row; option B is plan 08-07 alone. Waves 1 to 4 alone deliver PAGE-01 and COORD-08; comments start at wave 5 (D-17).

**Wave 1**

- [x] 08-01-PLAN.md: The history timeline, replayed from the vote log with no names or places (wave 1)
- [x] 08-02-PLAN.md: The share token and the share and public page service (wave 1)

**Wave 2** *(blocked on Wave 1 completion)*

- [x] 08-03-PLAN.md: The Share route, its limit and the public base address from config (wave 2)
- [x] 08-05-PLAN.md: The report page builder, mounted on the phone (wave 2)

**Wave 3** *(blocked on Wave 2 completion)*

- [x] 08-04-PLAN.md: The public status page at /r/{token}, with no session and no cookie (wave 3)
- [x] 08-06-PLAN.md: The Share window and phone sheet (wave 3)

**Wave 4** *(blocked on Wave 3 completion)*

- [x] 08-07-PLAN.md: The laptop host, default A: the popup's Open report row and the panel beside the map (wave 4)

**Waves 5 to 12: comments** *(each blocked on the wave before)*

- [x] 08-08-PLAN.md: Comments data: comments, likes, flags and the one visibility query (wave 5)
- [x] 08-09-PLAN.md: The comment service: text rules, screening, replies, closed state, delete, likes, flags (wave 6)
- [x] 08-10-PLAN.md: Comment counts on every feed and history read (wave 7)
- [x] 08-11-PLAN.md: Comment and reply rows in the in app updates (wave 7)
- [x] 08-12-PLAN.md: The comment routes and their limits (wave 7)
- [x] 08-13-PLAN.md: Comment moderation: Keep and Remove (wave 8)
- [x] 08-15-PLAN.md: Silent phone notes for comments and replies (wave 8)
- [x] 08-16-PLAN.md: The comments list and box on the page (wave 8)
- [x] 08-14-PLAN.md: The worker for comments whose check did not finish (wave 9)
- [x] 08-18-PLAN.md: Flag for comments and the moderator Comments section (wave 9)
- [x] 08-17-PLAN.md: Thumbs up, Delete and Flag on each comment (wave 10)
- [x] 08-19-PLAN.md: Docs (wave 11)
- [x] 08-20-PLAN.md: The final gate and the owner's viewing (wave 12)

### Phase 9: Followable reporter profiles

**Goal:** People who choose to be public, and have earned the Reliable reporter tag, can be followed, and a follower is told when they post, without exposing anyone who did not opt in. Raised by the owner on 2026-10-03, it takes up the "public reporter profile page" that Phase 3 deferred. First to cut if time runs short, because Phase 3.2's Reliable-reporter alerts already deliver most of the value without profiles. Amended 2026-12-02 (owner, quick 261202-fal): every live account can be followed, not only people who earned the Reliable reporter tag.
**Requirements**: PROF-01, PROF-02, PROF-03
**Depends on:** Phase 3, Phase 3.2, Phase 4, Phase 5
**UI hint**: yes
**Success Criteria** (what must be TRUE):

  1. A user can switch on "Let others follow me" (off by default), and only a user with the Reliable reporter tag can be followed. They choose a nickname, never the email; nicknames are unique, screened and exclude reserved words such as agency names. Amended 2026-12-02 (owner, quick 261202-fal): every live account can be followed by any other signed in account, whatever its reporter tag.
  2. An opted-in reporter's profile shows the nickname, the reliability tag with its counts ("7 of 9 earlier reports were confirmed by people nearby"), member since, and recent finished reports at a coarse location, with no email and no follower count anywhere. It also shows a one to five star rating (owner decision 2026-10-16): readers tap stars, one rating per account per reporter and changeable, never your own, only from accounts that voted on at least one of that reporter's reports; a reader is offered a skippable star box right after "Yes, mark resolved". Below 5 raters the stars come from report outcomes only; from 5 raters on they are half outcomes (Phase 3 score) and half tapped average, and the profile shows both parts beside the total. The Reliable reporter tag follows the combined stars at about 3.5 or higher (cutoff settled in discuss-phase). Amended 2026-10-16 (owner decision, chosen over the advice to keep them private): the profile shows public Followers and Following lists, so the "no follower count" and "remove all followers without seeing who they are" wording in this section no longer holds. Guard rail: a follower or followed person without their own opted in profile appears only as a number ("and 3 others"), never by name, so nobody who stayed private is exposed. The name and home area come from the one page after sign up (name replaces the nickname), and the Settings page (Phase 3.2) gains "Let others follow me", the Following, Followers and Blocked lists.
  3. A user can follow and unfollow, mute or block, and see reports from people they follow, with their distance. (Amended 2026-10-16: following is public through the Followers and Following lists; there is no new main tab, the Phase 3.4 layout has three main places, so where followed reporters' reports show is settled in Phase 9's discuss inside that layout, for example as a choice in the Nearby Show menu.)
  4. A follower is told when a followed reporter posts: critical reports immediately, other reports only once they are Live, with no coordinates or address in the text, through Phase 3.2's pipeline.
  5. Switching off "Let others follow me", or the Reliable tag falling away, ends all follows and pending alerts at once, and a reporter can remove all followers without seeing who they are. Amended 2026-12-02 (owner, quick 261202-fal): the Reliable tag falling away no longer ends follows or pending alerts.

**Scope notes** (starting points for discuss-phase, not decisions):

  1. Care points: a nickname makes one person's reports linkable, and Phase 3 D-10's "not a privacy risk" holds only while no nickname is shown, so opt-in is required and history shows coarse locations only. A notification must respect the provisional gate so it cannot amplify an unconfirmed report. No follower counts and no likes. Amended 2026-10-16: the owner chose tapped star ratings over the advice against them, so the guard rails above are the defence against a popularity game and against brigading (TRUSTX-03 burst detection becomes more important), and the plan must say how a tapped rating can be removed or ignored when abuse is found.
  2. The "See this reporter" link sits inside the trust block's explanation panel and appears only for opted-in reporters.
  3. Data: a nickname and a public-profile flag on accounts, a `follows` table and a block list. Following is public through the Followers and Following lists (owner decision 2026-10-16; people without their own opted in profile appear only as a number).

**Owner decisions (2026-10-16):**

  - The name and home area come from the first-time flow (step 4, About you, built in Phase 3.4); there is no nickname. Both show only on an opted in profile.
  - A reporter's profile opens from their name in the report's trust block (the "See this reporter" link of scope note 2), shown only for opted in reporters.
  - My profile sits in the laptop person menu, and on the phone as View my profile in Settings, About you.
  - Let others follow me, Following, Followers and Blocked people are rows in Settings, People and reports.
  - Owner, 2026-10-17 ("the username"): the username from Phase 8 (unique and public, scope note 5 there) is also how people appear here: on the profile and in the Followers and Following lists. This supersedes "there is no nickname" above; the Name stays a profile only detail. People without their own opted in profile still appear in the lists only as a number.

**Owner decisions (2026-10-17 and 2026-10-18 discuss round), details in `09-CONTEXT.md`:**

  - The Reliable reporter tag starts at 3.5 combined stars (chosen over the advice of 4), which settles success criterion 2's cutoff.
  - Reports from people you follow are seen on their profile pages, the Instagram way (Followers and Following counts at the top, tap a name to open that person's recent reports with distances), not in a Nearby Show choice; this settles success criterion 3's placement.
  - A Notify me bell (one on/off, off by default) on a followed person's profile replaces the Settings switch; a quiet note goes out when they post, "Not confirmed yet" until people nearby confirm, on Phase 3.2's single rule, replacing success criterion 4's "other reports only once Live". No buzzes: every phone notification is silent.

**Plans:** 29 plans

Plans:

**Execution waits for:** Phases 5, 7.1 and 8 merged on main. Cut order if time runs short, from the end: waves 17 and 18 (phone notes for follows), 14 to 16 (follow notes in the bell), 11 to 13 (mute), 10 (star box), 7 to 9 (ratings); waves 1 to 6 and the docs stand alone.

**Wave 1**

- [x] 09-01-PLAN.md: The Reliable bar moves from 75 to 70 (3.5 stars) with the star display helpers and every pinned test and doc line (wave 1)
- [x] 09-02-PLAN.md: Data for opt in profiles, follows that end softly, and blocks (wave 1)
- [x] 09-03-PLAN.md: One seam in front of every reporter tag read (wave 1)

**Wave 2** *(blocked on Wave 1 completion)*

- [x] 09-04-PLAN.md: The people service: opt in, follow, unfollow, remove followers, block, the lists and the header (wave 2)
- [x] 09-05-PLAN.md: A profile's recent reports, finished ones coarse and date only (wave 2)
- [x] 09-06-PLAN.md: Follows end when the tag falls away (wave 2)

**Wave 3** *(blocked on Wave 2 completion)*

- [x] 09-07-PLAN.md: The people routes (wave 3)

**Wave 4** *(blocked on Wave 3 completion)*

- [x] 09-08-PLAN.md: The profile page (wave 4)
- [x] 09-09-PLAN.md: See this reporter in the trust block; no profile link on finished reports (wave 4)

**Wave 5** *(blocked on Wave 4 completion)*

- [x] 09-10-PLAN.md: Block hides the blocked person's comments (needs Phase 8) (wave 5)
- [x] 09-11-PLAN.md: The Followers and Following lists and Recent reports on the profile (wave 5)

**Wave 6** *(blocked on Wave 5 completion)*

- [x] 09-12-PLAN.md: Settings rows, My profile in the person menu and View my profile on the phone (wave 6)

**Wave 7 to 9: ratings** *(each blocked on the wave before)*

- [x] 09-13-PLAN.md: Tapped star ratings counted by distinct place, and their effect on the tag (wave 7)
- [x] 09-14-PLAN.md: Ratings in every tag reader at once (wave 8)
- [x] 09-15-PLAN.md: The moderator ratings screen (wave 9)
- [x] 09-16-PLAN.md: Stars and the rating control on the profile (wave 9)
- [x] 09-29-PLAN.md: "Includes ratings by N people." in the trust panel (wave 9)

**Wave 10: star box**

- [x] 09-17-PLAN.md: The skippable star box after "Yes, mark resolved" (wave 10)

**Waves 11 to 13: mute**

- [x] 09-18-PLAN.md: Person mute (wave 11)
- [x] 09-19-PLAN.md: Mute routes (wave 12)
- [x] 09-20-PLAN.md: Mute in the More menu and Settings (wave 13)

**Waves 14 to 16: follow notes in the bell**

- [x] 09-21-PLAN.md: The Notify me flag and the follow note kind (wave 14)
- [x] 09-22-PLAN.md: Writing the follow note in the bell (wave 15)
- [x] 09-23-PLAN.md: Notify me on and off (wave 15)
- [x] 09-24-PLAN.md: The Notify me bell on the profile (wave 16)

**Waves 17 and 18: follow notes on the phone**

- [x] 09-25-PLAN.md: The follow kind in the phone pipeline (wave 17)
- [x] 09-26-PLAN.md: Send time checks and cleanup for follow notes (wave 18)

**Waves 19 and 20**

- [x] 09-27-PLAN.md: Docs, the Policy edit and the terms bump (wave 19)
- [x] 09-28-PLAN.md: The viewing seed, the final gate and the owner's checks (wave 20)
