# apps/web — Next.js

Buyer and seller PWA, and the SEO surface for listing discovery.

The internal staff interface lives in `apps/operations`. Legacy `/maintenance`
and `/moderation` URLs redirect there; set `PRELOVED_OPERATIONS_URL` when its
public origin differs from `http://localhost:3100`.

## Constraints from the market

These are requirements, not preferences. Product plan §6.1 has the reasoning.

- **Low-end Android first.** Target ~2GB RAM devices. Test on throttled 3G, not
  on a laptop.
- **Aggressive client-side image compression before upload.** Sellers shoot on
  phones over patchy connections. This is also the single largest lever on both
  perceived speed and AI vision cost.
- **Uploads must survive a dropped connection and resume.**
- **Roman Urdu search.** Users search _shadi ka joda_, _lawn suit_, _maxi_,
  _khussa_ — never "bridal ensemble."
- **Video-first listings.** Short clips of drape and fabric convert far better
  than stills for eastern wear.
- **Negotiation stays in-app.** The moment a deal moves to WhatsApp, escrow,
  GMV visibility and buyer protection are all lost.

## Performance budget

Perceived speed here dominates anything the backend does — the API contributes
single-digit milliseconds to a page that spends over a second fetching images
over 3G. Budget accordingly:

- p75 LCP under 2.5s on throttled 3G
- Server Components for browse and listing detail, so they are indexable
- Responsive `srcset`, WebP/AVIF, CDN, blur placeholders

## API access

The client and its types are generated into `src/lib/api/` from
`apps/api/openapi.yaml` by `make contracts`. Generated output is committed, so a
fresh clone builds without the Go toolchain and CI can detect a stale client.

Do not hand-write request or response types, and do not edit anything under
`src/lib/api/` — both drift from the spec, and drift on a payments surface shows
up as a production bug rather than a compile error.

## Checkout

`/checkout/[listingId]` collects delivery details and displays the API-owned fee
formula. Submitting creates one idempotent order and follows only a validated
HTTPS provider URL (localhost HTTP is allowed in development). Payment details
are never rendered by the Preloved checkout. `/checkout/provider-demo` is a
development-only stand-in for the future provider-hosted page, and
`/checkout/return` renders the order status fetched from the API rather than
trusting return query parameters.
