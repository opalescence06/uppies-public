# Roadmap

If three projects share a database, you can check it once and show its status
on all three pages. Each project keeps its own domain, branding and incident
history. The homepage brings uptime and recent incidents together.

Uppies checks HTTP(S), QUIC, TCP, SMTP, PostgreSQL, DNS and ping targets.
Push monitors catch missed jobs. Maintenance windows can cover selected
monitors and stay open until you close them. SQLite is the default database. You can
also use PostgreSQL, MariaDB, Turso SQLite or Turso PostgreSQL.

## In review

- **Configuration import.** Preview a backup before copying monitors, alert
  assignments and public page layouts into an empty installation. A monitor
  used on several pages stays a single monitor. [PR #46](https://github.com/schmayterling/uppies/pull/46)
  excludes accounts and history.
- **Team access.** [OpenID Connect and account roles](https://github.com/schmayterling/uppies/pull/47)
  would let teams use an existing identity provider and limit what each
  account can change.

## What comes next

| Area | Available in 1.0.0 | Planned work |
| --- | --- | --- |
| Installation | Run the Linux image on amd64 or arm64, or build from source. | Publish standalone binaries. |
| Incident updates | Draft or publish incidents automatically, post updates and keep a public archive. | Publish an Atom feed, then add email subscriptions. |
| Uptime history | Show daily uptime for the last 7 to 365 days. | Use hourly totals for 24-hour, 7-day and 30-day views. |
| Alerts | Send email, Discord, Slack or webhook alerts. Webhooks accept custom JSON bodies. | Add message templates for other channels and repeat alerts during long outages. |
| Status pages | Choose a domain, branding and monitor order for each public page. | Add password protection, document stable CSS classes and translate public pages. |
| Shared dependencies | Mark a group down when any member fails or when all members fail. | Send one alert when a shared dependency takes several services down. |
| Outage confirmation | Send a heartbeat to another service so it can detect when Uppies stops reporting. | Check the local network independently and confirm failures from a second location. |
| Automation | Manage monitors, pages, alerts, maintenance and incidents with scoped [API tokens](API.md). | Extend API coverage. Manage monitors, pages and alert channels in [Git](https://github.com/schmayterling/uppies/issues/34). Keep those entries read-only in the admin. |
| Sign-in | Give each admin a separate account. | Add two-factor authentication. |

## Under consideration

- Send [native ntfy alerts](https://github.com/schmayterling/uppies/issues/31) with a choice of server, topic, priority and authentication.
- Warn before a domain registration expires when the registry publishes an expiry date. Uppies already warns about TLS certificate expiry.
- Check devices on a tailnet with Tailscale ping.
- [Test a new or edited monitor](https://github.com/schmayterling/uppies/issues/33) before saving it.

## Out of scope

- SMS, phone calls, on-call schedules and escalation chains.
- Browser checks, page speed scores and broken-link crawling.
- Host metrics such as CPU, memory and disk usage.
- Custom scripts and tracking codes on status pages.
