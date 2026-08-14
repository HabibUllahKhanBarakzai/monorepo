/**
 * Domain names for the generated contract types.
 *
 * These are aliases, never redeclarations. Hand-writing a second description of
 * a payments API in a third language is how the three drift, and drift here
 * shows up as a production bug rather than a compile error. Regenerate with
 * `make contracts` after editing `apps/api/openapi.yaml`.
 */
import type { components } from "@/lib/api/schema";

export type Locale = components["schemas"]["Locale"];
export type SelfUser = components["schemas"]["SelfUser"];
export type PublicUser = components["schemas"]["PublicUser"];
export type Verification = components["schemas"]["Verification"];
export type CnicVerification = components["schemas"]["CnicVerification"];

export type Seller = components["schemas"]["Seller"];
export type SellerKind = components["schemas"]["SellerKind"];
export type SellerTerms = components["schemas"]["SellerTerms"];
export type SellerRegistration = components["schemas"]["SellerRegistration"];
export type Storefront = components["schemas"]["Storefront"];
export type FbrStatus = components["schemas"]["FbrStatus"];
export type TrustTier = components["schemas"]["TrustTier"];

export type OtpChallenge = components["schemas"]["OtpChallenge"];
export type Authentication = components["schemas"]["Authentication"];
export type Availability = components["schemas"]["Availability"];
export type City = components["schemas"]["City"];
export type ProfileCompletion = components["schemas"]["ProfileCompletion"];
export type ListingCategory = components["schemas"]["ListingCategory"];
export type ListingDraft = components["schemas"]["ListingDraft"];
export type ListingVariantDraft = components["schemas"]["ListingVariantDraft"];
export type ListingVariant = components["schemas"]["ListingVariant"];
export type Listing = components["schemas"]["Listing"];
export type ListingSummary = components["schemas"]["ListingSummary"];
export type ListingStatus = components["schemas"]["ListingStatus"];
export type InventoryMode = components["schemas"]["InventoryMode"];
export type MediaAsset = components["schemas"]["MediaAsset"];

/** Where `verifyOtp` says the caller should go next. */
export type NextStep = Authentication["next_step"];
