# Phase 9: Followable reporter profiles - Context

**Gathered:** 2026-10-17 and 2026-10-18, from the owner's answers in the discuss round run by session pinalert-60, on top of the owner decisions already written in ROADMAP Phase 9 (2026-10-16 and 2026-10-17).
**Status:** Ready for UI design and planning. How the profile page looks is shown to the owner as a mockup at the UI step, not asked in words. Everything tagged CLAUDE'S DISCRETION stands unless the owner vetoes it at the viewing session. Still the first phase to cut if time runs short.

<domain>
## Phase Boundary

Everyone has their own My profile, Instagram style: picture, username, name, stars, the reporter tag, Followers and Following counts that open their lists, and the reports they posted recently. Other people's profiles are public only when they opt in (D-01); someone who has not opted in appears in lists only as a number and cannot be opened (D-03). People who opt in and hold the Reliable reporter tag can be followed; a follower can ask, with a bell on that person's profile, to be told quietly when they post. (Amended 2026-12-02, owner, quick 261202-fal: every live account can be followed, whatever its tag.) Readers can tap one to five stars to rate a reporter, inside guard rails.

Not in this phase: comments and usernames themselves (Phase 8), the notification plumbing (Phases 3.2 and 3.3).

Requirements: PROF-01, PROF-02, PROF-03.
</domain>

<decisions>
## Implementation Decisions

### How to read the status tags
- **OWNER DECIDED**: the owner said it in this round. Do not re-ask.
- **LOCKED EARLIER**: decided in the ROADMAP Phase 9 section or an earlier phase. Do not re-ask.
- **CLAUDE'S DISCRETION**: the owner was not asked. Build the default named here unless the owner vetoes it.

### Carried from the ROADMAP (locked)
- **D-01 [LOCKED EARLIER]:** Profiles are opt in ("Let others follow me", off by default), and only a person with the Reliable reporter tag can be followed. People appear by their Phase 8 username (unique, public); the Name is a profile only detail; the email is never shown.
  - Amended 2026-12-01 (owner, quick 261201-jle): profiles are public only, with no switch; a listed moderator has no public profile; following still needs the Reliable reporter tag.
  - Amended 2026-12-02 (owner, quick 261202-fal: "no it should be there", "everything should be there for all accounts"): every live account can be followed by any other signed in account, whatever its reporter tag (not yourself, not a listed moderator, not across a block either way, not a deleted or pending account). The Reliable reporter tag is still shown as it is.
- **D-02 [LOCKED EARLIER]:** Stars: below 5 raters they come from report outcomes only (the Phase 3 score); from 5 raters on, half outcomes and half the tapped average, both parts shown beside the total. Readers tap one to five stars on a reporter's profile: verified account only, one rating per account per reporter and changeable, never your own, only from accounts that voted on at least one of that reporter's reports, shown only with 5 or more raters. A skippable star box appears right after "Yes, mark resolved". The plan says how a tapped rating is removed or ignored when abuse is found. **Amended 2026-12-02 (owner, quick 261202-pst):** the profile shows its stars from the first rating, with the count ("1 rating"), the tapped average alone for a reporter with no outcome score; the five rater and five judged report rules stay for the tag, the trust panel, follow and alerts, and for the two parts. **Amended 2026-12-02 (owner, quick 261202-sap):** the Stars cell is on every profile; with no shown value it reads "No ratings" beside an outlined muted star, and the profile no longer shows "Not rated yet.". **Amended 2026-12-02 (owner, quick 261202-nyr): no Your rating on profile pages; rating only in the star box after Mark resolved.**
- **D-03 [LOCKED EARLIER]:** Followers and Following lists are public (owner chose this over the advice to keep them private). A person without their own opted in profile appears only as a number ("and 3 others"), never by name, and cannot be tapped.
- **D-04 [LOCKED EARLIER]:** A reporter's profile opens from their name in the report's trust block, shown only for opted in reporters. My profile sits in the laptop person menu and on the phone in Settings, About you. Let others follow me, Following, Followers and Blocked people are rows in Settings, People and reports.

### The Reliable reporter tag
- **D-05 [OWNER DECIDED, 2026-10-17, chosen over the advice of 4 stars]:** The Reliable reporter tag starts at **3.5 stars**, on the combined stars of D-02. Stars are the Phase 3 reliability score (0 to 100) divided by 20, shown with one decimal. This loosens today's bar (`ReliableMinScore = 75` in `internal/service/reliability.go`, about 3.75 stars) to 70; the owner was told a few reporters near the line will gain the tag. The other tags keep their meaning: Mixed record from today's `MixedMinScore = 35` (1.75 stars) mapped the same way, and New reporter below 5 judged reports, never shown as a good tag (Phase 3 D-13, D-15).

### Where you see the people you follow
- **D-06 [OWNER DECIDED, 2026-10-17]:** The Instagram way, on profile pages, not on Nearby and not in My activity:
  - Every profile shows **Followers** and **Following** with their counts at the top; tapping either opens the list.
  - Tapping a name in a list opens that person's page with the reports they posted recently. It is the same kind of page as your own profile ("just like how you'll have your profile page and all your posts").
  - Each report on a profile shows its distance from you (SC3).
  This replaces ROADMAP SC3's suggestion of a choice in the Nearby Show menu.
- **D-07 [CLAUDE'S DISCRETION]:** "Recently" covers the last 30 days, newest first: live reports appear as they do on the map; finished ones show at a coarse location (finished Rescue reports keep 03.1 D-23). Tapping a report opens it on the report page (Phase 8).
  - **Amended 2026-11-23 (owner, Phase 9 check 1):** "why am i not able to see the expired ones? they should also open right?" and "the comments section should beside the report like how instagram shows". Every report on a profile, live and finished alike, now opens like an Instagram post in a window on the profile (quick 261123-p5w): the report on the left and its comments on the right on a laptop, the report on top and the comments under it on a phone. A finished report shows its words, how it ended, its end date (no time), its rough area and read only comments; a live one adds Show on map, which opens it on Nearby as the row did before. Every row's second line is the short counts line, such as "Flood · Medium · 6 confirmed · 1 disputed". A finished Rescue report still shows no text and does not open (03.1 D-23). ~~The comments read and Focus serve a finished report for 7 days (HistoryWindow) while the profile lists it for 30, so a finished row that ended more than 7 days ago opens with the one quiet line "Comments are closed" and no comments (review fix of quick 261123-p5w; showing them longer would change the Focus rule the timeline and Share follow, which is the owner's call).~~ Superseded for the comments by the 2026-11-24 note below; Focus still serves 7 days.
    - **Amended 2026-11-24 (owner, quick 261124-f3c: "yes for the comments"):** the comments of a finished row stay readable, read only, for the full 30 days the profile lists it. Only the comments read changes: GET /api/reports/{id}/comments serves a finished report that ended more than 7 days ago while the profile reports rule itself (`ProfileReportGate`: the reporter's profile is one this viewer may open, the viewer did not block the reporter, and the report is a row that opens there) says so. HistoryWindow, Focus, the Past tab, Updates and every write are unchanged, so posting, liking, replying and flagging stay refused after 7 days. A finished Rescue report still shows no comments (03.1 D-23).

### Being told when someone you follow posts
- **D-08 [OWNER DECIDED, 2026-10-18]:** A small **bell** sits on a followed person's profile, beside the Following button, as on Instagram. It appears as soon as you follow someone. It is **one on/off: Notify me**, off by default ("It's just one note"). There is no separate buzz option.
  - Added 2026-12-07 (owner, quick 261207-imq: "yes add it, bell only"): the person followed is told too, by one bell row "{username} started following you" that opens the follower's profile; never a phone note; one row per pair for the 7 day bell window; shown only while the follow is active, neither blocked the other, the reader has not muted the follower and the follower's profile can be opened.
- **D-09 [OWNER DECIDED, 2026-10-18]:** With the bell on, you get a quiet note when they post, marked "Not confirmed yet" until people nearby confirm it. This uses the same rule as the Reliable reporter alert, which Phase 3.2 builds as one named predicate (03.2 D-29, owner amendment of 2026-10-18): the note can go as soon as the report is listable (Live or Provisional), never while it is Hidden, Withheld or Retracted, and one note per account and report. On the phone it is one silent notification, updated in place when the report is confirmed (03.3 amendment of 2026-10-18). This replaces ROADMAP SC4's "critical immediately, other reports only once Live".
- **D-10 [OWNER DECIDED, 2026-10-18]:** No buzzes anywhere in the project: every phone notification is silent, no sound and no vibration (iPhone's own settings decide the sound; the site can only ask for silence).
- **D-11 [OWNER ACCEPTED, 2026-10-18]:** The per person bell replaces the general "Someone I follow posts" switch that Phase 3.3 planned for Settings, so the choice lives in one place. Settings keeps the device's on/off switch, "On this device" in the Notifications section, which still governs every phone notification.

### Claude's Discretion
- **D-12:** Mute and block. Mute stops every note from that person; their reports still show everywhere, because hiding emergency reports is never safe. Block also stops them following you and removes you from their Following, hides your profile from them, and hides their comments from you (Phase 8); their reports still show in the feed. Each person's profile has a Remove follower action for your own followers, and switching off "Let others follow me" or losing the Reliable tag ends all follows and pending notes at once (SC5). The old "remove all followers without seeing who they are" wording no longer applies, because the lists are public (D-03).
  - Amended 2026-12-02 (owner, quick 261202-fal): losing the Reliable tag no longer ends any follow or pending note.
  - **Amended 2026-12-09 (owner, quick 261209-bhr: "If we blocked it, just keep it hidden. We don't have to see it."):** the block half of "their reports still show in the feed" is reversed. Every report posted by someone you blocked is hidden from you everywhere you would come across it, Critical reports included: Nearby in every view (the map, the list and the Low data view), a report link (answered "not available", like a removed report), Ended nearby and the empty Active tab counts, My votes, the Muted reports list (the row reads as no longer available and can still be unmuted), the report's comments and history, the bell (rows written before the block are not served and come back on an unblock; no new row is written while the block stands) and every phone note, a Critical one included. It is one way: the person you blocked still sees your reports. Unblocking brings everything back. Nothing else changes: trust counts, confirmations and what everyone else sees stay the same, moderator screens are unchanged and nobody is told. Mute is unchanged: a muted person's reports still show everywhere. The block box and the You blocked page now say you will not see their reports.
- **D-13:** The profile header in order: round picture, username, name, stars with both parts beside the total (D-02), the reporter tag with its counts ("7 of 9 earlier reports were confirmed by people nearby"), member since, Followers and Following, then Follow (or Following) with the bell beside it. Shown to the owner as a mockup at the UI step; the owner judges by looking.
- **D-14:** Rating abuse: a moderator can remove a tapped rating; ratings from an account later removed for abuse stop counting; burst detection (TRUSTX-03) stays a named dependency, recorded in `docs/TRUST-MODEL.md` with the lower 3.5 bar (D-05) as a reason it matters more.

### Decisions at planning (2026-10-25, CLAUDE'S DISCRETION unless marked)
- **D-15 [from ROADMAP owner decision 2026-10-16]:** The home area shows on an opted in profile ("Both show only on an opted in profile"), so D-13's header gains it after the name.
- **D-16:** The 3.5 star cutoff (score 70) ships in this phase's first wave and stands even if later parts of this phase are cut.
- **D-17:** Phase 7.1's Policy edit covers passwords and public usernames; this phase makes its own Policy edit for opt in profiles, ratings and the public Followers and Following lists (a second agreement prompt is accepted).
- **D-18:** Research open questions Q2, Q4, Q6, Q9 and the gaps it named (Name screening and reserved words, a removed for abuse state, moderator rating routes, person mute, account deletion hooks) are the planner's call within this file; each choice is written in the plan that makes it.
- **D-19:** REQUIREMENTS.md PROF-01 to PROF-03 text is stale (nickname, no follower counts, privately) and is refreshed at planning to match this file.

### Decisions after the plan review (2026-10-27, CLAUDE'S DISCRETION, details in 09-PLAN-REVIEW.md)
- **D-20:** A finished report never carries the reporter's profile link anywhere (Focus, Past, Activity, the feed), and a finished row on a profile shows its date only, never a time, so it cannot be matched to the anonymous Past row at its exact point.
  - **Amended 2026-11-23 (owner, Phase 9 check 1):** the owner accepted ending this protection for profile rows, because profiles are opt in. A finished row on a profile now carries its report id and its words so it can open with its comments (D-07 amendment). It still shows the date only and the rough area on the profile itself, but with the id, Focus (`/?report=ID`) gives the exact point and the times, the words may name the place, and comments carry their own times, so the row can be matched to the anonymous Past row of the same report. The first half of D-20 is unchanged: a finished view still never carries the reporter's profile link. A finished Rescue row keeps no id and no words. The Public profile switch in Settings now says "Your reports from the last 30 days show on your profile."
    - **Amended 2026-11-24 (owner, quick 261124-f3c):** the comments of a finished profile row are now readable for the full 30 days, not 7, so a row that ended 8 to 30 days ago opens with its comments, read only, under "Comments are closed". Each comment carries its own time, which is the linkability this amendment already accepted for profile rows. Focus still serves a finished report for 7 days only.
- **D-21:** Ratings follow the same independence rule as confirmations: raters count by distinct voter cell of their qualifying vote (one rating per cell, the most recent), the same rule as confirmations, and follows end softly (kept with an end time and a reason) so a moderator who removes bad ratings can restore the follows they cost. This tightens D-02 without changing what the owner chose. **Amended 2026-12-02 (owner, quick 261202-pst):** the count shown beside the profile stars is this counted rater number (distinct cells).
  - Amended 2026-12-02 (owner, quick 261202-fal): a rating no longer ends a follow, so there is nothing for a moderator to restore; follows that ended with tag_lost before that date stay ended. The independence rule for raters is unchanged.
- **D-22:** While "Let others follow me" is off, ratings can only lower the score, never raise it, so going private cannot wipe critics.
- **D-23:** "Voted on at least one of that reporter's reports" (D-02) means a confirm, dispute, resolve or reopen vote; an unresolve alone does not qualify, because it only undoes one's own resolve.
- **D-24:** "At once" in SC5 is met by the computed tag: from the moment it falls away no follow note is produced or sent and the person cannot be followed; the stored follows end at the next sweep or touch.
  - Amended 2026-12-02 (owner, quick 261202-fal): superseded. The tag no longer decides whether a person can be followed or whether a follow note is produced or sent, and the sweep and a profile read no longer end follows for it.

### Added after planning (2026-10-28)
- **D-25 [OWNER RULE, details decided by pinalert-6d at the owner's request]:** Phone notifications stay few and never pile up. The owner said "That'll be too many of notifications, though. I don't want them to be like stacked when they open it.", then "can you take a decision?", and asked that the phone and the laptop behave the same and stay simple. Recorded in 03.3-UAT.md, gaps for test 8, and built in the 3.3 gap fix.
  - **One notification per report on every device.** Chrome, Edge, Firefox and Android replace it silently in place under the tag report-{id}. An Apple endpoint (iPhone, and Safari on a Mac) ignores the tag, so it gets only the first push about a report. Later pushes stay in the bell.
  - **Critical is never stopped by the hourly cap of 4, but it counts toward it,** so the changes, Reliable and follow pushes are held back first.
  - **"Now disputed" goes only for a report that was confirmed before.**
  - **For Phase 9:** follow pushes count toward the cap. On an Apple endpoint, a follow push about a report that already got a push is not sent (plan 09-26). The docs say so (plan 09-27).

</decisions>

<canonical_refs>
## Canonical References

**Downstream agents MUST read these before planning or implementing.**

- `.planning/ROADMAP.md` Phase 9 section: goal, SC1 to SC5 (amended here: SC3 placement by D-06, SC4 timing by D-09, the cutoff by D-05), scope notes 1 to 3, owner decisions 2026-10-16 and 2026-10-17.
- `.planning/REQUIREMENTS.md`: PROF-01 to PROF-03.
- `.planning/phases/03-trust-model-hardening-diversity-weighted-trust/03-CONTEXT.md`: D-10 to D-15 (the reliability score, tags, minimum evidence and decay).
- `internal/service/reliability.go`: `ReliableMinScore`, `MixedMinScore`, `Reliability`.
- `.planning/phases/03.2-in-app-updates-and-trusted-reporter-alerts/03.2-CONTEXT.md`: the owner amendment of 2026-10-18 and D-29 (the one predicate for notes at posting time).
- `.planning/phases/03.3-installable-app-and-phone-alerts/03.3-CONTEXT.md`: the 2026-10-18 amendment (silent notifications, in place update, the follow switch moved here).
- `.planning/phases/08-report-page-and-comments/08-CONTEXT.md`: usernames (D-08, D-09), comments that block hides (D-12 here).
- `.planning/phases/03.4-app-layout/03.4-CONTEXT.md`: D-25 (Settings sections), the person menu.
- `docs/TRUST-MODEL.md`: where the rating and its limits are documented.

</canonical_refs>

<code_context>
## Existing Code Insights

### Reusable Assets
- `web/templates/profile.html.tmpl` and its handler: the current My profile page from Phase 3.4, the starting point for the Instagram style header.
- `internal/service/reliability.go`: the score and tags the stars are built from.
- `web/templates/settings.html.tmpl`: the People and reports section gains the follow rows.

### Integration Points
- The trust block's "See this reporter" link (ROADMAP scope note 2).
- The 3.2 updates pipeline and the 3.3 phone channel (D-09).
- The "Yes, mark resolved" flow for the skippable star box (D-02).

</code_context>

<specifics>
## Specific Ideas

- "they should have like you know how the Instagram works it should work exactly like that"
- "if you tap one of the followers name ... it will take it to their page. So there ... you'll see all the posts they've made recently."
- "a bell or something ... this bell thing should be on the profile page"

</specifics>

<deferred>
## Deferred Ideas

None new in this round.

</deferred>
