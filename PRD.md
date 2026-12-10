# Pinalert: Product Requirements Document

| | |
|---|---|
| **Product** | Pinalert, a local and verified information feed for emergencies such as floods and cyclones in India. It is a website that installs like an app. |
| **Version** | 1, built and live (the API reference is version 1.0) |
| **Status** | All 14 planned phases are built and closed. The site is live at https://pinalert.onrender.com, and the demo at https://pinalert.onrender.com/demo works without an account, on fresh made up data at every visit. Sign ups open once an email domain is set up; until then the email service delivers only to my own address. What is left before a wider launch is summarised in [section 14](#14-release-plan). |
| **Last updated** | December 10, 2026 |
| **Related** | [README](./README.md), [SETUP.md](./SETUP.md), [docs/LAUNCH-CHECKLIST.md](./docs/LAUNCH-CHECKLIST.md), [docs/TRUST-MODEL.md](./docs/TRUST-MODEL.md) (how confirmations are counted, and the honest limits), [docs/MODERATION.md](./docs/MODERATION.md), [docs/OFFICIAL-ALERTS.md](./docs/OFFICIAL-ALERTS.md), [docs/PUSH.md](./docs/PUSH.md), [`.planning/`](./.planning) (phase decisions, plans, verification and test records) |
| **How it was built** | I built Pinalert by directing Claude Code. The product decisions, the look (taken from my own reference pictures) and the testing (walking each phase on the iPhone simulator and in Safari on the Mac, then sending back what to change) are mine; Claude wrote the code and the tests to my prompts. |

## Contents

1. [Summary](#1-summary)
2. [Problem and opportunity](#2-problem-and-opportunity)
3. [Goals and non goals](#3-goals-and-non-goals)
4. [Users](#4-users)
5. [Research](#5-research)
6. [Product principles](#6-product-principles)
7. [The experience](#7-the-experience)
8. [Functional requirements](#8-functional-requirements)
9. [Business rules](#9-business-rules)
10. [Non functional requirements](#10-non-functional-requirements)
11. [Design and content guidelines](#11-design-and-content-guidelines)
12. [System overview and data](#12-system-overview-and-data)
13. [Success metrics](#13-success-metrics)
14. [Release plan](#14-release-plan)
15. [Risks and mitigations](#15-risks-and-mitigations)
16. [Known issues and open questions](#16-known-issues-and-open-questions)
17. [Decision log](#17-decision-log)
18. [Out of scope and future ideas](#18-out-of-scope-and-future-ideas)
- [Appendix A: Glossary](#appendix-a-glossary)
- [Appendix B: API overview](#appendix-b-api-overview)

**How to read the requirement tables.** Every requirement has an ID, a priority and a status.

- **Priority.** P0 is needed for the trust loop to work: post, see, confirm or dispute, fade. P1 makes the loop safe, honest or usable under real conditions. P2 is polish and reach.
- **Status.** *Built* works today. *Built, needs a setting* is finished but stays off until the host has a key or an address, named in the row. *Launch* must be done before a wider launch. *Later* is a deliberate future idea. *Removed* was built or planned, then dropped on purpose.

---

## 1. Summary

During a flood or a cyclone, most local news in India travels as forwarded messages. A forward carries no place, no time and no sign of whether anyone nearby has seen the same thing, and it keeps travelling after the water has gone down.

Pinalert is a map and a list of short reports from people near an emergency. Each report is pinned to a point, has a category and a severity, and is written by a signed in person with a public username. People within 1 km of a report can confirm or dispute it. Pinalert counts the confirmations from people at different spots, not the votes: a spot is a map cell of about 150 m, so a crowd standing in one place counts once and one account counts once. A report reads "Confirmed by 3 people at different spots." only when three such spots agree.

Reports fade. A report lives 8 hours, or 24 hours when it is Critical, unless someone at a new spot confirms it again, and it can never live past 24 hours after posting (48 hours for Critical). People can mark a report resolved, and finished reports move to history instead of vanishing.

Around that core, version 1 has:

- an account for every person: an email and a password, a 6 digit code that proves the address once, and a required public username, name and home area;
- a Show menu on Nearby (All, Confirmed, Disputed, Only Reliable reporters), a list in My activity of reports near you that ended in the last 7 days, a page for every report with its history and its comments, and a share link whose page shows the state at the moment it is opened;
- a bell with updates about reports a person posted, voted on or commented on, and silent phone notes for Critical reports near their home area, severe official alerts for their district and posts by people they follow;
- public reporter profiles with a reliability tag and stars, follows, mute and block;
- official alerts copied from NDMA SACHET and hazard pins from GDACS, read only and clearly marked;
- a text check, flags from people, and one view only moderator account;
- a Low data view and an offline queue for weak networks;
- a Demo on made up data that runs the real rules.

Pinalert is unofficial and says so in the first time flow, in Settings, on the share page and on the laptop's Nearby page: it cannot send help, and anyone in danger should call 112.

## 2. Problem and opportunity

**The problem.** In a fast moving emergency people need to know what is true near them right now: which road is under water, which shelter is open, where the power is out. What they get is a stream of forwards and screenshots. Three things go wrong with them.

- **No corroboration.** A forward looks the same whether one person saw it or fifty did, and whether the sender was there or not.
- **No expiry.** A forward about a flooded underpass is still circulating hours after the road reopened. Research on the Boston Marathon misinformation found that corrections reached about 1 in 44 of the people the false claim reached (PROJECT-NOTES.md).
- **No place.** Official warnings exist, and NDMA SACHET carries IMD, CWC and state authority alerts, but they speak for a district or a state. They cannot say that a particular street is flooded.

**The opportunity.** The people best placed to say whether a report is true are the people standing near it. If confirming is one tap for an honest neighbour, and every extra confirmation costs a liar a verified email account plus a claimed location, then a plain sentence such as "Confirmed by 3 people at different spots." becomes worth trusting. The same counts can make reports fade when nobody confirms them any more, so the feed reflects the present instead of the morning.

**Why now and why this shape.** Most people in an emergency open links, not app stores, so a website that installs like an app reaches them with one set of screens. Free tiers now cover everything needed: a persistent free Postgres, free vector map tiles, free transactional email over HTTPS and free web push. SMS is the exception: no phone code provider has a free tier at real volume, and the cheap route in India needs DLT sender registration (PROJECT.md, Key Decisions), so sign in uses email.

## 3. Goals and non goals

### Goals for version 1

1. **A count a reader can trust.** Every report shows, in plain words, how many people at different spots nearby confirmed and disputed it, whether it is still current, and how its reporter's earlier reports turned out.
2. **Hard to fake cheaply.** One account counts once per report, one spot counts once, a vote must be cast within 1 km, and every extra spot costs a verified email account plus a claimed location. The limits that remain, such as a faked location, are written down in docs/TRUST-MODEL.md rather than hidden.
3. **True now, not this morning.** Reports fade unless people at new spots confirm them again, under a hard cap. People can mark a report resolved. Finished reports stay visible as labelled history for 7 days.
4. **Works on a weak phone connection.** A phone first layout, a Low data view, an offline queue that sends saved reports when the signal returns, and silent phone notes for what matters most.
5. **Safe and honest.** A text check on what people post, flags, a moderator, a Disclaimer and a Policy, official alerts with their source and their age, and nothing that claims more than the feed can back.
6. **The same product on phone and laptop.** Every feature exists on both; only the placement differs.
7. **Free to run.** Free tiers only for hosting, maps, email, push, search and alerts.

### Non goals for version 1

- **Arranging help.** No rescue requests, safe check ins, needs and offers, responder claims or triage. Phase 6, which held them, was removed on 2026-10-16: Pinalert informs people that something is happening and does not arrange help.
- **Being an official channel.** It copies official alerts and says so; it never replaces 112 or the state disaster management authority.
- **App store apps.** It stays a website that installs like an app (decided 2026-10-17).
- **Anonymous posting.** Replaced on 2026-09-10 by required accounts.
- **Sign in by phone number or SMS.** Rejected on cost and DLT registration.
- **Photos on reports, live updates over websockets, and a multi language interface.** Deferred. The screens are in English; the text check also reads Hindi, Telugu, Tamil and Hinglish.
- **Proof against faked locations.** Client coordinates cannot be verified. The trust model raises the cost of faking and documents the rest.
- **Burst and brigading detection.** Named as a dependency (TRUSTX-03) and not built.

## 4. Users

### Personas

| Persona | Situation | What they need from Pinalert |
|---|---|---|
| **The resident** | Lives in the affected area, on a phone with a patchy connection, during a flood | See what people near them confirmed recently, post what they see in under a minute, confirm or dispute what they pass |
| **The relative far away** | Has family in the affected district and is following from another city | Read the map and the official alerts, follow a reporter they trust, share a report link; they cannot vote from far away, but they can comment |
| **The group admin** | Runs a neighbourhood or family WhatsApp group | Check a report before forwarding it, and forward a link whose page shows the state when it is opened, not a frozen screenshot |
| **The regular reporter** | Posts often during the monsoon | A record that shows: a reliability tag, stars, followers |
| **The moderator** | One view only account, used only for moderating | Lists of flagged and held reports and comments, a way to keep, remove or restore with a reason and a short message, and a history of decisions |
| **The operator** | Runs the deployment (me) | Free tiers only, clear settings that refuse to start when wrong, honest feed status, documents a reviewer can check against the code |

### Jobs to be done

- When water is rising on my street, I want to tell people nearby from my phone in under a minute, so they can avoid it.
- When I pass a place someone reported, I want to confirm or dispute it with one tap, so the next reader knows whether to trust it.
- When I am deciding whether to go out, I want to see what people near me confirmed recently, so I do not act on a stale forward.
- When someone forwards a report, I want to open a link that tells me whether it is still true right now.
- When a Critical report or a severe official alert covers my home area, I want a silent note on my phone, so I know without watching the site.
- When I post often, I want my record to show, so people trust my next report.
- When a post is abusive or false, I want to flag it and have someone look.
- When the signal is bad, I want to write my report anyway and have it sent when the signal comes back.

## 5. Research

Before the build, on 2026-09-05, I researched the product space and the stack. The full findings are in [PROJECT-NOTES.md](./PROJECT-NOTES.md) and [`.planning/research/`](./.planning/research) (SUMMARY.md, FEATURES.md, PITFALLS.md, ARCHITECTURE.md and STACK.md). Later phases added their own research files in each phase folder.

**What was studied.**

- Analog products: Citizen, Waze, Ushahidi, PulsePoint, Google Crisis Response and Facebook Safety Check.
- Trust mechanisms: X Community Notes, Waze's split confidence and reliability scoring, Wikipedia Pending Changes and ClueBot NG.
- Past floods and cyclones in India: the Kerala floods of 2018 (including the keralarescue.in volunteer code and a study of about 45,000 logged rescue requests), the Chennai floods of 2015, Cyclone Fani in 2019, and the Assam floods with Banpani.org.
- Standards: the OASIS Common Alerting Protocol (CAP) 1.2.
- The stack, checked against the Go module proxy and the npm registry, and the free tiers of the hosting options.

**What the research changed.**

| Finding | Source | What Pinalert does |
|---|---|---|
| Single source rumours spread unchecked; three deployments (Ushahidi in Kenya 2008, Banpani.org in Assam, Wikipedia Pending Changes) converged on the same fix | PROJECT-NOTES.md, research/FEATURES.md | A new report is Provisional, dimmed and labelled Unconfirmed, until people at 2 different spots confirm it. Critical reports skip the gate. |
| Ten confirmations from one building should not read as ten; agreement from different directions should (the idea behind X Community Notes' bridging based ranking) | PROJECT-NOTES.md | Count distinct map cells, not votes, with one current vote per account |
| Waze keeps incident confidence apart from reporter reliability | PROJECT-NOTES.md | Two signals on every report: a fast "still current" score and a slow reporter reliability score |
| Corrections reach a small fraction of the original audience | PROJECT-NOTES.md (Boston Marathon study) | The share link opens a page that shows the current state; the link preview carries no count |
| A shareable card with a count baked into the picture defeats any later correction | research/PITFALLS.md, pitfall 12 | No count or "verified" claim in a preview or a picture |
| Cyclone Fani moved about 1.5 million people to 9,177 shelters in about a day | research/FEATURES.md | Shelter open reports carry a capacity status (Available, Limited, Full, Closed) and an optional headcount |
| In India many phones share one carrier IP address (CGNAT) | research/PITFALLS.md, pitfall 3 | Every limit is keyed on the account; limits by network address are only a loose backstop |
| Self declared "critical" is an unaccountable bypass | research/PITFALLS.md, pitfall 9 | Critical skips the confirmation gate but never the text check, and has a posting allowance of its own (5 at once, then 1 every 5 minutes); one reporter's Critical reports can reach phones at most 3 times an hour |
| Geohash precision can suppress honest agreement or count a crowd person by person | research/PITFALLS.md, pitfall 10 | Precision 7, chosen by a seeded witness simulation (docs/TRUST-MODEL.md, "Why 7") |
| A tally updated by read then write loses votes under concurrency | research/PITFALLS.md, pitfall 2 | An append only vote log is the truth; counts are computed on read, with concurrency tests |
| Background Sync has no Safari or iOS support | research/STACK.md | The offline queue is IndexedDB plus a retry when the browser comes back online |
| iPhone web push works only for a site added to the Home Screen, iOS 16.4 or later | research/STACK.md | Install steps box after sign up in a Safari tab, and the alerts ask inside the installed app |
| Render's free Postgres expires after 30 days | research/STACK.md | The database is on Supabase's free Postgres |
| Google's Perspective API shuts down on 2026-12-31 | research/STACK.md | Not used. OpenAI's moderation service was the plan; the default is now Pinalert's own word check |
| IMD's own APIs need a key or an allow listed address; NDMA SACHET publishes an open RSS of CAP alerts | PROJECT.md, Key Decisions (2026-10-03) | SACHET is the primary official source, GDACS second |
| India's IT Rules 2021 apply to a public intermediary; research confidence on how is low | research/PITFALLS.md, pitfall 8 | A Disclaimer and a Policy, and a lawyer or mentor read before any wide promotion |
| Demo or seed data can be mistaken for real reports | research/PITFALLS.md, pitfall 7 | The Demo is marked on every screen, row and card, and its alerts name made up issuers |

**What research could not settle.** The research rated its own confidence medium to high overall, low on the legal question. Two numbers had no benchmark before launch: the geohash precision (settled in Phase 3 by simulation) and the moderation thresholds (still starting values; real calibration needs real traffic and moderator decisions, docs/MODERATION.md).

## 6. Product principles

1. **One rule, in one place.** Whether a report shows, and how, is decided by one pure function, `Resolve`, on every read path: feed, map, report page, share page, profile, bell and phone. The browser holds no threshold, rule or trust wording of its own; the server writes every word of the trust card.
2. **Count spots, not votes.** One account counts once, one map cell of about 150 m counts once, and only votes from within 1 km count.
3. **Say what the count cannot do.** A spoofed location defeats the spot rule and the distance rule. The docs say so plainly, and no screen claims a report is "verified".
4. **Never bury an emergency.** A Critical report shows at once, disputes cannot hide it, and flags put a Being checked mark on it instead of hiding it. A mute never hides a report. The one exception is a person's own choice: a block hides the blocked person's reports from the person who blocked them, and nobody else.
5. **Never say more than the feed.** A phone note, a bell row or a share preview carries no number that can go stale and reads "Not confirmed yet." until people nearby confirm the report.
6. **Few notes, silent, never piled up.** The bell is the default place for updates. Only Critical reports near the home area, severe official alerts for the district and posts by people a person chose to be notified about reach a phone, and every note asks for no sound and no vibration.
7. **Phone first, the same everywhere.** I judge every screen at phone width first. Phone and laptop have the same features; only the placement differs.
8. **Ask in the flow, not in Settings.** People are asked where they are, with what the feature does; Settings is for changing your mind.
9. **Calm and few words.** Plain sentences, real buttons, no decoration that competes with the information.
10. **Unofficial, and honest about it.** Official alerts are copied with their issuer and their age. When a feed cannot be checked, the page says so instead of saying all is clear.
11. **Free only.** No paid map, email, SMS or moderation service is needed to run it.

## 7. The experience

**Where things are.** One breakpoint, at 900 pixels, decides between the phone and the laptop layout; the features are the same.

- **Phone.** A bottom bar with Nearby, Official alerts, Report and Profile. A top bar with the page title (on Nearby, the search box), the bell and a gear that opens Settings.
- **Laptop.** One top bar: the Pinalert wordmark, Nearby, Official alerts and Profile, then Post a report, the search box on Nearby, the bell, the light and dark button and a gear menu with Settings and Log out.
- **My activity** is reached from Settings and from See all updates in the bell.

### Journey 1: Signing up

1. The sign in page shows a turning Earth and two tabs, Create account and Sign in. Under the card: Try the demo, Low data view, Disclaimer and Policy.
2. Create account takes an email and a password of at least 8 characters, then the 6 digit code from an email. Resend is offered after 45 seconds.
3. The first time flow has four steps. Welcome has three cards, one of them "Pinalert cannot send help." The Disclaimer and Policy step can only be agreed to after reading to the end. Your location offers Allow location or Not now. About you needs a username, a name and a home area.
4. One ask follows: "Get alerts for critical reports near {home area}?" In an iPhone Safari tab that is not installed, the steps to add Pinalert to the Home Screen show instead, because an iPhone only delivers notes to the installed app.
5. Nearby opens.

### Journey 2: Checking what is happening nearby

1. Nearby shows the map and the list around the reader. On a phone the list is a sheet over the map with three heights.
2. The list runs Critical, Medium, then Low, newest first. Disputed reports come last, each marked "Disputed: may not be true".
3. Show narrows it to Confirmed or Disputed, or to Only Reliable reporters (Critical reports always stay). Chips on the map narrow it by category.
4. A Severe or Extreme official alert for the district shows as one line at the top of the list.
5. A tap on a pin or a row opens the report card: the reporter's letter, name and @username, the severity and state, the words, the category, time and distance, the trust card and the votes. Open full report (laptop) or the full screen view (phone) adds the history and the comments.

### Journey 3: Posting during a flood

1. Report on a phone, or Post a report on a laptop, opens the form. The pin starts at the device's location. A place search or a tap on the map moves it.
2. Nine tiles (Flood, Earthquake, Traffic, Shelter open, Power out, Road blocked, Fire, Storm, Other), then Low, Medium or Critical, then a description of 10 to 280 letters.
3. Critical adds a box, "Someone in danger right now? Call 112 first, then post here.", with a call button, and an optional What is happening pick.
4. Post report. The text check runs first. Abusive text is refused, and the form stays open.
5. With no signal the report is saved on the device and sent when the connection returns. A strip offers Send now, Edit and resend, and Discard.
6. At the posting limit the form says how long to wait and offers Send after the wait.

### Journey 4: Confirming as a neighbour

1. A person near a report opens it. Confirm and Dispute take the device's location. From more than 1 km away the card says "Too far to vote. You need to be within 1 km of this report."
2. The trust card changes at once. The second spot to confirm lifts the Unconfirmed label: "Confirmed by 2 people at different spots."
3. Changing a vote waits one minute, shown as a running timer.
4. Mark resolved asks first and leaves an Undo for 8 seconds. Afterwards a star box may ask once to rate the reporter, with Skip.
5. The reporter, or people at 2 spots, can reopen a resolved report.

### Journey 5: Hearing about changes

1. Posting, voting on or commenting on a report follows it in the bell. The bell shows changes ("Now confirmed", "Now disputed", "Marked resolved", "Fades in about an hour"), comments and replies, likes, new followers and messages about your own posts. Stop updates mutes one report.
2. With Alerts on this device switched on, a phone gets a silent note for three things only. These are a Critical report within the chosen distance of the home area, a severe official alert for the home district, and a post by someone the person follows with Notify me on.
3. A note reads "Not confirmed yet." until people nearby confirm the report. On Android and desktop browsers it then updates in place.

### Journey 6: Forwarding to a group

1. Share opens a window with WhatsApp and Copy link.
2. The link opens a public page with no sign in. It shows the category, the area, the words and the state at the moment it is opened, then "Sign in to see more".
3. The WhatsApp preview says only "Open to see if this is still true right now", so a forward never carries a count that has gone stale.

### Journey 7: A weak connection

1. Low data view in Settings opens a text only page with no map, refreshed every 60 seconds. The Low data view button on the sign in page makes it the page this device opens after sign in. The device keeps opening it until it is switched back.
2. It lists active reports with their trust lines, Confirm, Dispute and Flag, and a plain report form. The offline queue works there too.

### Journey 8: Trying it first

1. Try the demo, on the sign in page or the Welcome step, opens the Demo without an account.
2. A guided tour plays by itself. It posts a practice report, lets pretend neighbours confirm it, votes, opens the history and comments, marks a report resolved, and visits the bell, Official alerts, Profile, Settings and My activity. Stop ends it and Watch tour plays it again.
3. Every Demo page carries "Demo. Nothing here is real." Nothing is saved.

### Journey 9: Following a reporter

1. A name on a report, or a search starting with @, opens a profile. It shows the stars, followers and following, the tag, member since, the home area and the last 30 days of reports.
2. Follow, then the Notify me bell, for a note when that person posts.
3. More holds Mute, Remove (for a follower) and Block. Mute stops notes and hides nothing. Block hides their reports and comments from you and ends follows both ways.

### Journey 10: Moderating

1. The moderator account signs in to the moderator screen, a menu of lists. They are: Flagged reports, Flagged by word check, Flagged comments, Review, Not checked yet, Removed, History, Find a report and Ratings.
2. Items open one at a time. Each shows the words, why it is there, and who posted and who flagged it. The moderator can Keep, or Remove with one of five reasons, and can add a message to the author.
3. The author sees the outcome in the bell and can ask for review up to 3 times. The moderator answers with Restore or Keep removed.

## 8. Functional requirements

The numbers behind these rows are in [section 9](#9-business-rules).

### 8.1 Accounts and sign in

| ID | Requirement | Priority | Status |
|---|---|---|---|
| ACC-01 | An account is an email and a password. The email is proved once at sign up with a typed 6 digit code; no email carries a link. | P0 | Built |
| ACC-02 | Anyone can sign up. Codes reach every address only once a sending domain is verified with Resend and set as `RESEND_FROM`; until then only the Resend account owner's address receives them. | P0 | Launch |
| ACC-03 | Forgot password works in two steps, the typed code and then a new password. A reset ends every older session. | P1 | Built |
| ACC-04 | Every answer, limit and timing is the same whether or not an address has an account. | P1 | Built |
| ACC-05 | Log out asks first. Log out of all devices ends every session of the account. | P1 | Built |
| ACC-06 | An account is needed to see the feed. The Demo, the Disclaimer, the Policy and a shared report page are open without one. | P0 | Built |

### 8.2 First time flow and home area

| ID | Requirement | Priority | Status |
|---|---|---|---|
| FIRST-01 | Four steps before first use: Welcome, Disclaimer and Policy (Agree only after reading to the end), Your location, About you. | P0 | Built |
| FIRST-02 | About you requires a username, a name and a home area, with no Skip. The username is public on every report and comment. | P0 | Built |
| FIRST-03 | The home area is picked with the place search and stored only as a cell of about 5 km, never a street or a point. | P1 | Built |
| FIRST-04 | After step 4, one ask about alerts, or the Home Screen steps in an iPhone Safari tab. | P1 | Built |
| FIRST-05 | When the Disclaimer or the Policy changes, everyone agrees again at step 2. | P1 | Built |

### 8.3 Posting a report

| ID | Requirement | Priority | Status |
|---|---|---|---|
| POST-01 | A report needs a place (device location, a place search or a tap on the map), one of 9 categories, a severity and a description of at least 10 letters. A report without coordinates is refused, never placed at 0,0. | P0 | Built |
| POST-02 | Shelter open requires a capacity status and takes an optional headcount. | P1 | Built |
| POST-03 | Critical shows the call 112 box and an optional What is happening pick. | P1 | Built |
| POST-04 | The text check runs before a report shows. A refusal gives the reason, for example "This text looks hateful, so it can't be posted. Reword it and try again." | P1 | Built |
| POST-05 | A report posted with no connection is saved on the device for that account and sent when the browser is back online, with a retry every 30 seconds while the page is open. Votes and flags are never saved for later. | P1 | Built |
| POST-06 | At the posting limit the form says how long to wait and can send the report after the wait. | P1 | Built |
| POST-07 | Photos on reports. | P2 | Later |
| POST-08 | Rescue needed as a category for new reports. | P0 | Removed 2026-10-16 |

### 8.4 Nearby: map and list

| ID | Requirement | Priority | Status |
|---|---|---|---|
| NEAR-01 | The map and the list show live reports around the reader, refreshed every 30 seconds. They run Critical, Medium, Low, newest first, with disputed reports last and labelled. | P0 | Built |
| NEAR-02 | A phone shows the list as a sheet over the map; a laptop shows it beside the map. | P0 | Built |
| NEAR-03 | Show: All, Confirmed, Disputed, and Only Reliable reporters, which always keeps Critical reports. | P1 | Built |
| NEAR-04 | Category chips (All, Flood, Traffic, Shelter, Power) hide nothing until tapped. | P2 | Built |
| NEAR-05 | One search box finds places in India around the reader (a far city when its name is typed) and up to 5 people by username, listed above the places. | P1 | Built |
| NEAR-06 | Tapping a row or a pin opens the report: the reporter, the category, the severity, the words and the trust card, with Confirm, Dispute, comments and Share. Stop updates (for people who posted or voted on it) and Flag are small controls on the report, and rows of a More menu in the laptop's map bubble. | P0 | Built |
| NEAR-07 | Rows and pins fade with age, and a report leaves Nearby when it fades or is resolved. | P0 | Built |

### 8.5 Confirm, dispute and the trust card

| ID | Requirement | Priority | Status |
|---|---|---|---|
| TRUST-01 | Confirm and Dispute only from within 1 km, using the device's location at the moment of voting. Refusing location means no vote. | P0 | Built |
| TRUST-02 | One current vote per account per report. Changing it waits one minute. Nobody confirms or disputes their own report. | P0 | Built |
| TRUST-03 | Counts are distinct spots, computed from the vote log on every read. | P0 | Built |
| TRUST-04 | The trust card lists the status, confirmations, disputes, the still current word and the reporter's tag, each with a glyph. The server writes every word. | P0 | Built |
| TRUST-05 | A vote's answer carries the new trust card, so the card changes at once. | P1 | Built |
| TRUST-06 | After Mark resolved, a star box lets an eligible voter rate the reporter. | P2 | Built |
| TRUST-07 | Detecting bursts of coordinated votes. | P1 | Later |

### 8.6 Visibility, fading and resolving

| ID | Requirement | Priority | Status |
|---|---|---|---|
| VIS-01 | One function decides every surface, in this order: Withheld, Retracted, Live for Critical, Hidden, Provisional, Live. | P0 | Built |
| VIS-02 | A new report is Provisional, dimmed and labelled Unconfirmed, until 2 spots confirm it. Critical shows at once. | P0 | Built |
| VIS-03 | Disputes from 2 or more spots that outnumber the confirming spots move a report to Disputed. A Critical report is never hidden this way. | P0 | Built |
| VIS-04 | A report fades at its stored time, checked on every read. Confirmations from new spots extend it up to the cap. | P0 | Built |
| VIS-05 | The reporter, or people at 2 spots, can Mark resolved or Reopen. A mistaken Mark resolved can be taken back twice. | P1 | Built |
| VIS-06 | A finished report stored as Rescue needed shows only an approximate place and no words. | P1 | Built |

### 8.7 My activity and history

| ID | Requirement | Priority | Status |
|---|---|---|---|
| ACT-01 | My activity has five parts: Updates, Confirmed, Disputed, Marked resolved and Ended. | P1 | Built |
| ACT-02 | Ended lists reports near the reader that were resolved or faded in the last 7 days, grouped as Resolved and Expired, each saying how it ended. | P1 | Built |
| ACT-03 | When nothing is active nearby, Nearby says so and links to Ended. | P2 | Built |
| ACT-04 | Replaying the last 24 hours on a time slider. | P2 | Later |

### 8.8 Report page and comments

| ID | Requirement | Priority | Status |
|---|---|---|---|
| PAGE-01 | The full report sits beside the map on a laptop and fills the screen on a phone. It has the card and its history: posted, confirmed, disputed, resolved, reopened and faded, naming no voter and no place. | P1 | Built |
| PAGE-02 | Comments with one level of replies, up to 280 letters each, screened by the text check. A thumbs up like with a count. The reporter's comments are tagged Reporter. | P1 | Built |
| PAGE-03 | Comments are open while the report is active or disputed. They stay readable for 7 days after, or 30 through a profile. | P1 | Built |
| PAGE-04 | A person can delete their own comment, and Flag or Block on someone else's. | P1 | Built |

### 8.9 Sharing

| ID | Requirement | Priority | Status |
|---|---|---|---|
| SHARE-01 | Share makes a link with a random token, for WhatsApp or to copy. | P1 | Built |
| SHARE-02 | The public page shows the category, a coarse area, the words, a status word and the trust sentence as they are when opened. It never shows a name, a comment, a distance or the exact place. | P1 | Built |
| SHARE-03 | The link preview carries no count and no claim. | P0 | Built |

### 8.10 Updates, the bell and phone notes

| ID | Requirement | Priority | Status |
|---|---|---|---|
| NOTE-01 | The bell shows the newest 10 rows with an unread count and refreshes every 30 seconds. Each row can be removed, or all at once with Clear all. | P1 | Built |
| NOTE-02 | Bell rows cover changes on reports you posted, voted on or commented on; comments, replies and likes; new followers; posts by people you follow; Reliable reporter posts near the home area; and the text check and moderator outcomes for your own posts. | P1 | Built |
| NOTE-03 | Stop updates mutes one report. | P1 | Built |
| NOTE-04 | Alerts on this device sends silent phone notes for Critical reports within 1, 2, 5 or 10 km of the home area, severe official alerts for the home district, and posts by people with Notify me on. | P1 | Built, needs a setting (`VAPID_PUBLIC_KEY`, `VAPID_PRIVATE_KEY`) |
| NOTE-05 | Every note is checked against `Resolve` again at send time. It says "Not confirmed yet." until people confirm the report, and updates in place where the platform allows. | P0 | Built |
| NOTE-06 | Caps per person, per reporter and per report, as in section 9. | P1 | Built |
| NOTE-07 | Email digests of updates. | P2 | Later |

### 8.11 Profiles, stars, follows, mute and block

| ID | Requirement | Priority | Status |
|---|---|---|---|
| PEOPLE-01 | Every account has a public profile: letter disc, username, name, stars, followers and following, tag, member since, home area and the last 30 days of reports. | P1 | Built |
| PEOPLE-02 | A finished report on a profile shows a rough area of about 5 km and a date, and opens with its comments. | P1 | Built |
| PEOPLE-03 | Anyone can follow any live account, and switch on Notify me for up to 50 of them. | P2 | Built |
| PEOPLE-04 | Followers and Following are public pages with a search. A person can remove one follower, or all of them. | P2 | Built |
| PEOPLE-05 | Mute stops the Reliable reporter and follow notes about a person's posts and hides nothing. Block hides that person's reports and comments from you, ends follows both ways and hides your profile from them. Neither is told. | P1 | Built |
| PEOPLE-06 | Stars come from report outcomes, mixed half and half with tapped stars once 5 raters at different spots have rated. The profile shows stars from the first rating, with the count. | P2 | Built |
| PEOPLE-07 | Edit profile changes the username (once in 7 days), the name and the home area. | P1 | Built |
| PEOPLE-08 | Opt in profiles, and following only Reliable reporters. | P2 | Removed 2026-12-01 and 2026-12-02 |

### 8.12 Official alerts and GDACS

| ID | Requirement | Priority | Status |
|---|---|---|---|
| OFF-01 | The Official alerts page lists SACHET alerts in force. Each alert sits in one group, in this order: Where you are (the reader's district), Your home area, "Across" with the reader's state, "Across" with the home state when it differs, and Could not be placed on a map. Each shows its level, the alert, who issued it, when, until when, and its source. | P1 | Built |
| OFF-02 | The page states the feed's status honestly: Last checked, a stale notice after 30 minutes, unavailable after 6 hours. It never says there are no alerts when it could not check. | P0 | Built |
| OFF-03 | A one line banner on Nearby for a Severe or Extreme alert that names the district, or an Extreme alert for the state, shown only while the feed is fresh. | P1 | Built |
| OFF-04 | GDACS hazards show as flat pins marked GDACS with a read only card, only while that feed is fresh, and are listed on Official alerts for the reader's district. They never raise the banner or a phone note. | P2 | Built |
| OFF-05 | Silent phone notes for severe official alerts for the home district. | P1 | Built, needs a setting (the VAPID keys) |
| OFF-06 | An outside cron refreshes the feeds every 10 minutes through a token protected route. | P1 | Built, needs a setting (`OFFICIAL_REFRESH_TOKEN`, `PINALERT_BASE_URL`) |

### 8.13 Demo

| ID | Requirement | Priority | Status |
|---|---|---|---|
| DEMO-01 | The Demo runs the real rules on a practice copy of the 2024 Vijayawada floods. It needs no account and writes no cookie and no database row. | P1 | Built |
| DEMO-02 | A guided tour plays on a fresh visit, with Next, Stop and Watch tour. | P2 | Built |
| DEMO-03 | Visitors practise posting, voting, commenting and the bell. Pretend neighbours confirm the practice report. | P1 | Built |
| DEMO-04 | Every Demo page, row and card is marked. Its sample official alerts name made up issuers starting with "Sample". | P0 | Built |

### 8.14 Moderation

| ID | Requirement | Priority | Status |
|---|---|---|---|
| MOD-01 | A text check runs on reports, comments, usernames, names, flag notes and moderator messages. The built in word check is the default (English, Hindi, Hinglish, Telugu, Tamil). | P1 | Built |
| MOD-02 | OpenAI's moderation service as the text check instead. | P2 | Built, needs a setting (`OPENAI_API_KEY`) |
| MOD-03 | Flag with one of five reasons and a note, which only Something else requires. Flags from 3 spots hide a report for review, or mark a Critical one Being checked. | P1 | Built |
| MOD-04 | One view only moderator account and its screen. Everyone else gets a plain 404. | P1 | Built, needs a setting (`MODERATOR_EMAILS`) |
| MOD-05 | Keep; Remove with one of five reasons; Restore; Keep removed. Each can carry an optional message to the author. History is kept by India day. | P1 | Built |
| MOD-06 | The author is told in the bell and can ask for review up to 3 times. | P1 | Built |
| MOD-07 | The moderator can remove abusive star ratings, one at a time or every rating by one rater. | P2 | Built |

### 8.15 Low data view and offline queue

| ID | Requirement | Priority | Status |
|---|---|---|---|
| LOW-01 | A text only page with no map, under a byte budget, refreshed every 60 seconds. | P1 | Built |
| LOW-02 | It lists active reports with their trust lines, with Confirm, Dispute and Flag, and a plain report form. | P1 | Built |
| LOW-03 | The choice sticks to the device for a year and can be switched back. | P2 | Built |
| LOW-04 | The offline queue (POST-05) works on both views. | P1 | Built |

### 8.16 Settings, legal pages and deletion

| ID | Requirement | Priority | Status |
|---|---|---|---|
| SET-01 | Settings has five sections. Activity holds My activity. Notifications holds the device switch and the distance. People and reports holds muted reports, muted people and blocked people. About Pinalert holds the install row, Disclaimer, Policy and Low data view. Account holds Log out, Log out of all devices and Delete my account. | P1 | Built |
| SET-02 | The Disclaimer and the Policy are open to everyone. They list the emergency numbers (112; 100, 101 and 108; 1070 and 1077), which host settings can change. | P0 | Built |
| SET-03 | A contact line on the legal pages. | P1 | Built, needs a setting (`CONTACT_EMAIL`) |
| SET-04 | Delete my account anonymises the account, as in section 10. | P1 | Built |
| SET-05 | A light and dark button on laptops. Phones follow the device. | P2 | Built |

### 8.17 Installable app

| ID | Requirement | Priority | Status |
|---|---|---|---|
| APP-01 | A manifest and a service worker let the site install to a Home Screen or a Dock and open in its own window. | P1 | Built |
| APP-02 | Install help where it matters: the iPhone steps after sign up and in Settings, Add to Dock in Mac Safari, and Install app where the browser offers it. | P2 | Built |
| APP-03 | The service worker handles push only and caches no pages. The report queue lives in the page. | P1 | Built |

### 8.18 API and docs

| ID | Requirement | Priority | Status |
|---|---|---|---|
| API-01 | The pages use the same JSON API that is documented as Swagger 2.0 at `/swagger/index.html`, and a test checks the reference against the routes. | P1 | Built |
| API-02 | A refusal names its field. Every 429 carries `Retry-After`. | P1 | Built |
| API-03 | Four docs set out the rules with their tests: TRUST-MODEL, MODERATION, OFFICIAL-ALERTS and PUSH. A test fails when the trust doc's constants drift from the code. | P1 | Built |

## 9. Business rules

Every number below is a named constant in the code, and the file is given so a reviewer can check it. Many of them are also guarded by `TestTrustModelDocMatchesCode`, which fails when docs/TRUST-MODEL.md and the code disagree.

### Trust and visibility

| Rule | Value | Where |
|---|---|---|
| Who may vote | Within 1 km of the report (haversine, Earth radius 6371 km) | `MaxVoteDistanceKm`, internal/service/geo.go |
| What counts as a spot | The server computed geohash of the voter's position at precision 7 (cells about 153 m tall and about 149 m wide at Chennai) | `voterGeohashPrecision`, internal/service/trust.go |
| Where a report is | Geohash precision 8 | `geohashPrecision`, internal/service/report.go |
| Confirmations needed to leave Provisional | 2 spots | `IndependentAgreementThreshold`, internal/service/visibility.go |
| When disputes hide a report | Disputes from at least 2 spots and more disputing spots than confirming spots; never for a Critical report | `Resolve`, internal/service/visibility.go |
| When a report is resolved | The reporter's own Mark resolved, or Mark resolved from at least 2 spots; reopened by the reporter or by 2 spots | `isRetracted`, internal/service/visibility.go |
| Take backs of a mistaken Mark resolved | At most 2 per report per account; the Undo on the message lasts 8 seconds | `UndoLimit`, internal/service/takeback.go; `TOAST_ACTION_MS`, web/static/js/app.js |
| Counter display | "0" to "99", then "99+"; sentences always carry the real number | docs/TRUST-MODEL.md, "The two counters" |
| Reporters rated per feed read | 200, nearest first | `MaxReporterAccountsPerRead`, internal/service/report.go |

### Lifetimes

| Rule | Value | Where |
|---|---|---|
| Normal life, Low and Medium | 8 hours | `defaultExpiry`, internal/service/report.go |
| Normal life, Critical | 24 hours | `criticalExpiry` |
| Longest life after confirmations from new spots | 24 hours after posting, 48 for Critical | `defaultExpiryCap`, `criticalExpiryCap` |
| Extension | The confirmation time plus the normal life, never earlier than the current fade time; one extension per new spot and per person; disputes, resolves and take backs never extend | `ExtendedExpiry`, internal/service/expiry.go |
| Ended history (Resolved and Expired) | 7 days, with a "last 24 hours" cut; 25 rows per group before Show more | `HistoryWindow`, `RecentWindow`, `HistoryGroupCap`, internal/service/history.go |
| Blur of a finished report stored as Rescue needed | Centre of a precision 6 cell (about 1 km), no text | `ApproxGeohashPrecision`, internal/service/coarsen.go |
| Blur of a finished report on a profile | Centre of a precision 5 cell (about 5 km) | `ProfileCoarsePrecision` |

### Still current score

| Rule | Value | Where |
|---|---|---|
| Window | The report's normal life divided by 4: 2 hours, or 6 hours for Critical | `CurrencyWindowDivisor`, internal/service/currency.go |
| Decay | 100 minus one point per started 1/25 of a window, from the age of the k-th most recent confirming spot (k is 2 plus the disputing spots inside the window) | `CurrencyPointsPerWindow` |
| Bands | 75 or more: Report up to date. 50 to 74: Report getting old. 49 or less: Report needs re-confirming | `UpToDateMinScore`, `GettingOldMinScore` |
| No score | Below 2 confirming spots; Critical reports then read Too early to tell | `buildCurrency` |

### Reporter reliability and stars

| Rule | Value | Where |
|---|---|---|
| Reports needed for a rating | 5 judged reports; fewer reads New reporter with no number | `ReliabilityMinJudged`, internal/service/reliability.go |
| Window and decay | Reports that ended in the last 90 days; weight halves every 30 days; the latest 30 judged reports; up to 100 read | `ReliabilityWindow`, `ReliabilityHalfLife`, `ReliabilityRowCap`, `ReliabilityHistoryReadCap` |
| Credits | Confirmed 1, contradicted 0, unconfirmed 0.25 | `UnconfirmedCredit` |
| Score | round(100 (n p + 1) / (n + 2)), in integers | `ScoreReliability` |
| Tags | 70 or more: Reliable reporter. 35 to 69: Mixed record. 34 or less: Unreliable reporter | `ReliableMinScore`, `MixedMinScore` |
| Stars | The score divided by 20, floored to one decimal; the Reliable bar is 3.5 stars. A profile shows stars from the first counted rating, with the count under them ("1 rating") | `StarsText`, `DisplayPoints`, internal/service/stars.go |
| Tapped ratings | One to five stars; count toward the tag only from 5 raters at different spots, then half the outcome score and half the tapped average; one star is worth 20 points | `MinRatersForStars`, `RatingPointsPerStar`, `CombinePoints` |
| Who may rate | An account that cast a confirm, dispute, resolve or reopen vote on one of that reporter's reports | docs/TRUST-MODEL.md, "Stars and tapped ratings" |
| Changing a rating | Once in 24 hours | `RatingChangeGap`, internal/service/ratings.go |

### Accounts and sign in

| Rule | Value | Where |
|---|---|---|
| Password | 8 to 128 characters, common passwords refused; argon2id with 19456 KiB, 2 passes, 1 lane; at most 3 hashes at once | `PasswordMinRunes`, internal/auth/policy.go; internal/auth/password.go |
| Email code | 6 digits, valid 5 minutes, 5 tries, one browser, works once | `CodeLifetime`, internal/mailer/mailer.go; docs/TRUST-MODEL.md, "Signing in" |
| New code | One per address every 45 seconds, 5 an hour per address | `ResendCooldown`, internal/service; docs/TRUST-MODEL.md |
| Forgot password confirm window | 5 minutes from typing the right code | `ResetConfirmWindow`, internal/service/credentials.go |
| Wrong passwords | 5 free tries per address, then a 5 minute lock that doubles up to 60 minutes; forgotten after 30 minutes without a failure | docs/TRUST-MODEL.md, "Signing in" |
| Email ceiling | 90 sends a day (UTC) in all, 20 kept for Forgot password; at most 15 in any 10 minutes, 5 of them kept; one sender may take 3 kept slots a day | `DefaultCeilingLimits`, internal/mailer/ceiling.go; SETUP.md, "Email delivery (Resend)" |
| Session | Cookie valid one year, HttpOnly, Secure, SameSite Lax; a new session id at every sign in | internal/session/cookie.go |
| Username | 3 to 20 lowercase ASCII letters, digits, underscores and full stops, at least one letter; names that look official are refused ("That name is kept for official use."), digit look alikes included; changeable once every 7 days | `UsernameMinLen`, `UsernameMaxLen`, `UsernameRenameGap`, internal/service/username.go |
| Name and home area | Name up to 60 characters; home area name up to 120; the home area is stored as a precision 5 geohash cell (about 5 km), never a street or a point | internal/service/profile.go |

### Reports and comments

| Rule | Value | Where |
|---|---|---|
| Categories a new report can use | Flood, Earthquake, Fire, Storm/Cyclone damage, Road blocked, Power outage, Shelter open, Traffic, Other | `PostableCategories`, internal/service/report.go |
| Retired category | Rescue needed, refused for new reports since 2026-10-16; stored ones keep their rules until they fade | `RescueNeededRetiredMessage` |
| Severity | Low, Medium, Critical | `Severities` |
| What is happening pick | Optional, Critical only: Water rising, People trapped, Fire, Building collapsed, Landslide, Medical emergency, Other | `Happenings` |
| Description | 10 to 1000 characters after trimming on the server; the post window stops at 280 | internal/api/handlers/reports.go, web/templates/report_form.html.tmpl |
| Shelter capacity | Required for Shelter open: Available, Limited, Full or Closed; optional headcount up to 100,000 | `CapacityStatuses`, `maxHeadcount` |
| Feed radius | 10 km by default, 0.1 km to 50 km | internal/api/handlers/reports.go |
| Refresh | Nearby, the bell and comments every 30 seconds; the Low data view every 60 seconds | web/static/js/app.js, web/templates |
| Comment | 1 to 280 characters, one level of replies, one like per account and comment; 50 comments a page | `CommentMaxRunes`, `CommentPageSize`, internal/service |
| Comments open | While the report is active or disputed | docs/TRUST-MODEL.md, "Comments and likes" |
| Share token | 22 characters from 16 random bytes (128 bits) | `ShareTokenLen`, internal/service/share.go |

### Moderation

| Rule | Value | Where |
|---|---|---|
| Gibberish (reports only) | One letter repeated 10 or more times, or fewer than two words of two or more letters | `GibberishRunLength`, internal/service/screening.go |
| Scores (OpenAI path) | Reject at 0.85 or more for hateful, harassing or sexual scores; borderline at 0.40 or more | `RejectScoreThreshold`, `BorderlineScoreThreshold` |
| Inline check deadline (OpenAI path) | 3 seconds, never retried inline | `InlineScreenTimeout` |
| Background retry | Every 30 seconds, 5 checks a sweep, 60 second lease, 8 second call; backoff from 30 seconds doubling to 1 hour, with jitter | internal/service/modworker.go |
| Flags that hide a report for review | Open flags from 3 different spots (precision 7); a Critical report gets the Being checked mark instead | `FlagHideThreshold`, internal/service/flag.go |
| Flag note | Up to 300 characters; required with Something else | `FlagNoteMaxChars` |
| Asks for review | At most 3 per removed report, one open at a time; note up to 200 characters | `ReviewAskLimit`, `ReviewAskNoteMaxChars`, internal/service/reviewask.go |
| Moderator message | Up to 280 characters, screened like a comment; required when the reason is Other | docs/MODERATION.md, "Messages to the author and History" |
| Moderator lists | 100 rows per report list, 200 for flagged comments; Removed covers the last 30 days; History shows one India day, up to 100 decisions | docs/MODERATION.md |

### Per account limits

Every bucket below is keyed on the account, never on the network address. "Burst" is how many at once, "refill" how fast one more comes back. The numbers are in cmd/server/main.go.

| Action | Burst | Refill |
|---|---|---|
| Reports that are not Critical | 8 | 1 per 15 minutes |
| Critical reports | 5 | 1 per 5 minutes |
| Votes (all five vote routes) | 20 | 1 per 15 seconds |
| Changing one vote on one report | 1 | 1 per minute, shown as a running timer |
| Flags | 10 | 1 per 2 minutes |
| Submit attempts | 20 | 1 per 6 seconds |
| Comments and replies | 6 | 1 per 20 seconds |
| Likes, unlikes and deleting your own comment | 30 | 1 per 3 seconds |
| Share links | 10 | 1 per 30 seconds |
| People reads (profiles, lists, search) | 60 | 1 per second |
| People actions (follow, block, mute, Notify me) | 20 | 1 per 3 seconds |
| Star ratings | 10 | 1 per 30 seconds |

A network backstop per action family runs only when `CLIENT_IP_HEADER` names the header the host sets, and is sized so that about 100 accounts behind one carrier address never meet it (docs/MODERATION.md, "Limits").

### Updates and notifications

| Rule | Value | Where |
|---|---|---|
| Alert distance from the home area | 1, 2, 5 or 10 km; 5 km until chosen | `AlertRadii`, `DefaultAlertRadiusKm`, internal/service/alertsettings.go |
| Bell | The newest 10 rows; the unread number shows up to 99 | `BellListSize`, `UnreadCountCap`, internal/service/updates.go |
| Change rows per hour | 10, the rest rolled into one "And N more changes" row | `UpdatesHourlyCeiling` |
| Reliable reporter rows | One per report per reader ever, one per reporter per reader per hour, 10 an hour; never older than one hour | `ReliableAlertsPerReporterPerHour`, `ReliableHourlyCeiling`, `ReliableBellLookBack` |
| Phone notes per person | 4 in a rolling hour; a Critical note is never held back but counts toward the 4 | `PushPerAccountPerHour`, internal/service/pushkinds.go |
| Critical reports per reporter that may notify | 3 in a rolling hour | `PushCriticalReportsPerReporterPerHour` |
| People notified per report | At most 2000, nearest first | `PushRecipientsPerReport` |
| Note lifetime | Up to 1 hour for Critical, 30 minutes for the rest; at most 4 tries | docs/PUSH.md, "How delivery works" |
| Official alert notes | 3 per account in a rolling 6 hours, 2000 people per alert, a life of up to 2 hours, never within 10 minutes of the alert's end | `OfficialPushPerAccountPer6Hours` and neighbours |
| Follows | Up to 200 people followed; Notify me on for up to 50 | `FollowingCap`, `NotifyFollowsCap` |

### Official alerts

| Rule | Value | Where |
|---|---|---|
| Fresh, stale, unavailable | Last good check within 30 minutes; up to 6 hours; older or never | `FreshWindow`, `StaleLimit`, docs/OFFICIAL-ALERTS.md |
| SACHET requests | At most once every 4 minutes; 3 CAP messages at once and 40 a run | docs/OFFICIAL-ALERTS.md, "How alerts are fetched" |
| GDACS requests | At most once every 15 minutes; a hazard stays 48 hours after the refresher last saw it current | `GdacsMinGap`, `GdacsEndedKeep`, internal/official/gdacs.go |
| Refresh triggers | An outside cron every 10 minutes (skipped until its address and token are set), a ticker every 5 minutes, and a background refresh when a read finds the last attempt over 10 minutes old | .github/workflows/official-refresh.yml, docs/OFFICIAL-ALERTS.md |
| Alert end | The CAP `expires` when it is valid and within 7 days; otherwise 6 hours after sending, shown as "Until about" | `FallbackLifetime`, `MaxLifetime` |
| Banner and phone rule | A Severe or Extreme alert that names the person's district, or an Extreme alert for their whole state | docs/OFFICIAL-ALERTS.md, "The banner and the phone" |

## 10. Non functional requirements

### Security

- **Passwords and codes.** Passwords are stored only as argon2id hashes. Email codes are stored only as keyed hashes, belong to one browser, work once and count each try before comparing. A sign in for an address with no account does the same work against a dummy hash.
- **No account enumeration.** Sign up, sign in, Forgot password and every limit answer the same bytes whether or not an address has an account; Create account on an existing address emails its owner instead of sending a code.
- **Sessions.** A new session id at every sign in, so a planted cookie never becomes a signed in one. A password reset ends every session of the account.
- **Cross site requests.** The eight sign in and code routes refuse cross site browser posts.
- **Network address.** Outside development the server will not start without `CLIENT_IP_HEADER`, the header the host sets for the visitor's address, picked with a canary check (SETUP.md).
- **Startup refuses bad settings.** A missing `SESSION_SECRET` or `RESEND_API_KEY`, a `BASE_URL` that is not https, a malformed contact or moderator address, a second moderator address, half a push key pair or a short refresh token each stop startup with a message that names the setting and never prints a secret.
- **Text never parsed as markup.** Every user and feed text reaches the page through text only sinks; `TestNoMarkupSinksAnywhere` fails the build if a markup sink appears. Pages use `html/template` escaping.
- **Pinned vendor scripts.** The map library and its bridge load from unpkg.com with subresource integrity hashes.
- **Outbound calls are bounded.** The SACHET client builds its CAP address from a digits only id on one fixed host and refuses redirects; GDACS links are kept only under `https://www.gdacs.org/`; push goes only to an allow list of push services.
- **Secrets.** Keys live in host settings, never in the repository, and are typed into a shell with a hidden prompt when needed (SETUP.md).

### Privacy

- **What others see.** A username, a name, a home area name on the profile, reports and comments. Never an email, an account id or a vote's place.
- **Votes and flags** are stored as a precision 7 cell only; the coordinates are never stored. The trust object, the history and the comment list carry no account id, email or cell, and tests scan the live responses for them.
- **Phone notes** carry the pick or the category, an area name and a distance measured from the home area (never from the device). `BuildPushText` has no input for the reporter's words, a name, a number, an address or a position.
- **Position for official alerts** is used for one answer and neither stored nor logged; the home area is a cell of about 5 km.
- **The share page** sets no cookie, writes no session row, carries `noindex` and `no-store`, and sends `Referrer-Policy: no-referrer`.
- **Finished reports** stored as Rescue needed are blurred to about 1 km with no text; finished reports on a profile are moved to the centre of a cell of about 5 km.
- **Accepted linkability.** Every profile is public since 2026-12-01, so a username is linked to its reports, and a finished report on a profile opens with its words and comments. I accepted this (docs/TRUST-MODEL.md, "Reporter profiles").
- **Deletion.** Delete my account anonymises the account in one transaction: the email, name, home area and password are wiped and the username is freed; every session ends; bell rows, mutes, alert settings, push devices, queued notes, follows, blocks and the ratings it gave and received are deleted; its comments lose their words. The reports it wrote and its votes stay, attributed to nobody, so the counts other people see do not change (internal/service/accountdelete.go). Nothing else is deleted automatically: there is no retention job (docs/MODERATION.md, "Retention").
- **No tracking.** The pages load no analytics or advertising script.
- **Moderation privacy.** With the built in word check nothing anyone types leaves the server. With `OPENAI_API_KEY` set, only the trimmed text goes to OpenAI, and the Policy says which check runs.

### Reliability

- **Expiry never depends on a job.** A report's fade is checked on every read against its stored fade time, so a sleeping host never shows a faded report as live.
- **A free host sleeps.** The workers (text check retry, comment check, official refresh, follow sweep, push dispatcher and senders) run inside the one server process. Once `OFFICIAL_REFRESH_TOKEN` and `PINALERT_BASE_URL` are set (a launch day step), the outside cron every 10 minutes keeps the host awake, which uses about 744 of Render's 750 free instance hours in a month. Until then the host sleeps when nobody visits.
- **Honest feed state.** Official alerts read fresh, stale or unavailable from the time of the last good check, and nothing reassuring is said unless the feed is fresh.
- **Delivery is at least once.** A crash between a push service accepting a note and the server marking it can send it twice; Android and desktop replace it in place, an iPhone may show it twice.
- **One instance.** Limits and the email counts live in memory, so a restart gives every account a fresh allowance and resets the day's email count. Running more than one instance needs a shared store first.
- **Migrations are a separate step** (`make migrate`), never run when the server starts.

### Performance

- **Nearby is one indexed query.** A bounding box on indexed latitude and longitude, then the haversine distance on the narrowed rows; `TestNearbyReportsUsesIndex` checks the plan on a real Postgres.
- **Batched reads.** A feed read makes one batched vote read and one reporter history read, and rates at most 200 reporter accounts.
- **Caps on reads that could grow:** history candidates (500 ended, 1000 open), the report history log (2000 rows), people lists (50 a page), follow fan out (500 per pass). The Nearby query itself has no row limit (section 16).
- **Low data view budget.** The Low data page and everything it links must stay under 779,264 raw bytes (`TestLowDataByteBudget`).
- **The word check** takes about 0.15 ms for 1000 characters on my Mac (`TestWordListSpeed`).

### Accessibility

- **Keyboard.** Map pins open with Enter or Space; Escape closes the card and focus returns to the pin.
- **Contrast.** Computed contrast tests cover badges in every age stage and theme, labels, chips, official levels and the sign in glass.
- **Touch targets.** Bar controls and public page controls are tested to meet 44 pixels.
- **Colour is never the only cue.** Each trust tone has its own glyph (check, dash, exclamation, cross), and severity shows by colour, shape and word.
- **Motion and forced colours.** Stylesheets honour reduced motion and forced colours.
- **Not checked by a person.** When Phases 3.1 and 3.2 closed on 2026-12-07 I waived the VoiceOver and High Contrast walk throughs everywhere, and when Phases 8 and 9 closed I waived the forced colours check (STATE.md). The automated contract tests above still run.

### Compatibility

- **Browsers.** Current Safari on iPhone and Mac, Chrome and Edge on Android and desktop, and Firefox. The vector map needs WebGL2; without it the map falls back to OpenStreetMap raster tiles.
- **Phone notifications.** Android and desktop browsers; an iPhone needs Pinalert added to the Home Screen (iOS 16.4 or later). Safari on a Mac and an iPhone get only the first note about a report, because Apple does not replace a shown note.
- **Offline queue.** IndexedDB with a retry when the browser comes back online, so it does not depend on Background Sync.
- **No build step.** Server rendered pages and plain JavaScript; the map library is pinned to `maplibre-gl` 5.24.0, the last line with a browser global build.

### Quality

- **Tests.** On 2026-12-09 the repository held 599 Go test files with 2960 top level `Test` functions (subtests not counted) and 84 browser script test files with 2290 `test(` cases, counted with grep.
- **CI.** Every push and pull request runs `go build`, `go vet`, the browser script tests and `go test` against a Postgres 16 service container.
- **Tests that need Postgres** read `DATABASE_URL`, apply the migrations and truncate every table they touch (internal/testutil/db.go), so they run only against a throwaway database (a Postgres 16 service container in CI), never one a server uses.
- **Docs that cannot drift.** `TestTrustModelDocMatchesCode` checks the constants table and every test named in docs/TRUST-MODEL.md; `TestSwaggerSpecCoversRoutes` checks the generated API reference.
- **Design rules as tests.** No long dashes in any user visible text or the generated API reference, and no pill shaped controls (web/design_rules_contract_test.go).
- **Phase gates.** Each phase was verified against its goal and walked by me before it closed (section 14).

## 11. Design and content guidelines

### Look

Pinalert should read as a serious emergency utility: neutral, restrained and credible, built for someone checking a situation quickly on a phone. It is not a social feed, a dashboard or a landing page. The look comes from my own reference pictures: Phase 3.4 rebuilt every screen from an approved clickable sketch, and later changes copied the pictures I pasted as drawn.

| Element | Rule | Where |
|---|---|---|
| Colour | A grayscale base. Colour is kept for severity: green for Low, amber for Medium, red for Critical, each with a light and a dark value. Severity always also shows as a word and a shape. | web/static/css/main.css |
| Type | The system font stack; sizes 12, 14, 16, 18 and 24 pixels; two weights, 400 and 600 | main.css tokens |
| Spacing | A 4 pixel scale: 4, 8, 12, 16, 24, 32, 48, 64 | main.css tokens |
| Targets | At least 44 by 44 pixels for every control | contract tests |
| Icons | The Lucide SVG set as masked icons; never an emoji | web/static/icons |
| Theme | Light and dark. A phone (narrower than 900 pixels) follows the device setting; a laptop also has a light and dark button in the top bar | web/static/css/chrome.css, app-bar.css |
| Map pins | A crowd pin is a round badge on a severity fill. A GDACS pin is a flat rectangle with the word GDACS and no severity colour, so the two are never told apart by colour alone | docs/OFFICIAL-ALERTS.md |

### House rules

These seven rules were set before the build and apply to every screen. The first two are enforced by tests.

1. No long dashes in any text a person reads, the generated API reference included.
2. No pill shaped controls.
3. No purple gradients or gradient heavy backgrounds.
4. No fake numbers, reviews or testimonials: every number shown is computed from real data.
5. No hero text.
6. No emoji used as icons.
7. No scroll triggered or showy animation; what motion there is honours reduced motion.

And the rules I added while testing:

- **Same features on phone and laptop.** Only the placement differs. I judge every screen at phone width first.
- **Real buttons.** Actions such as Mark resolved and Flag are buttons, never underlined text links.
- **Confirm boxes behave like a normal system alert.** No button is outlined when it opens, only its own buttons close it, and the page behind stays still.
- **Few words.** No subtitles that repeat the title, no hint text under simple options, no line that says the obvious.
- **Ask in the flow.** Features are offered where the person is, with what they do; Settings is only for changing your mind.

### Words

- **Plain and calm.** Short sentences, everyday words, no exclamation marks in trust or alert copy.
- **Count people, say spots.** "Confirmed by 3 people at different spots." Never "verified", never "places", never a count that is not backed by the vote log.
- **Not confirmed yet.** Any surface that can be read away from the feed (a phone note, a bell row, a share page) says "Not confirmed yet." until people nearby confirm the report, and a share preview carries no count at all.
- **Unofficial, every time.** The Welcome step says "Pinalert cannot send help." The laptop's Nearby page and the share page carry "Unofficial, not a government service. Pinalert cannot send help, it shows what people near you are seeing. Reports can sometimes be wrong. In danger, call 112." The Disclaimer opens by saying Pinalert is a free, unofficial app and not a government service, and Settings lists it as "Unofficial service, what it can and cannot promise". The phone leaves the strip off Nearby (Phase 3.4, D-30). The number comes from `EMERGENCY_PRIMARY`.
- **Official alerts keep their source.** Each names its issuer and its time, and the page says "Alerts are copied from NDMA SACHET and hazard events from GDACS. Pinalert is not an official channel."
- **Honest about feeds.** A stale or unavailable feed says so; no page ever says there are no alerts when it could not check.
- **Silent means silent.** No wording promises a sound or a buzz.
- **Same answer for everyone.** Refusals never reveal whether an email has an account or whether a profile exists.
- **English screens.** The interface is in English; the word check also reads Hindi, Telugu, Tamil and Hinglish.

## 12. System overview and data

### The pieces

| Piece | What it is |
|---|---|
| **Browser** | Server rendered pages (`html/template`) and plain JavaScript with no build step. The map is Leaflet 1.9.4 with MapLibre GL 5.24.0 drawing OpenFreeMap vector tiles, and OpenStreetMap raster tiles when the device has no WebGL2. A manifest and a service worker make the site installable and receive push notes. Saved reports wait in IndexedDB. |
| **Server** | One Go binary (`cmd/server`, Go 1.26.4 per go.mod) with the chi router. Handlers decode and encode; services in `internal/service` hold every rule, with the trust rules as pure functions (`Resolve`, `BuildVoteTally`, `BuildTrust`, `ClassifyOutcome`, `ScoreReliability`, `ViewOf`, `ClosureOf`, `MayNotifyAboutReport`); the store in `internal/store` is SQL only, generated by sqlc over pgx. |
| **Workers in the same process** | The text check retry and the comment check (every 30 seconds), the official alerts refresher (every 5 minutes and once at start), the follow sweep (every 5 minutes), and, when the push keys are set, the push dispatcher, the push sender and the official alert sender. |
| **Database** | PostgreSQL, on Supabase in production and Postgres 16 in CI. No PostGIS: plain latitude and longitude columns with geohash cells. The schema is 35 goose migrations, applied by a separate command (`make migrate`), never when the server starts. |
| **Hosting** | The site runs on Render's free web service at https://pinalert.onrender.com. GitHub Actions runs CI, and the official alerts cron every 10 minutes once its address and token are set. |
| **Other commands** | `cmd/migrate` (schema), `cmd/vapidkeys` (makes the push key pair), `cmd/mailcheck` (sends one sample code email), `cmd/modrecord` (records OpenAI fixture scores, optional), `cmd/buildareas` (builds the embedded district file), `cmd/seedprofiles` (made up people for the local preview, `make preview`). |

### Outside services

| Service | Used for | Notes |
|---|---|---|
| Resend | The four emails: the sign up code, the Forgot password code, and the two notices | Free tier, sent over HTTPS (Render's free plan blocks mail ports 25, 465 and 587); needs a verified domain to reach anyone but the account owner |
| Photon (komoot), then OSM Nominatim | Place search on the report form and the map | Photon first for close spellings; Nominatim when Photon fails, is slow or finds nothing; no key |
| Browser push services (Apple, Google, Mozilla, Microsoft) | Phone notes, through VAPID | Only an allow list of push hosts is accepted (docs/PUSH.md) |
| NDMA SACHET | Official alerts (IMD, CWC and state authorities) | The India alert list (RSS, or the HTML page it has served since 2026-12-03) and one CAP message per alert |
| GDACS | Hazard pins | Its SEARCH API, two small requests a refresh |
| OpenFreeMap, OpenStreetMap, unpkg.com | Map tiles and the map library | No key; the library is pinned with integrity hashes |
| OpenAI moderation | The text check, only when `OPENAI_API_KEY` is set | Off by default |

Built into the binary: the district boundaries (783 shapes, compiled by Datameet and ramSeraph from the Local Government Directory), 85 NASA Blue Marble pictures for the turning Earth on the sign in page, the word lists of the text check, and the Demo's seed places.

### Data

| Area | Tables | Notes |
|---|---|---|
| Identity | `accounts`, `sessions`, `auth_codes`, `auth_throttles`, `email_cooldowns` | An account is an email, a password hash, a username, a name and a home area cell; codes are stored only as keyed hashes |
| Reports and trust | `reports`, `votes` | `votes` is append only: one row per vote with the account, the kind, the value and the voter's precision 7 cell, never coordinates. Every count is computed from it on read. `reports.expires_at` is the one fade time every reader uses. |
| Moderation | `moderation_checks`, `report_flags`, `moderation_actions`, `moderation_action_messages`, `report_review_asks` | Audit rows hold no report text; a flag stores only a place cell |
| Comments | `comments`, `comment_likes`, `comment_flags`, `comment_moderation_actions`, `comment_moderation_action_messages` | |
| Updates and notes | `updates`, `update_cursors`, `report_mutes`, `account_alert_settings`, `push_subscriptions`, `push_outbox`, `push_report_progress`, `official_push_outbox` | The worker builds a note's words from the current facts at send time, and skips a note that is no longer right |
| People | `account_follows`, `person_blocks`, `person_mutes`, `profile_ratings` | A follow that ends keeps its end time and reason |
| Official | `official_feed_status`, `official_alerts`, `official_alert_areas`, `official_hazards` | Kept apart from reports, votes and every crowd number |

### How a vote flows

1. The browser takes a fresh enough location fix (reused for 60 seconds, never older than 10 minutes) and posts the vote with its coordinates.
2. `CastVote` checks, in order: the input, that the report exists, that a content vote is not on your own report, that the report has not faded, that coordinates are present (excused for your own Mark resolved and Reopen and for a take back), the 1 km distance, and the take back rules.
3. The vote is appended; a confirmation from a new spot on a live report moves the fade time in the same SQL statement.
4. The answer carries the same trust object the feed builds, so the card updates without waiting for the next poll.

## 13. Success metrics

Sign ups are not yet open to everyone, so there are no results to report and I have set no targets. These are what I would watch after launch, during the first real flood or cyclone it is used for. No dashboard is built: each one can be read from the database or the server log.

**The trust loop works.**

- The share of new reports that people at 2 different spots confirm before they fade, and the time it takes.
- How many different spots confirm a typical report, and how often a report stays at 1.
- The share of reports disputed into the Disputed view, and the share marked resolved by the reporter against by people nearby.
- Votes refused as too far, and votes refused for having no location, against all votes. A high rate would mean the 1 km rule or the location prompt is in the way of honest neighbours.
- Confirmations that extended a report, and how often a report reaches its cap.

**People can use it in an emergency.**

- Sign ups started against finished (code typed, then step 4 finished), and where people stop.
- People reading in an affected district during an event, by day.
- Reports sent from the offline queue, and Low data view visits.
- Share links made, and public page opens per link.

**Notes help without nagging.**

- Devices with Alerts on this device switched on, and switched off again.
- Phone notes sent, held by a cap and skipped at send time, by kind.
- Push devices removed after repeated failures.
- Bell rows read against written, and rows dismissed with the x or Clear all.

**Safety holds.**

- Texts refused, posted as borderline and held by the text check; how a moderator decided the borderline ones.
- Reports hidden by flags from three spots, how many a moderator then kept (a hide that was wrong), and the time from hide to decision.
- Asks for review, and how many ended in Restore.
- Ratings removed by the moderator.

**It stays up on free tiers.**

- The share of time the official feeds read fresh, stale and unavailable, and the failure words logged.
- Email sends a day against the ceiling of 90, and refusals at the ceiling.
- Requests refused by each limit (every block is logged with the bucket name).
- Cold starts, and the delay between a Critical report and its first phone note after the host wakes.

## 14. Release plan

### Phases

Each phase had its decisions written down before planning, a set of small plans, a verification report against the phase goal, and a walk through by me on the iPhone simulator and in Safari on the Mac. "Closed" is the day I signed a phase off after that walk through, which for several phases came weeks after the build. The build order was 1, 1.1, 2, 3, 3.1, 4, 3.4, 3.2, 3.3, 5, 7.1, 8, 9, with Phase 7 shipped early. Every phase folder is under [`.planning/phases/`](./.planning/phases).

| Phase | What it delivered | Closed |
|---|---|---|
| 1. Foundation: report and map | The report form, the map and list, expiry checked on every read, the vector map, the API reference and CI | 2026-09-10 |
| 1.1 Identity and login | A verified email account for everyone, required to see anything (an emailed link at first, replaced in 7.1) | 2026-09-12 |
| 2. Trust mechanic core | Confirm and dispute, the append only vote log, the one `Resolve` function, the confirmation gate, Mark resolved and Reopen | 2026-10-07 |
| 3. Trust model hardening | The 1 km rule, counting distinct spots, the still current and reporter signals, the trust card, docs/TRUST-MODEL.md | 2026-10-13 |
| 3.1 Report history views | Finished reports kept as labelled history for 7 days, place search, category chips, smaller rows, the take back with Undo | 2026-12-07 |
| 3.2 In app updates | The bell, updates on reports you posted or voted on, mute a report, Reliable reporter rows, Log out of all devices, Delete my account | 2026-12-07 |
| 3.3 Installable app and phone alerts | The manifest, the service worker, silent web push and the Settings rows for it | 2026-12-08 |
| 3.4 App layout | Every screen rebuilt from my sketch: Nearby, Official alerts, My activity, Settings and the first time flow | 2026-10-22 |
| 4. Robustness | The Low data view, the offline queue, the text check, per account limits, flags, the moderator screen, the Disclaimer and the Policy | 2026-12-09 |
| 5. Official feed and Demo | SACHET alerts and the banner, GDACS pins, official phone notes, the Demo, the turning Earth on the sign in page | 2026-12-09 |
| 6. Coordination | Removed on 2026-10-16 before planning; its share card moved to Phase 8 | Removed |
| 7. Address search | Place search on the report form | 2026-09-29 |
| 7.1 Password sign in and usernames | Email and password, a typed 6 digit code, Forgot password, the required username, name and home area | 2026-12-09 |
| 8. Report page and comments | The report page, its history, comments and likes, the share link and public page | 2026-12-09 |
| 9. Followable reporter profiles | Public profiles, stars and ratings, follows, Notify me, mute and block | 2026-12-09 |

Between and after phases, smaller changes I asked for went through quick tasks, each with its own plan and summary under [`.planning/quick/`](./.planning/quick). The last ones before this document were made on 2026-12-09, among them the change that hides a blocked person's reports from the person who blocked them.

### Launch checklist

The full list is in [docs/LAUNCH-CHECKLIST.md](./docs/LAUNCH-CHECKLIST.md). In short:

- **Before sign ups open.** Verify a sending domain with Resend, set `RESEND_FROM` and send one code email to another address with `cmd/mailcheck`; set `MODERATOR_EMAILS` and sign that account up; set `CONTACT_EMAIL`; move the Policy "Last updated" date and `CurrentTermsVersion` to launch day together, removing the Policy line about the older list of accounts in the same edit; set `OFFICIAL_REFRESH_TOKEN` on the host and in GitHub, and the GitHub variable `PINALERT_BASE_URL`, so the scheduled refresh runs; check the emergency numbers against the live government pages.
- **After launch, on real devices.** A real code email; on an iPhone, the pages in a Safari tab, then sign in inside the installed app and one silent alert; a phone alert on Android; official alerts, the banner, GDACS pins and one live SACHET alert end to end; a follow alert, and a comment reply in the bell, on a real phone; how quick sign in feels on the live host.
- **Before wide promotion.** A lawyer or mentor reads the Disclaimer and the Policy; read SACHET's website policy and ask NDMA in writing about relaying its alerts; a second person reads the four late sign in fixes of Phase 7.1 (SK-01, SK-02, SK-05 and SK-06); add the security headers and a row limit on the Nearby query (UF-03-02 and UF-03-04).

## 15. Risks and mitigations

| Risk | Likelihood and impact | Mitigation | What remains |
|---|---|---|---|
| Someone fakes confirmations with several accounts and claimed locations | Real; it moves a count, a tag or a rating | One current vote per account, one count per spot, the 1 km rule, a verified email per account, per account limits, a cap on how long confirmations can keep a report alive | A spoofed location defeats the spot and distance rules; burst detection (TRUSTX-03) is not built. Written down in docs/TRUST-MODEL.md, "Honest limits". |
| Three accounts hide a true report with flags while the only moderator is away | Possible; the report is out of sight until a moderator looks | Flags count only from 3 different spots; each report can be hidden this way once; a Critical report is never hidden, it gets the Being checked mark | One group of three accounts can hide about 10 reports at once and about 30 more each hour. I accepted this on 2026-11-17. |
| A false Critical report alarms people | Possible; Critical skips the confirmation gate and disputes cannot hide it | Its phone note reads "Not confirmed yet."; flags from 3 spots pause its notes and mark it Being checked; a moderator can remove it; one reporter's Critical reports reach phones at most 3 times an hour | Until a moderator acts, the report stays shown. |
| The text check misses abuse | Likely for abuse in ordinary words, sarcasm or unlisted languages | Flags, the moderator screen, removal with a reason | The built in word check knows words, not meaning. |
| The text check refuses a genuine report | Possible | Lists hold only words abusive in nearly every use; emergency words (kill, dead, fire, drown and others) are tested to pass in every language; community names are only flagged | Calibrated on a written fixture of 200 genuine and 40 abusive texts, not real traffic. |
| The free host sleeps | Likely; notes and refreshes wait for a wake up | Once set up on launch day, the outside cron every 10 minutes keeps it awake; expiry is checked on every read; stale feeds say so | GitHub may delay the cron, and switches it off after 60 days without repository activity. |
| Email cannot reach people | Certain until a domain is verified | The launch checklist; the daily ceiling of 90 under Resend's free 100 | The ceiling is counted in memory and restarts with the server. |
| Legal exposure as an intermediary in India | Unknown; research confidence is low | A Disclaimer and a Policy agreed at sign up, a contact line, a moderator, removal reasons | A lawyer or mentor reads the pages before any wide promotion. |
| NDMA does not welcome the relay | Unknown; no written terms could be read | Every alert names its issuer and the page says Pinalert is not an official channel | Email NDMA before wide promotion (docs/OFFICIAL-ALERTS.md). |
| An official alert lands in the wrong district | Low; only near district edges | District codes from the CAP message; the home area is tested at five points, leaning toward telling | A point within about 1 km of an edge can land in the neighbour. |
| Too many notes, and people switch them off | Real for emergency apps | Bell by default; only three kinds reach a phone; 4 an hour; one note per report; silent; nothing extra when a cap drops a note | An iPhone follows its own sound settings. |
| A public profile exposes a person's movements | Real since every profile became public | Finished reports on a profile are moved to a cell of about 5 km and show a date, not a time; no email or account id anywhere | A live report is exact, as on the map; finished reports open with their words and comments. |
| An outside service changes | Happened once: the SACHET list began answering an HTML page on 2026-12-03 | The fetcher reads both; failures record a closed word and never move the last good check | Photon, Nominatim, OpenFreeMap, unpkg.com and GDACS can each change. |

## 16. Known issues and open questions

### Known issues

These are known and written down, most of them accepted on purpose at this project's scale. None blocks launch day. The Phase 3 security review asks for the first two to be dealt with before any wide promotion (03-SECURITY.md).

| Issue | Effect | Recorded in |
|---|---|---|
| No Content Security Policy, `nosniff`, `frame-ancestors` or HSTS header is set app wide (UF-03-02) | The text only sink rule and template escaping are the XSS defence; a strict header would be a second layer | 03-SECURITY.md |
| The Nearby query has no row limit (UF-03-04) | A very dense area makes one feed read large; the reporter ratings in it are capped at 200 accounts | 03-SECURITY.md |
| Burst and brigading detection is not built (TRUSTX-03) | Coordinated accounts at different spots can move a count, a tag or a rating at the price docs/TRUST-MODEL.md, "Honest limits", gives | docs/TRUST-MODEL.md, REQUIREMENTS.md |
| Limits and email counts live in memory | A restart or a host that slept gives everyone a fresh allowance and resets the day's email count (T-07.1-09, accepted) | 07.1-VERIFICATION.md |
| The address limiter does not group IPv6 addresses by /64, has no entry cap, and a busy Demo can evict a world someone is using (WR-S06) | Left undone, because changing the limiter touches the CGNAT concern | 05-VERIFICATION.md |
| Signing in again on a browser already signed in to the same account leaves the old session live (IN-S04) | Accepted | 07.1-VERIFICATION.md |
| A script that fetches a fresh cookie for each try can keep the password hash slots busy (IN-S05) | Sign in slows; a busy answer gives the try back | 07.1-VERIFICATION.md |
| Once the day's kept emails are in use, one network can take 3 Forgot password emails a day (SK-06 residual) | A shared carrier address is never refused on a normal day | 07.1-VERIFICATION.md |
| The follow cap of 200 can be passed by a few parallel taps (IN-S02); followers past 500 of one reporter get no follow note (IN-S05) | Bounds work only; far beyond this project's scale | 09-VERIFICATION.md |
| Deleting an account deletes the moderator's record of the ratings it gave (IN-S04 of Phase 9) | Follows the erase on deletion rule | 09-VERIFICATION.md |
| A report's history keeps at most its oldest 2000 vote rows | Only a report with an extreme number of votes is affected | `TimelineLogCap`, 08-VERIFICATION.md |
| A true report can stay hidden for review while the only moderator is away | Accepted on 2026-11-17 in exchange for taking flagged reports out of sight quickly | docs/TRUST-MODEL.md |
| Apple devices get only the first note about a report; an iPhone follows its own sound settings; an iPhone Safari tab cannot receive notes | Platform limits, said in docs/PUSH.md | docs/PUSH.md |
| A point within about 1 km of a district edge can land in the neighbouring district; alerts that name only mandals or a whole state are placed at state level | Acceptable at district scale | docs/OFFICIAL-ALERTS.md |
| The text check knows words, not meaning, and its thresholds are starting values | Abuse in ordinary words gets through to flags and the moderator; calibration needs real traffic | docs/MODERATION.md |
| The Policy says text check scores are kept "for borderline reports", which understates the background retry case | A wording gap to fix with the next Policy edit | docs/MODERATION.md, "Retention" |
| The script integrity test checks only that each vendor script has a `sha256-` integrity value, not the value | The hashes are present; a wrong one would fail in the browser rather than in the test | STATE.md |
| `govulncheck` reported standard library findings on Go 1.26.4 | A later 1.26 point release fixes them | 03.3-VERIFICATION.md |
| CI pins Go 1.25 while go.mod asks for 1.26.4 | CI still builds with 1.26.4 through the automatic toolchain download | STATE.md, .github/workflows/ci.yml |

### Open questions

These are mine to answer. The current behaviour is given for each, so nothing waits on them.

1. **Should the What is happening pick be required for Critical reports?** Today it is optional, and a Critical report without one gets its category in the title of its phone note (docs/PUSH.md).
2. **Does a confirmed Critical report belong under Show: Confirmed?** Today it does, unless the disputes are a majority. It was kept as built at the Phase 3.4 walk through, but docs/TRUST-MODEL.md still calls it a default waiting for my answer.
3. **Was the earlier growth of the Low data view intended?** The budget was reset with 15 percent headroom over a total nobody had examined; the page has only got smaller since (docs/MODERATION.md).
4. **How often should the official alerts cron run?** Every 10 minutes keeps the free host awake (about 744 of 750 free hours a month); every 30 minutes would save hours and let alerts arrive later (docs/OFFICIAL-ALERTS.md).
5. **Raise the password minimum before wide promotion?** It is 8 characters with a common password list; NIST SP 800-63B-4 asks for 15 when a password is the only factor (docs/TRUST-MODEL.md, "Why the password minimum is 8").
6. **Two details decided under my delegation of small design questions:** a lock screen title of up to 64 letters, and the softer grey of the lines under the device switch in Settings (03.3-UAT.md, tests 6 and 9). I can still change them.
7. **What NDMA thinks of the relay,** how real Cancel messages behave, and the exact credit wording for the district boundary file (docs/OFFICIAL-ALERTS.md, open items).
8. **The explainer video** planned as the last item has not been made.

## 17. Decision log

My decisions that shaped the product, oldest first. Each phase's own decisions are in its `CONTEXT.md` under [`.planning/phases/`](./.planning/phases), and the smaller changes in [`.planning/quick/`](./.planning/quick). Where a later decision reversed an earlier one, both are listed.

| Date | Decision | Why | Record |
|---|---|---|---|
| 2026-09-05 | Go with chi, pgx and sqlc; plain latitude and longitude with geohash cells instead of PostGIS; server rendered pages with plain JavaScript | Full control of the trust SQL, no infrastructure the scale does not need, no build step | PROJECT.md, research/STACK.md |
| 2026-09 (Phase 1) | A vector map: Leaflet with MapLibre GL drawing OpenFreeMap tiles, OpenStreetMap raster tiles without WebGL | A quality upgrade I chose during Phase 1; OpenFreeMap needs no key | PROJECT.md, 01-11-RESEARCH.md |
| 2026-09 | A free persistent Postgres (Neon or Supabase) instead of Render's or Railway's free databases | Render's free Postgres expires after 30 days | PROJECT.md; Supabase is the one in use |
| 2026-09-10 | Accounts with a verified email are required to post, vote and see the feed; anonymous posting dropped | Anonymous voting can be gamed with several devices by one person | PROJECT.md, ROADMAP.md Phase 1.1 |
| 2026-09-10 | No sign in by phone number | No phone code service has a free tier at real volume, and the cheap one needs DLT sender registration in India | PROJECT.md |
| Phase 2 | An append only vote log, and one `Resolve` function as the only judge of whether a report shows | A tally updated in place loses votes; visibility rules copied into several places drift apart | PROJECT.md, 02-CONTEXT.md |
| Phase 2 | A voter's place is the device's location at the moment of voting; refusing location means no vote | Settles the open question of how to know where a confirmer is | 02-CONTEXT.md D-17, D-18 |
| Phase 3 | Spots are precision 7 cells and votes must come from within 1 km | Chosen by a seeded witness simulation, documented with its limits | docs/TRUST-MODEL.md |
| 2026-10-03 | NDMA SACHET is the primary official source, GDACS second, IMD's own APIs not used | SACHET's India RSS answers without a key and carries IMD and CWC alerts; IMD needs a key or an allow listed address | PROJECT.md |
| 2026-10-16 | Phase 6 removed: no check ins, needs and offers, triage or responder claims | "we can't help them, this app is to inform people." The share card moved to Phase 8 | ROADMAP.md |
| 2026-10-16 | Rescue needed retired for new reports; Traffic takes its place | Made the same day Phase 6 was removed; stored Rescue reports keep their rules and their blur | internal/service/report.go |
| 2026-10-16 | Every screen rebuilt from my sketch before the remaining phases; same features on phone and laptop | The phone is the main device; placement may differ, features may not | ROADMAP.md Phase 3.4 |
| 2026-10-17 | Stay a website that installs like an app; no app store apps | "lets keep it as a website then"; people in an emergency open links | PROJECT.md |
| 2026-10-17 | The Reliable reporter bar is 3.5 stars (70 points) | Chosen over the advice of 4 stars; the lower bar makes burst detection matter more | docs/TRUST-MODEL.md |
| 2026-10-17 | Sign up requires a username, a name and a home area, with no Skip | Replaces an optional step 4 with Skip; the home area is what alerts are measured from | 07.1-CONTEXT.md D-06 |
| 2026-10-17 | Sign up with an email, a password and one typed 6 digit code; sign in with the password; no emailed link anywhere (built as Phase 7.1) | "a clean sign up without complicating anything"; a typed code also keeps sign in inside an installed iPhone app | 07.1-CONTEXT.md D-01, docs/PUSH.md |
| 2026-10-18 | Every phone note is silent | A project wide rule: the site asks for no sound and no vibration, and no wording promises either | docs/PUSH.md |
| 2026-10-18 | A confirmation from a new spot keeps a report alive longer, under a cap of 24 hours (48 for Critical); built 2026-10-30 | The product promise is that reports fade unless re-confirmed; the cap stops a group keeping a false one alive | ROADMAP.md 999.12, docs/TRUST-MODEL.md |
| 2026-10-27 | The first time flow has four steps, and the alerts question is a small pop-up after step 4 | Ask in the flow, only on devices that can turn alerts on | .planning/quick (261027-t5w) |
| 2026-11-03 | Notification settings cut to two rows; changes and Reliable reporter posts stay in the bell, never on a phone | Notes must be few and never pile up | docs/TRUST-MODEL.md, docs/PUSH.md |
| 2026-11-13 | Resend is the only email sender (a same day switch to Gmail was undone) | Sends over HTTPS, which Render's free plan allows; mail ports are blocked there | SETUP.md, .planning/quick (261113-qyb) |
| 2026-11-17 | Profile takes My activity's place in the bars; My activity moves under Settings | "my activity page basically is showing what the profile should show right?" | .planning/quick (261117-lq0) |
| 2026-11-17 | Flags from 3 different spots hide a report until the moderator looks; a Critical one gets the Being checked mark instead (2026-11-18) | Take a bad report out of sight quickly without burying an emergency | docs/MODERATION.md |
| 2026-11-18 | A removed report says why (one of five reasons), and its author can ask for review up to 3 times | Asked for at the Phase 7.1 walk through: a removed report says why, and its author can answer | docs/MODERATION.md (quick 261118-rz6) |
| 2026-11-23 | The built in word check is the default text check; OpenAI's service only when a key is set | Free, no outside account, nothing typed leaves the server | PROJECT.md, docs/MODERATION.md |
| 2026-11-24 | Moderator accounts are view only and give only a name at sign up | "i think things should be different for the admins?" | docs/MODERATION.md (quick 261124-v8n) |
| 2026-12-01 | Every profile is public, with no setting | "lets make it public only and remove any setting which has the public/private option"; everyone agrees to the Policy again | docs/TRUST-MODEL.md (quick 261201-jle) |
| 2026-12-02 | Anyone can follow anyone, whatever their tag | "everything should be there for all accounts" | docs/TRUST-MODEL.md (quick 261202-fal) |
| 2026-12-02 | One moderator account only; a second address stops startup | One account used only for moderating | docs/MODERATION.md (quick 261202-one) |
| 2026-12-02 | Profiles show stars from the first rating, with the count; rating happens only in the star box after Mark resolved | "the stars should be visible for everyone"; "no need to keep the star rating on pages" | docs/TRUST-MODEL.md (quick 261202-pst, 261202-nyr) |
| 2026-12-07 | Bell rows for a new follower and for likes on your comment, never on a phone | "yes add it, bell only"; "it should just say liked your comment" | docs/PUSH.md (quick 261207-imq, 261207-niy) |
| 2026-12-08 | Changing a vote waits one minute, shown as a running timer | "make it 1 minutes with timer" | cmd/server/main.go |
| 2026-12-09 | A block hides the blocked person's reports from the person who blocked them, Critical ones included; one way | "If we blocked it, just keep it hidden. We don't have to see it." | docs/TRUST-MODEL.md (quick 261209-bhr) |

## 18. Out of scope and future ideas

### Out of scope, on purpose

| Item | Why |
|---|---|
| Arranging help: "I'm safe" check ins and search by name, needs and offers, a rescue triage list, "responding" with an ETA, "contacted at" marks, receipt codes (all of Phase 6) | Removed on 2026-10-16: "we can't help them, this app is to inform people." No phone numbers are stored, so nobody could be contacted anyway. |
| New Rescue needed reports | Retired on 2026-10-16 for the same reason; Traffic took the tile. |
| App store apps | The website installs like an app; decided 2026-10-17. |
| Anonymous posting and voting | Replaced by verified accounts on 2026-09-10. |
| Sign in by phone number or SMS | No free tier at real volume, and DLT sender registration in India. |
| Paid services of any kind | Free tiers only: maps, email, push, search, official feeds and hosting. |
| Proof of a device's location | Not possible from a browser; the trust model prices it instead and says so. |
| Being an official channel | Official alerts are copied with their issuer; Pinalert says it is unofficial. |

### Future ideas

| Idea | Notes |
|---|---|
| Burst and brigading detection (TRUSTX-03) | The named dependency before any cap is raised or any new kind of note reaches phones on the strength of a tag. |
| Email digests of updates (backlog 999.4, PWA-07) | Needs the verified sending domain. The free tier is about 100 sends a day, so digests would be batched and must never crowd out sign in codes. |
| Replay the last 24 hours (backlog 999.5, HIST-07) | A time slider over the map. The vote log already keeps every vote with its time, so no new storage is needed. |
| Photos on reports | Deferred because the core loop works without them; an image safety check and a near duplicate image check would come with them. |
| Near duplicate report grouping | Group reports that say the same thing in the same cells. |
| More languages on screen | The word check already reads Hindi, Telugu, Tamil and Hinglish; the screens are English. |
| A strict Content Security Policy and `nosniff` | One middleware, which the security review asks for before any wide promotion (UF-03-02). |
| A shared store for limits | Needed only before running more than one server instance. |
| An explainer video | Planned last; not made. |

## Appendix A: Glossary

| Term | Meaning |
|---|---|
| **Spot** | A geohash cell at precision 7, about 150 m across. Confirmations, disputes, flags and star raters are counted once per spot. The screens say "people at different spots" and never "places"; the code and docs/TRUST-MODEL.md say place. |
| **Geohash** | A short string that names a rectangle on the map; longer strings name smaller rectangles. Pinalert stores a report at precision 8, counts votes at 7, blurs finished Rescue rows at 6 and keeps home areas at 5 (about 5 km). |
| **Report** | A short post pinned to a point, with a category, a severity, a description and, for Critical, an optional pick of what is happening. |
| **Critical** | The highest severity. It skips the confirmation gate, cannot be hidden by disputes or flags, lives longer, and can reach phones near it. The code calls a Critical or a stored Rescue needed report serious. |
| **Provisional (Unconfirmed)** | A report that fewer than 2 spots have confirmed. It shows, dimmed and labelled Unconfirmed. |
| **Live** | A report shown normally: confirmed by 2 or more spots, or Critical. |
| **Hidden (Disputed)** | A report that disputes from at least 2 spots outnumber; it moves to the Disputed view. Never a Critical report. |
| **Retracted (Resolved)** | A report marked resolved by its reporter or by 2 spots, and not reopened. |
| **Withheld** | A report the server does not show: removed by a moderator, hidden for review, or still waiting for its text check (a Critical report waiting for its check still shows). |
| **Fade (expiry)** | The time after which a report is no longer current. Confirmations from new spots move it later, up to the cap. |
| **Still current score** | A number from 0 to 100 that falls as the last confirmations get older; its words are Report up to date, Report getting old and Report needs re-confirming. |
| **Reporter tag** | Reliable reporter, Mixed record or Unreliable reporter, from how the reporter's last 90 days of reports turned out (and, from 5 raters at different spots, from tapped stars). New reporter below 5 judged reports. |
| **Stars** | The reporter score divided by 20, shown to one decimal. |
| **Trust card** | The block on a report that lists its facts: status, confirmations, disputes, still current word and reporter. Every word comes from the server. |
| **Mark resolved, Reopen, take back** | The three resolve votes. A take back undoes your own Mark resolved, at most twice per report. |
| **Being checked** | The mark on a Critical report that flags from 3 spots would otherwise hide. Its phone notes pause while the mark is on. |
| **Hidden for review** | A report that is not Critical and that flags from 3 spots took out of sight until the moderator keeps or removes it. |
| **Ended** | The part of My activity that lists reports near you that were resolved or faded in the last 7 days. The code calls it Ended nearby. |
| **Home area** | The area a person picks at sign up. Stored as a precision 5 cell. Alerts and phone notes are measured from it. |
| **Alert distance** | How far from the home area a Critical report, or a Reliable reporter's post in the bell, may be and still reach the person: 1, 2, 5 or 10 km. Official alerts follow their own district instead. |
| **Bell** | The list of updates in the top bar: changes on reports you posted, voted on or commented on, comments and replies, Reliable reporter rows, new followers, likes and messages about your own posts. |
| **Phone note** | A web push notification, always silent. |
| **Notify me** | A follower's switch for one followed person: a note when that person posts. |
| **Mute and block** | Mute stops notes about a person's posts and hides nothing. Block hides that person's reports and comments from you, ends follows both ways and hides your profile from them. |
| **Official alert** | A warning copied from NDMA SACHET, with its issuer (IMD, CWC or a state authority), its level and its time. Never mixed with crowd reports. |
| **CAP** | The Common Alerting Protocol 1.2, the format SACHET publishes each alert in. |
| **SACHET** | The National Disaster Management Authority's alert service. Pinalert's primary official source. |
| **GDACS** | The Global Disaster Alert and Coordination System. Its current hazards show as flat GDACS pins. |
| **LGD** | The Local Government Directory, whose district codes link a SACHET alert to a district shape. |
| **Low data view** | A page at /low with no map and a small byte budget, for weak connections. |
| **Offline queue** | Reports saved on the device while there is no signal, sent when the browser is back online. |
| **Demo** | /demo: the real rules on made up data, kept in memory, open without an account. |
| **Moderator** | The one account listed in `MODERATOR_EMAILS`. It sees the moderator screen and cannot post, vote or comment. |
| **Text check** | The check that reports, comments, usernames, names, flag notes and moderator messages go through: the built in word check, or OpenAI's moderation service when a key is set. The gibberish rule applies to reports only. |
| **CGNAT** | Carrier grade NAT: many phones behind one public address, common on Indian mobile networks. The reason limits are keyed on accounts. |
| **VAPID** | The key pair that lets the server send web push notes. |

## Appendix B: API overview

The JSON API is the same one the pages use. The public part is documented as Swagger 2.0 at `/swagger/index.html`, generated from the handler comments with `make swag`; `TestSwaggerSpecCoversRoutes` fails the build when the committed reference drifts. The moderator routes are left out of the public reference on purpose. Routes are listed from `internal/api/router.go`.

**Errors.** A refusal names the field it is about, for example HTTP 403 with field `location` and "Too far to vote. You need to be within 1 km of this report." Every 429 carries `Retry-After` and `retry_after_seconds`. A report, comment or profile a person may not see answers the same bytes as one that does not exist.

### Open without an account

| Method and path | What it does |
|---|---|
| `GET /login` | The sign in page (Sign in, Create account, Forgot password, Try the demo) |
| `POST /api/auth/sign-up`, `POST /api/auth/sign-up/code`, `POST /api/auth/code/resend` | Create an account: email and password, then the typed 6 digit code |
| `POST /api/auth/sign-in` | Sign in with the email and the password |
| `POST /api/auth/reset`, `POST /api/auth/reset/code`, `POST /api/auth/reset/password`, `POST /api/auth/reset/cancel` | Forgot password in two steps: the typed code, then the new password |
| `GET /auth/verify` | The retired emailed link; it signs nobody in and points to the sign in page |
| `GET /disclaimer`, `GET /policy` | The legal pages |
| `GET /r/{token}` | The public page of a shared report |
| `/demo` and `/demo/api/v/{visit}/...` | The Demo page and its in memory API: the feed, posting, votes, comments, the history, updates and sample official alerts |
| `GET /swagger/*` | The API reference |
| `POST /internal/official/refresh` | The outside cron's door, with a bearer token; 404 while `OFFICIAL_REFRESH_TOKEN` is unset |
| The manifest, the service worker, the icons and the globe pictures | Public files the browser fetches without a cookie |

### Signed in

Every route below needs a signed in, verified account. Pages also need the first time flow finished and the current terms agreed. A moderator account is view only: its writes answer 403 "Moderator accounts can only view."

| Area | Method and path |
|---|---|
| Pages | `GET /` (Nearby), `GET /low` (Low data view), `GET /alerts` (Official alerts), `GET /profile` (My activity), `GET /settings` and its pages `/settings/muted-reports`, `/settings/muted-people`, `/settings/blocked`, `GET /u/{username}` with `/followers` and `/following`, `GET /me`, `GET /welcome` (first time flow), `POST /auth/logout` |
| Reports | `GET /api/reports` (the feed: `lat`, `lon`, `radius_km`, view, category, one report by id), `POST /api/reports` |
| Votes | `POST /api/reports/{id}/confirm`, `/dispute`, `/resolve`, `/reopen`, `/unresolve` (take back) |
| Around a report | `POST /api/reports/{id}/flag`, `GET` and `POST /api/reports/{id}/review-ask`, `GET /api/reports/{id}/timeline`, `POST /api/reports/{id}/share`, `POST /api/reports/{id}/mute` and `/unmute`, `GET /api/me/muted-reports` |
| Comments | `GET` and `POST /api/reports/{id}/comments`, `POST /api/comments/{id}/like`, `/unlike`, `/delete`, `/flag`, `/block-author` |
| Updates | `GET /api/updates`, `POST /api/updates/read`, `/dismiss`, `/clear` |
| People | `GET /api/people` (search), `GET /api/people/{username}` with `/followers`, `/following`, `/reports`; `POST /api/people/{username}/follow`, `/unfollow`, `/remove-follower`, `/block`, `/unblock`, `/mute`, `/unmute`, `/notify`, `/rating`, `/rating/clear`; `POST /api/me/followers/remove-all`; `GET /api/me/blocked`, `GET /api/me/muted-people` |
| Places | `GET /api/geocode` (report form search), `GET /api/geocode/place` (map place search) |
| Official | `GET /api/official/alerts`, `GET /api/official/pins` |
| Me | `POST /api/me/consent`, `PATCH /api/me/profile`, `GET /api/username/check`, `PATCH /api/me/alerts`, `POST /api/me/first-run-done`, `POST /api/me/delete`, `POST /api/me/logout-all`, `POST /api/me/push/subscription`, `/status`, `/unsubscribe` |

### Moderator only

Everyone who is not the listed moderator gets a 404 that is byte for byte the same as an unknown address, on every method.

| Method and path | What it does |
|---|---|
| `/moderate` | The moderator screen |
| `/api/moderation/queue`, `/api/moderation/reports/{id}` | The report lists and one report by id |
| `/api/moderation/reports/{id}/keep`, `/remove`, `/restore`, `/keep-removed` | Report decisions, each with an optional message |
| `/api/moderation/comments`, `/api/moderation/comments/{id}/keep`, `/remove`, `/restore` | Comment lists and decisions |
| `/api/moderation/history?day=YYYY-MM-DD` | Every decision of one India day |
| `/api/moderation/people/{username}/ratings`, `/ratings/remove`, `/api/moderation/raters/{username}/remove-ratings` | Read and remove star ratings |
