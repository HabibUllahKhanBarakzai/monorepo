# Preloved — A Peer-to-Peer Fashion Resale Marketplace for Pakistan

Product plan v0.1 — August 2026

---

## 1. The one-line thesis

Pakistan has enormous latent secondhand supply and a young mobile-first population, but **no true peer-to-peer fashion marketplace** — because the three things Vinted depends on (card payments, cheap reliable parcels, destigmatised secondhand) are all broken here. The opportunity is not "Vinted for Pakistan." It is **"resale for the desi wardrobe"**: start with high-value occasion wear and designer lawn, where the economics survive Pakistan's logistics costs and the cultural framing is aspiration rather than poverty, then expand down-market once trust and habit exist.

---

## 2. Market research findings

### 2.1 The demand side is real and large

| Signal | Figure                                                                  |
|---|-------------------------------------------------------------------------|
| Internet users | ~117M, 45.6% penetration (Oc[t 2025)                                    |
| Mobile connection penetration | 82.6% of population; 79.5% of connections are 3G/4G/5G                  |
| Smartphone usage | 71.6% (Economic Survey); mobile data 9.71 GB/user/month (Mar 2026)      |
| TikTok users | ~66.9M — 5th largest market globally                                    |
| Fashion e-commerce | ~US$90M/month revenue (Feb 2026); apparel = ~55% of it                  |
| Fashion e-comm CAGR | ~9.9% (2025–29), to ~US$1.54B by 2029                                   |
| Secondhand clothing imports | **1.137M tonnes / US$511M** in FY25 — a record, and the world's largest |
| Social commerce | Fashion = 28% of social commerce sales                                  |

Two things stand out. First, secondhand clothing cons]()umption in Pakistan is already **massive** — it's just entirely offline (landa bazaar) or informal (Instagram). Second, TikTok scale relative to e-commerce scale means discovery is social, not search-led.

### 2.2 The competitive landscape has a hole in the middle

**Curated consignment (ops-heavy, supply-capped)**
- **Secret Stash** (est. Dec 2014) — luxury designer bags/shoes/accessories, anonymous buying and selling, in-house authentication with a quality score (rejects below 6/10), fixed commission. Proved that Pakistani women *will* buy and sell preloved designer goods. But every item passes through their hands, so GMV is bounded by their warehouse and staff.
- **The Phir Story** — consignment for preloved Pakistani designer wear including bridal, but US-facing (free US shipping, US phone number). Diaspora, not domestic.
- **Khazanay** (2015), **Mega Thrift Store**, **Online Thrift Store**, **Preloved Labels**, **ThriftShop.pk**, **Imported Thrifting** — these are **retailers, not marketplaces**. They buy landa bales by the kilo and resell. Single-inventory, no network effect.

**Instagram / DM commerce (huge, informal, untrustworthy)**
- Thousands of sellers source from landa at per-kilo wholesale rates, shoot it aesthetically, take DMs, get a bank transfer, ship. Profit (Pakistan Today) called it the "online landa arbitrage racket." No escrow, no returns, no recourse, no discovery beyond the algorithm.
- This is the real incumbent. It is also the best source of initial supply.

**Classifieds**
- **OLX Pakistan** — #2 Pakistani e-commerce property by traffic, genuine C2C, but **no logistics and no payments**. Buyers and sellers arrange their own transport. Fashion barely works in a meet-in-person classifieds model.

**Marketplace-ish**
- **Pakistan Thrifts** — closest to the target model: 500+ verified sellers, 8/10+ condition bar, free listing, sellers keep ~95%. But negotiation happens over **WhatsApp**, which means no escrow, no measurable GMV, no protection. It's a directory with a checkout bolted on.

> **The gap:** nobody offers *free listing + managed shipping + held funds + dispute resolution* for peer-to-peer fashion. That combination is the entire product.

### 2.3 The three structural obstacles

**(a) COD dominance is a C2C killer, and must be designed around.**
COD is 85–90% of Pakistani online orders. Industry Return-to-Origin rates run **30–45%**, with well-optimised stores below 15%. In B2C retail an RTO is a restocking cost. In C2C it is catastrophic: the seller has already shipped a **one-of-one** item, paid to ship it, waited, and gets it back damaged or not at all — and quits. Any plan that accepts naive COD will bleed sellers faster than it acquires them.

**(b) You cannot legally hold buyer money without a partner.**
Marketplaces performing payment-aggregator functions need SBP authorisation. A PSP licence requires a Companies Act 2017 entity with **Rs 200,000,000 paid-up capital** and a **12–16 month** process (in-principle approval, pilot, technical audits). Critically, SBP now permits **EMIs to offer escrow services for domestic e-commerce**. So: partner with a licensed EMI/PSP, never build the rails.

**(c) The tax regime now treats marketplaces as collection agents.**
Under the Finance Act 2025 / SRO 1429(I)/2025: **1% withholding** on digital or banking payments via payment intermediaries, **2% on COD** via couriers, final tax on the seller's income. Intermediaries and couriers withhold; **online marketplaces must file monthly statements (STR-34/35/36) by the 10th**. Finance Act 2026 goes further — electronic marketplace operators must **register with FBR and collect sales tax** on facilitated supplies.

This is a compliance cost, but read it strategically: **it is a moat.** An Instagram seller taking bank transfers cannot comply. A registered marketplace that handles withholding and filing on the seller's behalf turns a burden into a feature ("we handle your tax"), and regulatory pressure will progressively squeeze informal competitors.

### 2.4 The lesson from India

India's resale sector has produced more failures than winners. Confidential Couture (designer resale, 2014) launched into a market where customers didn't want family or partners knowing they bought or sold secondhand. Recurring causes of death: **cultural taboo, fragmentation, ops-heavy authentication that doesn't scale, and unit economics that don't clear on low-value items**. Pakistan's version of the taboo is the word *landa* — associated in national discourse with a poverty crisis (World Bank: ~45% below the poverty line), not with sustainability.

**Implication: never use the word landa, never lead with "cheap," never lead with sustainability either.** Lead with *closet economics and access to brands you couldn't otherwise afford.*

---

## 3. Strategy

### 3.1 The wedge: women's occasion wear + designer lawn

Pick one category and win it completely before broadening. The wedge is **women's formal / semi-formal / bridal and designer lawn (stitched and unstitched)**. Reasons, in order of importance:

1. **Unit economics clear.** AOV of PKR 5,000–50,000+ means a PKR 250–400 parcel is 1–5% of order value. A resold PKR 800 t-shirt — Vinted's bread and butter — is structurally unprofitable to ship in Pakistan. Start where the maths works.
2. **Genuine under-utilisation.** A bridal or mehndi outfit is worn once. A designer lawn suit is worn two or three times, and the annual drop cycle manufactures "last season" supply on a predictable calendar. This is the highest-latent-value idle inventory in the country.
3. **Zero stigma.** "Preloved designer" already has social permission — Secret Stash spent a decade establishing it. We inherit the category legitimacy and remove its ceiling by going peer-to-peer.
4. **Fit is forgiving.** Shalwar kameez tolerates size variance far better than western tailoring, and *unstitched fabric has no size at all*. Sizing mismatch is the #1 driver of returns in western resale — this category structurally suppresses it. That is a real, defensible advantage and it directly protects the RTO rate.
5. **Inherently shareable.** Outfit content performs on Instagram and TikTok. Discovery is nearly free.

Expansion order after the wedge is proven (see §7): **kids' wear** (fastest outgrow cycle, highest resale frequency, mothers are already the core user) → **men's sneakers and streetwear** (Pakistan Thrifts demonstrates demand and willingness to pay) → **bags, jewellery, shoes** → **general womenswear / casual** → open catalogue.

### 3.2 Positioning

> **"Your wardrobe is worth money. Someone else's wardrobe is your next favourite outfit."**

Anchor on **access and value**, not thrift. Marketing language: *preloved, second-season, closet, archive, resale.* Banned: *landa, used, secondhand, cheap, charity.*

### 3.3 Business model

Copy Vinted's core asymmetry, because it is the correct answer to a cold-start supply problem: **free to list, free to sell, buyer pays for protection.** Vinted's buyer protection fee is roughly a fixed amount plus ~5% of sale price, and it drives 75–80% of their revenue — €1.1B on €10.8B GMV in 2025.

**Launch pricing**
| Line | Rate | Notes |
|---|---|---|
| Listing | Free | Non-negotiable. Sellers here have never paid to list. |
| Seller commission | **0%** | The single loudest acquisition message vs. consignment competitors taking 15–30%. |
| Buyer protection fee | **5% + PKR 50** | Funds escrow, disputes, refunds. Shown as a line item, never hidden. |
| Shipping | Pass-through + small margin | Negotiated bulk rates beat what any individual can get; that spread is honest margin. |
| Promoted listings / bumps | Phase 3 | Do not introduce before liquidity exists — it monetises scarcity that doesn't exist yet. |
| Pro seller subscriptions | Phase 3 | For converted Instagram shops with volume. |

At a PKR 8,000 AOV, take rate is ~5.6% plus shipping spread. Deliberately thin at launch — buy liquidity first.

---

## 4. The trust architecture (this *is* the product)

Everything else is CRUD. Get this wrong and nothing else matters.

### 4.1 Payments: prepaid-first, COD as a gated privilege

The default flow is **prepaid into escrow**, made attractive rather than mandatory:
- Free or subsidised shipping on prepaid orders.
- Instant refund to wallet on dispute (no bank round-trip).
- Prepaid-only access to new drops and reserved items.

COD exists — refusing it entirely forfeits 85%+ of the market — but it is **engineered**:
1. **Non-refundable advance.** Buyer prepays the shipping fee (~PKR 250–350) via wallet; the remainder is COD. This is the standard Pakistani RTO countermeasure and it works because it converts a free option into a small commitment.
2. **Earned eligibility.** COD is locked for new accounts until one successfully delivered prepaid order. Trust score governs the COD ceiling thereafter.
3. **Order confirmation gate.** Automated WhatsApp/IVR confirmation before pickup; unconfirmed orders never dispatch. This alone is worth several RTO points.
4. **Seller opt-out.** Sellers may decline COD on items above a threshold they set. Their choice, their inventory.
5. **RTO insurance pool.** A slice of the buyer protection fee funds return-shipping reimbursement for sellers hit by a refused COD. Removes the single biggest reason a seller would churn after one bad experience.

**Target: RTO under 15% by month 9.** Instrument it from day one — it is the make-or-break metric.

### 4.2 Escrow and payouts

Buyer funds are held by a licensed **EMI/PSP partner** (evaluate Safepay, PayFast, XPay, NayaPay, Alfa Payment Gateway) with escrow permission. Release on `delivered + 48h inspection window`, matching Vinted's dispute window. Wallet balance withdrawable to bank/IBFT, JazzCash, or Easypaisa — those two wallets alone cover ~112M registered users (~40M MAU combined) and over 60% of shoppers prefer them to cards. Raast for low-cost real-time settlement as partners add support.

**Do not apply for a PSO/PSP licence at launch.** Rs 200M and 12–16 months is a Series A problem, not a seed problem. Revisit when monthly GMV makes the MDR saving (2–3.5% today) exceed the compliance cost.

### 4.3 Identity and accountability

The differentiator over Instagram is that a bad actor here has something to lose.
- **Phone + OTP** on signup; one account per number.
- **CNIC verification required before first payout** above a low threshold. Cheap, culturally normal (every wallet does it), and a serious deterrent — a scammer must burn a real identity.
- **Public seller profile**: join date, items sold, response time, ship-on-time rate, review histogram. Reviews only from completed transactions.
- **Anonymity option for buyers.** Secret Stash's anonymity guarantee exists for a reason: some women do not want to be publicly identified as reselling their wedding clothes. Real names never shown; display handles only; shipping addresses visible only to the courier layer, never to the counterparty.

### 4.4 Condition, authenticity, disputes

Full manual authentication does not scale — it is precisely what capped Secret Stash. Use **tiered assurance**:
- **Standard (default):** structured condition disclosure. Mandatory 5-photo minimum with a required tag/label shot and a required flaw shot. A standardised condition ladder (`New with tags → Like new → Good → Fair`) with written definitions, plus a mandatory free-text flaw field.
- **Verified (opt-in, paid):** for items above a value threshold, route through a Lahore/Karachi inspection hub for authentication before onward shipping. Charge for it. Reserve it for the top ~5% of GMV where it pays for itself.
- **Disputes:** buyer opens within 48h with photo evidence, structured reason codes, funds stay held, decision SLA of 72h. Publish the rules. Perceived arbitrariness in dispute handling churns sellers faster than losses do.

### 4.5 Logistics

Aggregate, don't marry one carrier. **PostEx** carries roughly 7 of every 10 COD parcels nationally; **Trax**, **Leopards**, **M&P**, **TCS** and **Rider** fill gaps. Build a thin carrier-abstraction layer with per-city, per-carrier performance routing from day one.

The hard problem specific to C2C: **single-parcel pickups scattered across a city are expensive**, unlike a B2C warehouse with 400 parcels at one dock. Mitigations, in order of preference:
1. **Drop-off points.** Partner with mobile-top-up shops, pharmacies and courier retail outlets in dense areas (Gulberg, DHA, Johar Town, Clifton, Bahria). Seller walks 5 minutes; cost falls sharply.
2. **Batched pickup windows.** Cluster same-area pickups into scheduled slots rather than on-demand.
3. **Self-ship fallback.** Long-tail and small-city sellers ship themselves and enter a tracking number; the system validates it against carrier APIs before releasing escrow. Lower margin, national coverage from launch.

Prepaid labels generated in-app, QR at drop-off, no seller-side printing (most sellers have no printer — this is a common and fatal oversight).

---

## 5. Cold start plan

Marketplaces die of empty shelves. Sequence deliberately.

**Supply first, geography narrow.** Launch **Lahore and Karachi only** — together they concentrate the affluent occasion-wear buyers, the designer-lawn habit, and the courier density that makes pickups affordable. National shipping available, but all acquisition spend targets these two cities until liquidity holds.

**Four seeding motions:**
1. **Convert Instagram sellers.** A few hundred sellers already have inventory, photography skill, and audiences. Offer them free storefronts, escrow that removes their payment risk, and tax handling. They bring their followers. This is the fastest path to a stocked catalogue.
2. **Influencer closet drops.** Recruit 20–40 mid-tier fashion creators to list their actual wardrobes as named "closets." Aspirational supply is also the best possible marketing asset, and it establishes the anti-landa framing on day one.
3. **Concierge listing for high-value sellers.** For the first cohort: we photograph, price and list on their behalf. Unscalable and correct — it is how you learn what pricing and condition disclosure actually need to be.
4. **University and community pockets.** LUMS, IBA, NUST, Kinnaird; plus WhatsApp mother-groups for the kids' category later.

**Time the launch to the calendar.** Pakistani fashion demand is violently seasonal. **Wedding season (Nov–Feb)** and **Ramadan/Eid** are the two spikes. Target soft launch to land **8–10 weeks before wedding season** so supply is stocked when demand arrives. Post-Eid is the best *supply* acquisition window — closets are full of outfits worn exactly once.

**Liquidity target before broadening:** a listing in the wedge category should have **>25% probability of selling within 30 days**. Sell-through, not GMV, is the honest health metric.

---

## 6. Product surface

### 6.1 Non-negotiables for this market

- **Android-first, low-end-device-first.** Target ~2GB RAM devices. APK under 25MB. Aggressive client-side image compression before upload — sellers shoot on phones over patchy 3G, and 28% of mobile users are still on 2G. Listing upload must survive a dropped connection and resume.
- **Roman Urdu search.** Users search *shadi ka joda*, *lawn suit*, *maxi*, *frock*, *khussa* — not "bridal ensemble." Build a transliteration/synonym layer with spelling variants (`shadi`/`shaadi`, `jora`/`joda`/`jorra`). Skipping this makes the catalogue feel empty when it isn't.
- **Urdu UI option**, with number/date localisation and PKR formatting.
- **WhatsApp as a transactional channel** — order confirmation, dispatch, delivery, dispute nudges. Email is close to useless here; WhatsApp is where attention lives. Keep negotiation *in-app* though: the moment a deal moves to WhatsApp you lose escrow, GMV visibility, and protection. That is exactly the trap Pakistan Thrifts fell into.
- **Video-first listings.** Short clips of drape and fabric convert far better than stills for eastern wear, and match TikTok-native user behaviour.

### 6.2 Category-specific listing model

Generic apparel schemas fit Pakistani fashion badly. Model it properly:
- **Stitched vs unstitched** as a first-class distinction. Unstitched needs *metres of fabric* and *number of pieces (1/2/3-piece)*, not a size.
- **Measurement fields, not just labels.** Kameez length, shalwar/trouser length, bust, shoulder — Pakistani tailoring has no reliable standard sizing, so measurements are the only trustworthy signal, and they suppress returns.
- **Structured brand + collection + year.** Designer lawn is sold by collection (e.g. brand + "Summer '25"), which is how buyers actually search and how comparable pricing gets computed.
- **Occasion tags:** mehndi, baraat, walima, nikkah, eid, casual, office.
- **Fabric:** lawn, chiffon, organza, velvet, silk, khaddar, jamawar.
- **Pricing guidance.** Show sellers a suggested range from comparable sold items and original retail. Over-pricing is the most common reason a first listing fails, and a failed first listing is the most common reason a seller never returns.

### 6.3 Feature scope by phase

**MVP (must ship)** — auth + phone OTP, listing creation with guided condition disclosure, category taxonomy, search + filters with Roman Urdu, item page, offers/negotiation in-app, escrow checkout (prepaid + gated COD), carrier label generation, order tracking, wallet + payout to bank/JazzCash/Easypaisa, reviews, dispute flow, seller profile, WhatsApp notifications, FBR monthly statement export.

**Fast follow** — bundles (multi-item purchase from one seller, shared shipping — a major Vinted mechanic that raises AOV and cuts per-item shipping cost), saved searches with alerts, "closet" follow graph, Verified authentication tier, drop-off point network, referral loop.

**Later** — live selling (TikTok Shop is *not* yet broadly available to Pakistan-registered sellers, so an in-app live channel is a genuine opening), promoted listings, Pro subscriptions, rental for bridal, AI-assisted listing from photos, expansion cities, diaspora shipping (UK/US/UAE — where Phir Story already found demand).

---

## 7. Roadmap

| Phase | Window | Goal | Exit criteria |
|---|---|---|---|
| **0 — Validate** | Weeks 0–8 | Prove supply intent and price expectations before building. WhatsApp/Instagram concierge: 50 real transactions, hand-operated. Sign EMI/escrow LOI, sign 2 couriers, register company + FBR. | 50 completed transactions; ≥30% of sellers relist; documented pricing and condition norms |
| **1 — MVP** | Months 2–5 | Ship the wedge in Lahore + Karachi. 500 sellers, 5,000 listings, escrow live, gated COD live. | 25% 30-day sell-through; RTO <25%; dispute rate <5% |
| **2 — Liquidity** | Months 5–10 | Bundles, saved searches, follow graph, drop-off network, Verified tier. Time to wedding season. | 30-day sell-through >30%; RTO <15%; 40% of GMV prepaid; repeat purchase rate >25% |
| **3 — Broaden** | Months 10–18 | Kids' wear, then men's sneakers/streetwear. Promoted listings + Pro subscriptions on. Islamabad, Faisalabad, Multan, Peshawar. | Positive contribution margin per order; >50% of GMV from repeat buyers |
| **4 — Scale** | Months 18–30 | Live selling, rental for bridal, diaspora corridor. Evaluate own PSP licence. | Category leadership in preloved occasion wear; GMV run-rate supporting Series A |

---

## 8. Metrics

**North star:** *monthly completed transactions* — not GMV, not GMV, not app downloads. It's the only number that reflects both sides working.

**Health**
- 30-day sell-through by category (liquidity)
- Listings created per active seller per month (supply velocity)
- Seller D30 relist rate (did their first sale feel good?)
- Buyer D30 repeat purchase rate

**Risk — watch daily**
- **RTO rate** (existential; target <15%)
- Dispute rate and resolution time
- Prepaid share of orders (should climb every month)
- Off-platform leakage: share of conversations mentioning WhatsApp/phone numbers

**Economics**
- Contribution margin per order (protection fee + shipping spread − payment MDR − RTO cost − support cost)
- CAC by channel vs. 6-month buyer contribution

---

## 9. Risks

| Risk | Severity | Mitigation |
|---|---|---|
| **RTO destroys seller trust** | Existential | Prepaid-first incentives, advance shipping fee, COD earned by trust score, order confirmation gate, RTO insurance pool. Instrument from day one; treat >25% as a stop-and-fix. |
| **Off-platform leakage to WhatsApp** | Existential | Make on-platform strictly better: escrow, protection, labels, RTO cover. Mask contact details. Never punish without also offering benefit — punishment alone drives users off entirely. |
| **Supply cold start** | High | Convert existing Instagram sellers rather than create sellers from nothing. Concierge listing for the first cohort. |
| **Counterfeits (esp. "designer replica" lawn)** | High | Replica lawn is an entire visible industry here — a mislabelled replica is the most likely dispute. Explicit replica policy (allowed only if labelled "replica"; misrepresentation = permanent ban), required tag photography, Verified tier for high value, buyer protection covers not-as-described. |
| **Regulatory / licensing missteps** | High | Partner with licensed EMI/PSP from day one; never touch funds directly. Budget for FBR registration, sales tax collection, and monthly STR filings as core engineering, not an afterthought. |
| **Category stigma** | Medium | Aspirational framing, designer wedge, influencer closets, buyer anonymity. Never say landa. |
| **Low AOV expansion kills margin** | Medium | Do not open the general catalogue until bundles work; bundles are what make sub-PKR-1,500 items shippable at all. |
| **Incumbent response (OLX adds payments/shipping)** | Medium | Their fashion UX and trust model are wrong for this category; category depth (measurements, occasions, collections) is the defence. |
| **Currency/macro squeeze on discretionary spend** | Medium | Genuinely counter-cyclical — hard times push people *toward* resale, on both sides. |

---

## 10. Technical direction

Given `pyproject.toml` targeting Python ≥3.14:

- **Backend:** Django + DRF. Chosen over FastAPI deliberately — the admin, auth, permissions and migration story matter more than raw async throughput for a marketplace, and dispute/moderation tooling is otherwise weeks of bespoke work. Postgres (full-text + `pg_trgm` for Roman Urdu fuzzy matching). Redis + Celery for label generation, webhooks, notifications, payout batching.
- **Search:** Postgres FTS with a hand-built Roman Urdu synonym dictionary at MVP; Typesense/Meilisearch when the catalogue exceeds ~100k listings.
- **Mobile:** one codebase — React Native or Flutter. Android is the priority build; iOS follows. Web is SEO surface and buyer-side browse, not the primary funnel.
- **Media:** direct-to-S3/R2 uploads with client-side compression and resumable transfer; aggressive CDN + WebP/AVIF.
- **Integration layer:** abstract behind interfaces from day one — `PaymentProvider`, `Carrier`, `NotificationChannel`. Every one of these partners will be swapped or supplemented within 18 months. Write them as pluggable adapters, not inline calls.
- **Money:** integer minor units (paisa) everywhere. Immutable double-entry ledger for wallet, escrow, payouts, fees and withholding. Never floats, never mutable balances.
- **Compliance as code:** withholding calculation (1% digital / 2% COD) and monthly STR-34/35/36 statement generation belong in the domain model from the first migration, not bolted on at year-end.

---

## 11. First two weeks

1. **Don't build yet.** Run the Phase 0 concierge experiment on Instagram + WhatsApp. 50 hand-brokered transactions in the wedge category will teach you more about pricing, condition language and RTO behaviour than three months of engineering.
2. **Talk to 20 sellers and 20 buyers.** Specifically: existing Instagram thrift sellers (what breaks for them today?) and women who have bought preloved designer wear (what made them hesitate?).
3. **Open EMI/escrow conversations now** — Safepay, PayFast, XPay, NayaPay. Lead times here are long and they gate the MVP.
4. **Get courier rate cards** from PostEx, Trax and Leopards for single-parcel pickup, including RTO cost. Model contribution margin at PKR 3,000 / 8,000 / 25,000 AOV; if it doesn't clear at 8,000, the wedge needs to move upmarket.
5. **Register the company and FBR profile.** 12–16 month lead times exist in this market; start the clock on anything with one.

---

## Sources

- [DataReportal — Digital 2026: Pakistan](https://datareportal.com/reports/digital-2026-pakistan)
- [PhoneWorld — Pakistan smartphone usage 71.6%](https://www.phoneworld.com.pk/pakistan-smartphone-usage-71-percent-economic-survey-2026/)
- [Bloom Pakistan — mobile data usage record](https://bloompakistan.com/mobile-data-usage-in-pakistan-hits-record-9-71gb-per-user-in-march-2026/)
- [ECDB — Apparel eCommerce Market in Pakistan](https://ecommercedb.com/markets/pk/apparel)
- [Statista — Fashion, Pakistan](https://www.statista.com/outlook/emo/fashion/pakistan)
- [ProPakistani — Pakistan's second-hand clothing imports hit record high](https://propakistani.pk/2025/08/15/pakistans-second-hand-clothing-imports-hit-record-high/)
- [Profit (Pakistan Today) — Online landa: the Instagram 'thrift store' arbitrage racket](https://profit.pakistantoday.com.pk/2021/10/10/online-landa-the-instagram-thrift-store-arbitrage-racket/)
- [Profit — How big is the landa bazaar?](https://profit.pakistantoday.com.pk/2026/03/23/how-big-is-the-landa-bazaar-and-is-it-strangling-local-shoe-manufacturers/)
- [Dawn — Society: Priced out of the landa bazaar](https://www.dawn.com/news/1892168)
- [Rest of World — Instagram is fueling a thrifting boom across South Asia](https://restofworld.org/2022/instagram-thrifting-culture-south-asia/)
- [Fast Company — Entrepreneurs moving Pakistan's secondhand market online](https://www.fastcompany.com/90956788/pakistan-economy-swag-kicks-secondhand)
- [Secret Stash — Our Story](https://www.secretstash.pk/pages/our-story) · [Sell With Us](https://www.secretstash.pk/pages/sell-with-us) · [Dawn — Style: Anything for pre-loved](https://www.dawn.com/news/1828314)
- [The Phir Story](https://thephirstory.com/)
- [Pakistan Thrifts](https://www.pakistanthrifts.com/)
- [OLX Pakistan](https://www.olx.com.pk/)
- [Business of Fashion — What's Holding Back India's Resale Market?](https://www.businessoffashion.com/articles/global-markets/whats-holding-back-indias-resale-market/)
- [Vinted — Buyer Protection fee](https://www.vinted.com/help/342-buyer-protection-fee-on-vinted) · [Failory — Vinted business model 2026](https://www.failory.com/blog/vinted-business-model) · [Sharetribe — How does Vinted make money](https://www.sharetribe.com/how-to-build/how-does-vinted-make-money/)
- [XSTAK — Payment gateways in Pakistan](https://www.xstak.com/blog/payment-gateways-in-pakistan) · [Simpaisa — Pakistan's digital payment revolution 2026](https://www.simpaisa.com/blogs/pakistans-digital-payment-revolution-2026-stats-trends-whats-next/)
- [SBP — Payment System Operators & Providers](https://www.sbp.org.pk/ps/PSOSP.htm) · [Rules for PSOs and PSPs (PDF)](https://www.sbp.org.pk/psd/2014/C3-Annex.pdf) · [Courting the Law — Pakistani law and online marketplaces](https://courtingthelaw.com/2021/11/03/commentary/pakistani-law-and-online-marketplaces-an-enigma/)
- [FBR Circular No. 02 of 2025-26 (PDF)](https://download1.fbr.gov.pk/Docs/202584118361586CircularNO02of2025-26SalesTax&FederalExcise.pdf) · [VATupdate — Withholding tax on domestic digital sales](https://www.vatupdate.com/2025/08/24/pakistan-introduces-withholding-tax-on-domestic-digital-sales-via-online-marketplaces/) · [KPMG — Finance Act 2026 measures](https://kpmg.com/us/en/taxnewsflash/news/2026/07/pakistan-tax-customs-measures-finance-act-2026.html)
- [TrackMyOrder — COD return rate in Pakistan](https://trackmyorder.pk/blog/shopify-tips/cod-return-rate-pakistan-shopify) · [DHL — Reducing COD returns in Pakistan](https://www.dhl.com/discover/en-pk/e-commerce-advice/e-commerce-best-practice/subscription-marketing/how-pakistani-e-commerce-sellers-can-reduce-cod-returns) · [XSTAK — Courier services for e-commerce](https://www.xstak.com/blog/courier-services-for-ecommerce)
- [WeProms — TikTok Shop Pakistan guide 2026](https://weproms.com/blog/tiktok-shop-pakistan-ecommerce-guide/)
