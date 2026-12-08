---
phase: quick-261209-mrs
plan: 01
subsystem: my-activity
tags: [activity, resolve, profile, laptop, phone]
status: complete
requires: [quick-261207-wgp]
provides: ["Marked resolved part in My activity (phone list row, laptop part screen)", "no line under a part's title"]
affects: [internal/service/auth.go, internal/api/handlers/activity.go, internal/api/handlers/demo_activity.go, web/templates/profile.html.tmpl, web/templates/demo_activity.html.tmpl, web/static/css/activity.css, web/static/css/phone.css, web/static/css/updates.css]
key-files:
  modified:
    - internal/service/auth.go
    - internal/api/handlers/activity.go
    - internal/api/handlers/demo_activity.go
    - web/templates/profile.html.tmpl
    - web/templates/demo_activity.html.tmpl
    - web/static/css/activity.css
    - web/static/css/phone.css
    - web/static/css/updates.css
    - internal/service/activity_page_test.go
    - internal/service/auth_test.go
    - internal/api/handlers/activity_page_test.go
    - web/activity_page_contract_test.go
    - web/demo_contract_test.go
    - web/updates_contract_test.go
decisions:
  - "The resolve read reuses VotedReportsByAccount with the resolution kind (no new SQL); only a newest value of resolve is a standing mark"
  - "A report confirmed and then marked resolved has one card in Confirmed and one in Marked resolved"
  - "Marked resolved uses the shield-check icon of the Mark resolved button, masked already by app-bar.css"
  - "The Demo skips Marked resolved, as it skips Updates, because its activity read carries only confirms and disputes"
  - "A laptop part screen is one column now that the left column held nothing"
---

# Quick 261209-mrs: Summary

My activity now has a Marked resolved row (after Disputed) listing the reports the account marked resolved
and has not taken back, each card saying "You marked it resolved {time}". The line under each part's title
("Reports you said are true." and the others) is gone on the phone and the laptop, and in the Demo. A
laptop part screen uses the page's full width. Looked at in WebKit at 1280 and 390 wide on a throwaway
server with a copy of the made up test data.
