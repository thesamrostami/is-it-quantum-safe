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
*The first scan runs automatically when this repo is set up. Results will appear here.*
<!-- TABLE:END -->

Some tools (like Salesforce and Zendesk) also run on a separate domain for each customer. We don't test those.

### How to read it

- **✅ Yes:** the host we tested accepts post-quantum key exchange. If your browser is up to date, your connection to it is protected against harvest now, decrypt later.
- **🟡 Partly:** some of the servers behind that host accept it and some don't. This often means they're part way through switching it on.
- **❌ Not yet:** the host we tested doesn't accept post-quantum key exchange yet. The connection is still secure today. It just doesn't have the new protection.
- **⚠️ Couldn't test:** the test didn't get an answer this time. It'll try again next week.

### What it doesn't tell you

Be careful not to read more into this than it says. The table checks **one thing**: whether the key exchange on the connection to **one login host** per tool is post-quantum.

It doesn't check:
- how the service stores your data
- its certificates and signatures (almost nobody has switched those yet, it's the next stage)
- other parts of the service, like its mobile app, API, email servers or other websites
- other post-quantum options apart from `X25519MLKEM768` (see [How the test works](#how-the-test-works))

A ❌ isn't a reason to stop using a tool. It's a reason to ask them about their plan.

---

## What should I do?

### If you run a small business on off-the-shelf tools

Most of this will happen for you through updates. Your job is to keep track.

- [ ] List the tools and services you rely on
- [ ] Check them in the table above
- [ ] For anything ❌ or missing, send the [email to your suppliers](templates/email-to-suppliers.md)
- [ ] Check your own website (see [Check your own site](#check-your-own-site))
- [ ] Keep software, browsers and devices updated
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
- [ ] Ask your hardware and software vendors for their roadmaps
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

- [Email to your suppliers](templates/email-to-suppliers.md): five questions to ask about their post-quantum plan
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
