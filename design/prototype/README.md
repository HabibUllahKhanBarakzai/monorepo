# Preloved experience prototype

A disposable, clickable design prototype for the complete marketplace experience. It deliberately uses plain HTML, CSS, and JavaScript so product decisions can be tested before they become production components.

## Run it

From this directory:

```sh
python3 -m http.server 4173
```

Then open [http://localhost:4173](http://localhost:4173). The prototype uses remote editorial images from Unsplash, so an internet connection is helpful; the UI and interactions still work without them.

## Included flows

- Discovery and category browsing
- Buyer catalogue search with combinable filters
- Natural-language AI search with visible interpretation and refinements
- Listing detail, public seller trust profile, offers, and counteroffers
- Saved listings
- Buyer/seller messages
- Buyer purchase history, delivery inspection, disputes, and verified reviews
- Seller inventory and listing management/moderation readiness
- Buyer and seller profile/settings entry points
- Conversational AI listing creation
- Structured review and draft confirmation
- Shared phone/OTP signup and sign-in
- Personal and boutique seller onboarding
- Buyer delivery, payment, protection, and order confirmation
- Seller order detail, no-printer QR drop-off, courier pickup, and self-shipping
- Buyer order tracking, delivery milestones, and handover code
- Payout identity verification, destination setup, ledger, and tax statement export
- Prepaid checkout with deliberately gated cash on delivery

The seller journey starts from **Sell an item**. Use any phone number to demo a new account, or select **Use existing account demo** to take the returning-account shortcut. New sellers choose a handle and complete seller onboarding before reaching the listing assistant.

The buyer journey starts by opening any listing and selecting **Buy now**. Authentication returns to the selected item, then continues through the first-checkout address, delivery, payment, and order-confirmation screens.

For a direct checkout design review, open [http://localhost:4173/#checkout](http://localhost:4173/#checkout). The screen includes responsive desktop/mobile layouts, courier-only address privacy, home and pickup delivery choices, card and mobile-wallet states, deliberately locked COD education, the exact **5% + PKR 50** protection fee, a 48-hour inspection explanation, dynamic totals, and a hosted payment-provider handoff. Payment credentials are never entered into Preloved; only a verified provider notification should confirm the order. The provider screen and callback are simulated in this disposable prototype.

The offer journey starts from **Make an offer** on a listing. Send an offer, preview the seller counteroffer, and accept it into checkout. After purchase, **Profile → My purchases** exposes tracking, the 48-hour inspection decision, evidence-based disputes, and completed-order reviews.

The listing assistant is deterministic for design review: select **Use example description**, answer the follow-up, use the camera button, and review the completed listing. The photo-first path uses five sample evidence photos. No account or application data is read or written.

## Flow audit

The August 2026 sweep reconciled the prototype with `docs/PRODUCT_PLAN.md`. All user-facing MVP lifecycle states now have a route:

| Journey | Route sequence |
| --- | --- |
| Browse and AI search | `#home` → `#search` → `#listing` → `#public-seller` |
| Offer negotiation | `#listing` → `#offer` → counteroffer → `#checkout` |
| Protected purchase | `#checkout` → `#payment-redirect` → `#order-success` → `#purchases` → `#tracking` |
| Delivery decision | `#purchases` → `#inspection` → `#review` or `#dispute` → `#dispute-status` |
| Listing creation | `#sell` → AI questions/photos/review → `#inventory` → `#listing-manage` |
| Seller fulfilment | `#orders` → `#order-detail` → `#fulfilment` |
| Seller earnings | `#payouts` → `#payout-setup` |

The AI search demo recognizes a small test vocabulary in English and Roman Urdu; production language understanding remains an implementation concern. Operator-only moderation, dispute adjudication, fraud tooling, and FBR reporting are intentionally outside this customer/seller prototype.

## Design relationship

The prototype mirrors the production app's existing tokens and interaction language: a near-black canvas, quiet surfaces, hairline borders, compact type, small radii, and an orchid accent. It is an interaction specification—not production code—and should be translated into typed Next.js components once a flow is approved.
