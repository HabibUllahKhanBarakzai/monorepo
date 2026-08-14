# 0002 — Separate products, variants, offers, and inventory

Status: accepted

## Context

Most Preloved sales are one physical item, but some sellers hold multiple units
and future categories need real variants such as size, colour, or pack size.
The first listing slice stored descriptive product data, seller offer data, and
stock counters together. That kept the initial flow small, but made variants
and multiple offers for one catalogue identity difficult to add safely.

## Decision

Product type and category are independent dimensions of a product:

```text
ProductType ──┐
              ├── Product ──< ProductVariant ──┐
Category ─────┘       │                   ├── ListingVariantOffer
                      └──< Listing ──────────┘
```

- A product type owns attribute assignments and whether each value belongs to
  the product or a variant.
- A category is a hierarchical browsing taxonomy. `category_product_types`
  records which types it accepts and which type the current simple form uses by
  default.
- A product owns shared title, description, category, and product-scoped values.
- A variant is the purchasable configuration and owns variant-scoped values.
- A listing is the seller's offer for a product and owns condition, flaws,
  location, media, moderation, and publication lifecycle.
- `listing_variant_offers` joins the listing to each purchasable variant and is
  the price and stock concurrency boundary. One-of-one offers have exactly one
  unit; tracked offers may hold bulk quantity per variant.

The seller API continues to accept one form. Creation writes the product,
default variant, offer, inventory, attributes, media, and initial status event
in one transaction. A one-of-one seller therefore does not manage catalogue
machinery manually.

## Consequences

- Adding a second variant no longer requires changing listing lifecycle data.
- Another seller can later offer an existing variant with independent price,
  condition, photos, and inventory.
- Attribute scope is explicit and exposed by the category-field API, allowing a
  future form to group shared and variant fields.
- Categories can accept more than one product type without duplicating their
  attribute schemas.
- The application intentionally does not adopt Saleor's channels, warehouses,
  tax classes, or price-listing layers until those capabilities are needed.
- Existing rows are backfilled as one product, one default variant, one offer,
  and one inventory row without changing their public listing IDs.
