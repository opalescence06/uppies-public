# Roadmap

| Status | Feature | Details |
| --- | --- | --- |
| Shipped | Status pages | Shared monitors, custom domains and branding per project |
| Shipped | Incidents | Automatic drafts or publishing, public updates and history |
| Shipped | Alerts | Email, Slack, Discord and custom JSON webhooks |
| Shipped | Automation | [REST API with scoped tokens](API.md) |
| In review | [Backup import](https://github.com/schmayterling/uppies/pull/46) | Monitors, alert assignments and page layouts only |
| In review | [Team access](https://github.com/schmayterling/uppies/pull/47) | OpenID Connect and account roles |
| Planned | Installation | Standalone binaries |
| Planned | Subscriptions | Atom feed, then email |
| Planned | Uptime history | Hourly totals for 24 hours, 7 days and 30 days |
| Planned | Status pages | Passwords, translations and stable CSS classes |
| Planned | Alerts | Message templates, repeat alerts and one alert per shared failure |
| Planned | Outage checks | Local network checks and confirmation from a second location |
| Planned | [Configuration in Git](https://github.com/schmayterling/uppies/issues/34) | Monitors, pages and alert channels |
| Planned | Sign-in | Two-factor authentication |
| Considering | [ntfy](https://github.com/schmayterling/uppies/issues/31) | Server, topic, priority and authentication |
| Considering | Domain expiry | Registration reminders where registry data is available |
| Considering | Tailscale | Ping devices on a tailnet |
| Considering | [Monitor testing](https://github.com/schmayterling/uppies/issues/33) | Run a check before saving |
| In scope | Site audits | Browser checks, page speed scores and broken-link crawling |
| In scope | Host metrics | CPU, memory and disk usage |
| Out of scope | On-call management | SMS, phone calls, rotations and escalations |
| Out of scope | Page scripts | Custom JavaScript and tracking codes |
