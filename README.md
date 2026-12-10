# Pinalert

**A live local map for floods and cyclones, where every report shows how many people nearby have confirmed it.** People near an affected area post short reports pinned to a spot: a flooded road, an open shelter, a power cut. People nearby confirm or dispute each one. A report confirmed by people at two or more different spots can be trusted, an unconfirmed one is labelled as unconfirmed, and every report fades unless someone confirms it again, so the map shows what is true now.

**Try it:** [pinalert.onrender.com/demo](https://pinalert.onrender.com/demo), no account needed. Every visit gets its own made up town and a short tour, and nothing there is real. The site runs on a free server that sleeps when idle, so the first load can take about a minute.

**Status (December 10, 2026).** All 14 planned phases are built and the site is live at [pinalert.onrender.com](https://pinalert.onrender.com). Sign ups open once the email domain is set up.

I took Pinalert from an idea to a live website by directing Claude, Anthropic's AI coding assistant. The idea, the product decisions, the look and the testing are mine; Claude wrote the code to my prompts. It is a Go server with PostgreSQL, pages drawn on the server and a Leaflet map.

**Documents:** the [product requirements document](./PRD.md), [the trust model](./docs/TRUST-MODEL.md) (how confirmations are counted, every number and its limits), [moderation](./docs/MODERATION.md), [official alerts and the demo](./docs/OFFICIAL-ALERTS.md), [phone alerts](./docs/PUSH.md), [setup and operations](./SETUP.md), the [launch checklist](./docs/LAUNCH-CHECKLIST.md) and the [API docs](https://pinalert.onrender.com/swagger/index.html).

<table>
  <tr>
    <td align="center"><img src="docs/screenshots/nearby.png" width="200" alt="Nearby on a phone: a map of reports around Vijayawada with type filters, and the list of reports below it"><br><sub>Reports near you, on a map and in a list</sub></td>
    <td align="center"><img src="docs/screenshots/report.png" width="200" alt="A report's trust panel: 3 confirmed and 0 disputed, confirmed by 3 people at different spots, still happening with a score of 98 out of 100"><br><sub>Who confirmed it, and whether it is still true</sub></td>
    <td align="center"><img src="docs/screenshots/post.png" width="200" alt="Post a report: a map with the pin, and tiles for flood, earthquake, traffic, shelter open, power out, road blocked, fire, storm and other"><br><sub>Post what you see, where you see it</sub></td>
    <td align="center"><img src="docs/screenshots/profile.png" width="200" alt="A profile with 3.8 stars, followers, the Reliable reporter tag and recent reports"><br><sub>Every reporter builds a track record</sub></td>
  </tr>
</table>

Pinalert is unofficial and not a government service. It cannot send help. In danger, call 112.

## The problem

When a flood hits an Indian city, the news people need (which roads are under water, which shelters are open, where the power is out) travels as WhatsApp forwards and social media posts. A forward carries no place and no time, it keeps circulating after the water goes down, and nothing tells a real report from a rumor. Official alerts help, but they cover a whole district, not your street.

**The bet:** people who are there can vouch for each other. If an app counts how many different nearby spots back a report, and lets reports fade unless they are confirmed again, a reader can tell what is true right now. Pinalert is for people in and around a flooded area who need to know what is happening on their own streets.

## What makes it different

The number on a report counts places, not votes.

- **Different spots, not a crowd.** "Confirmed by 3 people" means people at 3 different spots, each about 150 m across. Several people at one spot count once, so a crowd in one place, or one person with several accounts in one place, can't raise the number.
- **Only people nearby can vote.** You can confirm or dispute a report only from within 1 km of it, and only with an account whose email was checked. The reporter's own vote doesn't count.
- **Two spots before it counts.** A report needs confirmations from 2 different spots before it is treated as confirmed. Until then it says "Not confirmed yet".
- **Reports fade.** A report fades after 8 hours (24 for a critical one) unless someone at a new spot confirms it, which keeps it alive up to 24 hours (48 for critical) after it was posted.
- **Still true?** Each report says whether it is up to date, getting old or needs re-confirming, from how recently different spots confirmed it, with a score from 0 to 100.
- **A track record.** Once a reporter has 5 reports with a clear result, they get a tag such as Reliable reporter, from how their earlier reports turned out.

The full rules, the numbers behind them and their honest limits are in [docs/TRUST-MODEL.md](./docs/TRUST-MODEL.md). Every number there comes from a named test anyone can rerun.

## Key decisions

| Decision | What I chose | Why | What it costs |
|---|---|---|---|
| Who can post and vote | An account with a checked email and a password, needed before posting or voting. I first built anonymous posting, then took it out. | Anonymous votes let one person confirm their own rumor from several phones. One account per person closes that gap. | A sign up step before your first report, at a stressful moment. |
| What the number counts | Different spots about 150 m across, within 1 km of the report, not votes | A crowd at one spot can't raise the number, so it means separate people saw the same thing. | People confirming from the same building count once, so the number undercounts. |
| How long a report lives | 8 hours (24 for critical), longer only when someone at a new spot confirms it, up to 24 hours (48 for critical) after posting | Flood news goes stale fast, and stale news that keeps circulating is the problem Pinalert exists to fix. | A true report fades if nobody nearby confirms it again. |
| Phone app or website | A website that installs like an app: a home screen icon, full screen, and alerts while it is closed. No app store apps. | In an emergency people open links, not app stores. One set of screens keeps the phone and the laptop the same, with no store fees. | On an iPhone, phone alerts work only after adding Pinalert to the Home Screen. |
| Inform or arrange help | Pinalert informs. I removed rescue requests, safe check ins, needs and offers, and the Rescue needed report type. | An unofficial app can't send help, and anyone with a phone to post a report can call for help instead. | People who need rescue are pointed to 112, not to the app. |
| Official alerts | NDMA SACHET's public alerts for your district (they carry IMD, CWC and state authority alerts), plus GDACS hazard events, shown apart from crowd reports and never counted in them | Official warnings next to local reports, from public feeds that need no key | Pinalert relays them unofficially, and has to follow any change in the feeds. |
| Money | Free services only: OpenFreeMap tiles, Render's free server, Supabase's free database, Resend's free email, and a built in word check instead of a paid moderation service | It should stay up at no cost. | The free server sleeps when idle, so the first visit takes about a minute, and a word list misses meaning a trained model would catch. |

## What I left out on purpose

- **Arranging help.** Rescue requests, safe check ins, needs and offers, and responder claims. Pinalert can't send help, so it doesn't collect requests for it, and it tells people in danger to call 112.
- **Anonymous posting.** It was in the first version. I took it out because one person could confirm their own report from several phones.
- **Sign in by phone number.** No SMS code service has a free tier at real volume, and cheap rates in India need business sender registration.
- **App store apps.** The website installs like an app instead.
- **Photos on reports.** The core loop works without them, and photos would need an image safety check first.
- **Live updates.** Pages refresh on a timer and when you come back to them. A live connection would be one more thing to run.
- **PostGIS.** Plain latitude and longitude with an indexed distance query is enough for a city.

## What it does

- **Nearby.** Reports near you on a map and in a list, filtered by type or by how well confirmed they are.
- **Post a report.** Pick what it is (flood, road blocked, shelter open, power out, traffic, fire, storm, earthquake or other), how serious it is, and the spot, with the pin or an address search.
- **Confirm, dispute, resolve.** From within 1 km. A mistaken Mark resolved can be taken back.
- **The report page.** The trust panel, what happened so far, comments with replies and likes, and a share link with a preview.
- **Official alerts.** Government alerts for your district from NDMA SACHET, a banner on Nearby, and GDACS hazard pins on the map.
- **People.** Public profiles with stars and a reporter tag, and following someone to hear when they post.
- **Updates.** A bell for changes to reports you posted, confirmed or follow, and silent phone alerts once Pinalert is installed.
- **Safety.** Flag a report or a comment, mute, block, a moderator screen for flags, and a built in word check on what people write.
- **Weak signal.** A low data view, and a report written with no signal is kept on the phone and sent once the signal is back.
- **Demo.** A made up town anyone can try without an account.

## How I built it with Claude

I built Pinalert by prompting Claude Code. I decided what the app should do and how it should look, and Claude wrote the code to those instructions.

**My part**

- **The idea.** I picked it from five project ideas because the trust check is a real problem to solve, not just storing and listing data.
- **The research.** The feature research behind the plan (similar apps such as Citizen, Waze and Ushahidi, Indian floods and cyclones such as Chennai 2015, Kerala 2018 and Cyclone Fani, and trust systems such as Community Notes) is in [PROJECT-NOTES.md](./PROJECT-NOTES.md). I chose what to keep from it.
- **The product calls.** The decisions in the table above are mine, including the ones I reversed after trying them: anonymous posting became accounts, and rescue requests came out.
- **The look.** I gave reference pictures and the rules: phone first, calm, few words, no decoration.
- **The plan.** The work ran in 14 phases, and I set each phase's scope in a discussion round before it was built.
- **The testing.** I walked each phase on the iPhone simulator and in Safari on my Mac and sent back what to change, until it worked the way I wanted. A phase closed only on my word.
- **The quality bar.** Every phase went through code and security reviews, and I had the problems fixed and checked again before anything was pushed.

**Claude's part**

- Writing the Go server, the 35 database migrations, the pages, the scripts and the tests, following those plans.
- Looking up libraries and data sources (for example SACHET's alert feed and OpenFreeMap's tiles), and running the reviews and checks I asked for.

Each phase's scope, plan and test record are in [`.planning/`](./.planning), the record of what I asked for and approved along the way.

A few things that took real care:

- **One counting rule.** One function counts the spots, and every number on every screen comes from it, so no two screens can disagree.
- **The server decides.** The page never sends its own count or spot. The server works out the voter's spot from their position and checks the 1 km rule itself.
- **Checkable numbers.** Every number in the trust model write-up comes from a named test.
- **Tests.** More than 2,900 Go test functions (92 test files run against a real PostgreSQL database) and 84 Node test files for the page scripts. GitHub Actions runs them all on every push.

## Tech stack

| Part | Tools |
|---|---|
| Server | Go 1.26 with the chi router, pages drawn on the server with Go templates, plain JavaScript with no build step |
| Data | PostgreSQL (Supabase in production) through pgx and sqlc, 35 SQL migrations run with goose, geohash cells for counting spots, no PostGIS |
| Map | Leaflet 1.9.4, with MapLibre GL 5.24 drawing OpenFreeMap vector tiles (OpenStreetMap tiles when WebGL is missing) |
| Sign in | Passwords hashed with argon2id, a 6 digit emailed code that checks the address, limits on attempts |
| Email and phone alerts | Resend for email, Web Push with VAPID keys for silent phone alerts |
| Official alerts | NDMA SACHET (Common Alerting Protocol) and GDACS |
| Hosting and checks | Render (free web service), Supabase (database), GitHub Actions (tests on every push), OpenAPI docs at `/swagger/` |

## Run it locally

You need Go 1.26 and PostgreSQL. From the repository folder:

```sh
make preview
```

It builds the app, fills a fresh local database with made up people and reports around Benz Circle, Vijayawada, and serves it at http://127.0.0.1:8788. Sign in as `swathi.v@example.com` with the password it prints, and choose Don't Allow if the browser asks for your location. Full setup, every setting, the tests and deployment are in [SETUP.md](./SETUP.md).
