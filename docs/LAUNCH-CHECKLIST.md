# Launch checklist

Pinalert is built and live at [pinalert.onrender.com](https://pinalert.onrender.com). Sign ups wait on email. This is what is left before a wider launch. How to set each value is in [SETUP.md](../SETUP.md). Values are set on the host, never written in this repository.

## Before sign ups open

1. **Email domain.** Buy a domain, verify it in Resend and set `RESEND_FROM` to an address at it. Until then Resend delivers the sign up and Forgot password codes only to the Resend account's own address. Then send one code email to another address with `cmd/mailcheck`.
2. **Moderator account.** Set `MODERATOR_EMAILS` to an address used only for moderating, restart the server, then sign that account up. Its sign up code needs the email domain. See [MODERATION.md](./MODERATION.md).
3. **Contact address.** Set `CONTACT_EMAIL`, so the Disclaimer and Policy pages show a contact line.
4. **Policy date.** On launch day, move the Policy "Last updated" date and `service.CurrentTermsVersion` to that day together (`TestTermsVersionFollowsPolicyDate` keeps them equal), and in the same edit remove the Policy line about the older list of accounts asked whether to be told when a report changes (`TestPolicyNamesOlderStorageKeys` pins it).
5. **Official alerts while the server sleeps.** Make a new token of at least 32 characters. Set it as `OFFICIAL_REFRESH_TOKEN` on the host and as the GitHub secret of the same name, then set the GitHub variable `PINALERT_BASE_URL`, so the scheduled workflow refreshes official alerts.
6. **Emergency numbers.** Check 112 and the state helplines on the live government pages, and change `EMERGENCY_PRIMARY`, `EMERGENCY_OLDER` or `EMERGENCY_STATE_LINES` only if they differ.

## After launch, on real devices

- A real sign up code email from the verified sender.
- On a real iPhone: the pages in a Safari tab, then add Pinalert to the Home Screen, sign in inside the installed app (with code autofill) and receive one silent alert. See "Owner device checks" in [PUSH.md](./PUSH.md).
- A phone alert on a real Android phone.
- Official alerts, the Nearby banner and GDACS hazard pins on a real phone, and one live SACHET alert end to end.
- A follow alert on a real phone, and a reply to a comment showing in the bell there (comments never send a phone alert).
- How quick sign in feels on the live host.

## Before wide promotion

- A lawyer or mentor reads the Disclaimer and Policy pages. India's IT Rules 2021 may apply to a public app like this one.
- Read SACHET's website policy and ask NDMA in writing about relaying its alerts. See "Limits and open questions" in [OFFICIAL-ALERTS.md](./OFFICIAL-ALERTS.md).
- A second person reads the four late sign in fixes, SK-01, SK-02, SK-05 and SK-06, in [07.1-REVIEW-FIX-SKEPTIC-2.md](../.planning/phases/07.1-password-sign-in-and-usernames/07.1-REVIEW-FIX-SKEPTIC-2.md).
- Security headers: add a strict Content-Security-Policy and `nosniff` in one middleware, as UF-03-02 in [03-SECURITY.md](../.planning/phases/03-trust-model-hardening-diversity-weighted-trust/03-SECURITY.md) asks.
- Read limits: a row limit on the Nearby query and the other caps that UF-03-04 in the same file asks for.
