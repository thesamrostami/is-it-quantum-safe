# Is it quantum-safe?

**Which of the tools your business uses already protect your data with post-quantum encryption?**

I test 60 tools that UK small businesses use every day (Microsoft 365, Xero, Shopify, your bank...) and publish the results here. The test runs again every week, so this page stays up to date on its own.

No sign-up, no tracking, no sales pitch. Just the table, a plain-English guide, and templates you can copy.

---

## Why this exists

The encryption that protects most of the internet (RSA and elliptic curve) won't stay safe forever. Better quantum computers, or new maths, could break it.

The bigger worry is today: someone can copy encrypted data now and open it later. That's called **harvest now, decrypt later**.

The fix already exists. New "post-quantum" encryption was [standardised by NIST in 2024](https://csrc.nist.gov/news/2024/postquantum-cryptography-fips-approved), and big providers are switching it on. In December 2026, Amazon, Anthropic, Apple, Cloudflare, Google, Microsoft, OpenAI and Oracle put out a [joint statement](https://openai.com/index/joint-statement-post-quantum-cryptography/) urging organisations to make the move as soon as possible.

For most small businesses, the switch will come through updates from the tools you already use. So the useful question is simple: **have my tools switched it on yet?** That's what the table answers.

---

## The table

<!-- TABLE:START -->
**46 of 60 tools tested support post-quantum encryption today.** Last checked: 2026-12-04.

#### Email and office

| Tool | Post-quantum encryption | Host we tested | TLS |
|---|---|---|---|
| Google Workspace (sign-in) | ✅ Yes | `accounts.google.com` | TLS 1.3 |
| Microsoft 365 (sign-in) | ❌ Not yet | `login.microsoftonline.com` | TLS 1.3 |
| Outlook on the web | ❌ Not yet | `outlook.office.com` | TLS 1.3 |
| Zoho Workplace | ✅ Yes | `accounts.zoho.eu` | TLS 1.3 |

#### Chat and calls

| Tool | Post-quantum encryption | Host we tested | TLS |
|---|---|---|---|
| Microsoft Teams | ❌ Not yet | `teams.microsoft.com` | TLS 1.3 |
| Slack | ❌ Not yet | `app.slack.com` | TLS 1.3 |
| WhatsApp Web | ✅ Yes | `web.whatsapp.com` | TLS 1.3 |
| Zoom | ✅ Yes | `zoom.us` | TLS 1.3 |

#### Accounting and payroll

| Tool | Post-quantum encryption | Host we tested | TLS |
|---|---|---|---|
| Dext | ❌ Not yet | `app.dext.com` | TLS 1.2 |
| FreeAgent | ❌ Not yet | `login.freeagent.com` | TLS 1.3 |
| QuickBooks | ✅ Yes | `accounts.intuit.com` | TLS 1.3 |
| Sage Accounting | ✅ Yes | `app.sbc.sage.com` | TLS 1.3 |
| Xero | ✅ Yes | `login.xero.com` | TLS 1.3 |

#### Government

| Tool | Post-quantum encryption | Host we tested | TLS |
|---|---|---|---|
| Companies House | ❌ Not yet | `identity.company-information.service.gov.uk` | TLS 1.2 |
| HMRC online services | ✅ Yes | `www.tax.service.gov.uk` | TLS 1.3 |

#### Banking and payments

| Tool | Post-quantum encryption | Host we tested | TLS |
|---|---|---|---|
| Barclays | ✅ Yes | `bank.barclays.co.uk` | TLS 1.3 |
| GoCardless | ✅ Yes | `manage.gocardless.com` | TLS 1.3 |
| HSBC UK | ✅ Yes | `www.hsbc.co.uk` | TLS 1.3 |
| Lloyds Bank | ✅ Yes | `securebusiness.lloydsbank.co.uk` | TLS 1.3 |
| Monzo | ✅ Yes | `business.monzo.com` | TLS 1.3 |
| NatWest | ✅ Yes | `www.onlinebanking.natwest.com` | TLS 1.3 |
| PayPal | ✅ Yes | `www.paypal.com` | TLS 1.3 |
| Pleo | ✅ Yes | `app.pleo.io` | TLS 1.3 |
| Starling Bank | ✅ Yes | `app.starlingbank.com` | TLS 1.3 |
| Stripe | ❌ Not yet | `dashboard.stripe.com` | TLS 1.3 |
| Tide | ✅ Yes | `web.tide.co` | TLS 1.3 |
| Wise | ✅ Yes | `wise.com` | TLS 1.3 |

#### Selling online

| Tool | Post-quantum encryption | Host we tested | TLS |
|---|---|---|---|
| Amazon Seller Central UK | ✅ Yes | `sellercentral.amazon.co.uk` | TLS 1.3 |
| Etsy | ✅ Yes | `www.etsy.com` | TLS 1.3 |
| Shopify | ✅ Yes | `accounts.shopify.com` | TLS 1.3 |
| Squarespace | ✅ Yes | `login.squarespace.com` | TLS 1.3 |
| Wix | ✅ Yes | `users.wix.com` | TLS 1.3 |
| WordPress.com | ✅ Yes | `wordpress.com` | TLS 1.3 |
| eBay UK | ✅ Yes | `signin.ebay.co.uk` | TLS 1.3 |

#### Sales and marketing

| Tool | Post-quantum encryption | Host we tested | TLS |
|---|---|---|---|
| Canva | ✅ Yes | `www.canva.com` | TLS 1.3 |
| HubSpot | ✅ Yes | `app.hubspot.com` | TLS 1.3 |
| Mailchimp | ✅ Yes | `login.mailchimp.com` | TLS 1.3 |
| Pipedrive | ✅ Yes | `app.pipedrive.com` | TLS 1.3 |
| Salesforce | ❌ Not yet | `login.salesforce.com` | TLS 1.3 |
| Zendesk (help centre) | ✅ Yes | `support.zendesk.com` | TLS 1.3 |

#### Files and projects

| Tool | Post-quantum encryption | Host we tested | TLS |
|---|---|---|---|
| Asana | ✅ Yes | `app.asana.com` | TLS 1.3 |
| Atlassian (Jira and Trello) | ✅ Yes | `id.atlassian.com` | TLS 1.3 |
| Box | ✅ Yes | `account.box.com` | TLS 1.3 |
| DocuSign | ❌ Not yet | `account.docusign.com` | TLS 1.3 |
| Dropbox | ✅ Yes | `www.dropbox.com` | TLS 1.3 |
| Notion | ✅ Yes | `app.notion.com` | TLS 1.3 |
| monday.com | ✅ Yes | `auth.monday.com` | TLS 1.3 |

#### HR

| Tool | Post-quantum encryption | Host we tested | TLS |
|---|---|---|---|
| Breathe HR | ✅ Yes | `login.breathehr.com` | TLS 1.3 |
| BrightHR | ✅ Yes | `app.brighthr.com` | TLS 1.3 |
| Deel | ✅ Yes | `app.deel.com` | TLS 1.3 |

#### Security and IT

| Tool | Post-quantum encryption | Host we tested | TLS |
|---|---|---|---|
| 1Password | ✅ Yes | `my.1password.com` | TLS 1.3 |
| GitHub | ❌ Not yet | `github.com` | TLS 1.3 |
| LastPass | ✅ Yes | `lastpass.com` | TLS 1.3 |

#### Cloud and hosting

| Tool | Post-quantum encryption | Host we tested | TLS |
|---|---|---|---|
| 123 Reg | ✅ Yes | `sso.123-reg.co.uk` | TLS 1.3 |
| AWS console | ✅ Yes | `signin.aws.amazon.com` | TLS 1.3 |
| Azure portal | ✅ Yes | `portal.azure.com` | TLS 1.3 |
| Cloudflare dashboard | ✅ Yes | `dash.cloudflare.com` | TLS 1.3 |
| Fasthosts | ❌ Not yet | `login.admin.fasthosts.co.uk` | TLS 1.2 |
| GoDaddy | ❌ Not yet | `sso.godaddy.com` | TLS 1.2 |
| IONOS | ❌ Not yet | `login.ionos.co.uk` | TLS 1.2 |

<!-- TABLE:END -->

Some tools (like Salesforce and Zendesk) also run on a separate domain for each customer. We don't test those.

### How to read it

- **✅ Yes:** the host we tested accepts post-quantum key exchange. If your browser is up to date, your connection to it is protected against harvest now, decrypt later.
- **🟡 Partly:** some of the servers behind that host accept it and some don't. This often means they're part way through switching it on.
- **❌ Not yet:** the host we tested doesn't accept post-quantum key exchange yet. The connection is still secure today. It just doesn't have the new protection. For a big provider, this usually means wait, not act. They'll switch it on through updates, and you'll see it change here.
- **⚠️ Couldn't test:** the test didn't get an answer this time. It'll try again next week.

### What it doesn't tell you

Be careful not to read more into this than it says. The table checks **one thing**: whether the key exchange on the connection to **one login host** per tool is post-quantum.

It doesn't check:
- how the service stores your data
- its certificates and signatures (almost nobody has switched those yet, it's the next stage)
- other parts of the service, like its mobile app, API, email servers or other websites
- other post-quantum options apart from `X25519MLKEM768` (see [How the test works](#how-the-test-works))

A ❌ isn't a reason to stop using a tool. If you're choosing or renewing one, it's a good thing to ask about (see [Questions for suppliers](templates/questions-for-suppliers.md)).

---

## What should I do?

### If you run a small business on off-the-shelf tools

Most of this will happen for you through updates. Focus on the few things you control.

- [ ] List the tools and services you rely on, and check them in the table above
- [ ] If a tool you use is ❌, there's nothing to do. It'll come through updates, and this table re-checks every Monday.
- [ ] Check your own website (see [Check your own site](#check-your-own-site))
- [ ] If your website host is ❌ in the table, check your site. The table tests the host's login page, not the sites it hosts. If your site says no, a hosting update or putting it behind Cloudflare usually fixes it.
- [ ] Keep your browser updated. Chrome, Edge and Firefox already support post-quantum encryption.
- [ ] Keep other software and devices updated too
- [ ] When you buy or renew a tool, use the [questions for suppliers](templates/questions-for-suppliers.md). That's when you have leverage.
- [ ] Note any data you must keep private for 7+ years (customer records, contracts, health data). That's what harvest now, decrypt later goes after.

### If you build your own software

You're the supplier your customers will ask.

- [ ] Find where your code and infrastructure use RSA or elliptic curve: TLS, signed tokens (JWT), SSH keys, certificates, stored keys
- [ ] Turn on hybrid ML-KEM where your stack already supports it (Go 1.24+, OpenSSL 3.5+ and Cloudflare have it, and the big cloud providers are rolling it out)
- [ ] Keep algorithms in config and shared libraries, not hard-coded, so you can swap them later
- [ ] Write down your post-quantum plan. Customers and supplier questionnaires will ask for it.

### If you look after IT for other businesses

Your clients will ask you. Some probably already have.

- [ ] Run your clients' main sites through the [scanner](#check-your-own-site)
- [ ] Start a simple list per client of systems that use encryption (VPNs, firewalls, email, remote access, line-of-business apps)
- [ ] Ask your hardware and software vendors for their roadmaps. You have real vendor relationships here (firewalls, VPNs, line-of-business software), so asking is worth it. The [questions for suppliers](templates/questions-for-suppliers.md) are a good start.
- [ ] Share the [one-pager](templates/one-pager.md) with clients who want the short version

---

## The official timelines

| Who | What they say |
|---|---|
| 🇬🇧 UK, [NCSC](https://www.ncsc.gov.uk/guidance/pqc-migration-timelines) | **2028:** know what you have and plan. **2031:** move your most important systems. **2035:** finish. The NCSC says that for small businesses using standard IT, most of this should happen through updates from their suppliers. |
| 🇪🇺 EU, [Coordinated roadmap](https://digital-strategy.ec.europa.eu/en/library/coordinated-implementation-roadmap-transition-post-quantum-cryptography) | **End of 2026:** EU countries start. **End of 2030:** high-risk uses moved. **End of 2035:** medium-risk uses moved, and as much of the rest as possible. |
| 🇦🇺 Australia, [ASD](https://www.cyber.gov.au/business-government/secure-design/planning-for-post-quantum-cryptography) | Stop using traditional asymmetric cryptography (RSA, ECDH, ECDSA) **by the end of 2030**. |
| 🇺🇸 US, [NIST](https://doi.org/10.6028/NIST.IR.8547) | Federal systems aim to finish by **2035**. The most sensitive federal systems must switch key exchange **by the end of 2030** and signatures by the end of 2031 ([Executive Order 14412](https://www.whitehouse.gov/presidential-actions/2026/06/securing-the-nation-against-advanced-cryptographic-attacks/)). |

On 1 December 2026 the UK NCSC [said its advice hasn't changed](https://www.ncsc.gov.uk/news/ncsc-statement-on-recent-post-quantum-cryptography-research), after Anthropic published new AI-made research on the maths behind post-quantum encryption. The NCSC said the research doesn't threaten the standard post-quantum algorithms. Keep following the timeline, with a focus on 2031 for high-priority systems.

---

## Check your own site

**Option 1: one line in your terminal** (needs OpenSSL 3.5 or newer, check with `openssl version`; works on Linux, macOS with Homebrew OpenSSL, and Git Bash or WSL on Windows)

```bash
openssl s_client -connect yoursite.com:443 -tls1_3 -groups X25519MLKEM768 </dev/null 2>&1 | grep "group: X25519MLKEM768"
```

If it prints `Negotiated TLS1.3 group: X25519MLKEM768`, your site supports post-quantum key exchange. If it prints nothing, it doesn't yet.

Don't just check whether OpenSSL connects. An older server can still connect without post-quantum, so the `grep` is what tells you the answer.

**Option 2: this repo's scanner** (needs [Go](https://go.dev/dl/) 1.25 or newer)

```bash
go run github.com/thesamrostami/is-it-quantum-safe/scanner@latest -host yoursite.com
```

**Option 3: in your browser.** [Cloudflare Radar](https://radar.cloudflare.com/post-quantum) has a free host checker.

If your site says no, it's often a hosting or software update away. Ask your host or CDN about **hybrid ML-KEM (X25519MLKEM768)**.

---

## Templates

- [Questions for suppliers](templates/questions-for-suppliers.md): 5 questions to ask when you're choosing or renewing a tool or supplier. Works as an email too.
- [One-pager for your boss or clients](templates/one-pager.md): what this is and what we're doing, in one page

---

## How the test works

Every Monday a [GitHub Action](.github/workflows/scan.yml) runs the [scanner](scanner/main.go) against every host in [data/tools.csv](data/tools.csv):

1. A normal connection, to record the TLS version and check the site is up
2. Five connections that offer **only** the hybrid post-quantum option `X25519MLKEM768`. If they all work, it gets a ✅. If some work and some are turned down, it gets a 🟡. If none work, it gets a ❌.

We try five times because big services run many servers behind one name. While they're switching it on, some servers have it and some don't.

`X25519MLKEM768` is the hybrid option browsers like Chrome, Edge and Firefox use today. A small number of servers support other post-quantum options instead. Those would show as ❌ here even though they have some protection.

We test the host where customers log in (or the main site, where login happens there). If you think we've picked the wrong one, please tell us.

The scan runs from GitHub's servers, mostly in the US, so results can differ a little from what UK users see.

Full results are in [results/latest.json](results/latest.json). Every week is added to [results/history.csv](results/history.csv), so you can see who switched on and when.

---

## Help improve it

- **Tool missing?** Add a line to [data/tools.csv](data/tools.csv) and open a pull request. Use the host where customers log in.
- **Result looks wrong?** Maybe we're testing the wrong host. [Open an issue](https://github.com/thesamrostami/is-it-quantum-safe/issues/new?template=wrong-result.md) and tell us which one to test.
- **You work at one of these companies?** Corrections are very welcome.

---

Made by [Sam Rostami](https://sam-rostami.com). This is practical guidance, not security or legal advice. Check anything important with your IT provider.

MIT licence.
