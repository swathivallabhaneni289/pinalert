---
quick: 261202-one
title: Only one moderator account
status: complete
completed: 2026-12-02
plan_head_before: 9cfe67f3
---

# Quick 261202-one: only one moderator account Summary

`MODERATOR_EMAILS` holds at most one address; a second one stops startup with
"only one moderator account is allowed", naming no address.

## Decision

A second non empty item is an error even when it is the same address again.
Simpler (no dedupe before the count) and the setting visibly holds one value.

## Changes

- `internal/service/moderation.go`: `ParseModeratorEmails` refuses a second item
  (`errMoreThanOneModerator`). Name, return type, position error, empty case kept.
- `cmd/server/main.go`: comment only; the existing `log.Fatalf("MODERATOR_EMAILS: %v")`
  prints `MODERATOR_EMAILS: only one moderator account is allowed; set a single address`.
- `internal/service/moderation_test.go`: one, empty, blank items, whitespace and
  case; two, same twice, three, bad second item: error with no address.
- Two e2e fixtures (`moderator_view_only_e2e_test.go`, `moderator_message_e2e_test.go`)
  build their two moderator set as a map (`v8nTwoModerators`), never through the
  parser, so their stale screen 409 and "by <name>" cases stay.
- Docs: README.md, docs/MODERATION.md, docs/TRUST-MODEL.md, and 04-CONTEXT.md D-08
  (the CONTEXT note that called it a list; 05 and 09 do not). No .env.example
  exists. Swagger untouched.

## Not changed

IsModerator, the gate, the sign in home, the separate moderator account plan.

## Checks

All under env -i, TZ=UTC, at 00048ab4.

- New parser tests red first (5 failing), then green.
- go build ./... OK; go vet ./... OK.
- node --test web/*.mjs: 2179 pass, 0 fail.
- go test ./web/ -count=1: ok.
- go test ./... -p 1 -count=1 on fresh p9_one_gate: exit 0, 22 packages ok,
  2803 top level PASS, 0 FAIL, 3 SKIP (live network tests: TestGeocodeLive,
  TestOfficialLive, TestScreeningFixture), 7492 PASS with subtests. DB dropped.
- Live start on port 9241, scratch p9_one_live (dropped): two addresses and the
  same address twice each stop with `MODERATOR_EMAILS: only one moderator account
  is allowed; set a single address`, no address in the log; one address starts;
  empty starts with the existing warning. Server stopped.

## Review fixes (70dccc75)

- `ParseModeratorEmails` counts the non empty items before checking any, so
  `garbage,b@example.com` now stops with the one account error, not the entry 1
  error. New test case first (red), then green.
- `moderator_view_only_e2e_test.go`: comments only; the two test moderators
  stand in for two screens of the one account. No test logic changed.
- Checks at 70dccc75, env -i, TZ=UTC: node --test web/*.mjs 2179 pass, 0 fail;
  go test ./... -p 1 -count=1 on fresh p9_one_fix_gate: exit 0, 22 packages ok, 2803 top level
  PASS, 0 FAIL, 3 SKIP (same live network tests), 7493 PASS with subtests. DB
  dropped.
  Live start on port 9245, scratch p9_one_fix_live (dropped): both orders of a
  bad item plus a good one stop with the one account line; one bad item alone
  keeps the entry 1 line. No server left running.

## Deviations

- No plan commit ledger file: writing inside the .git folder was refused (and
  the task forbids it). Base recorded by hand: 9cfe67f3.
