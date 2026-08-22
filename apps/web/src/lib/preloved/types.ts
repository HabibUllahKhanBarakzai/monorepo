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
export type PublicListing = components["schemas"]["PublicListing"];
export type PublicListingSummary = components["schemas"]["PublicListingSummary"];
export type PublicListingSeller = components["schemas"]["PublicListingSeller"];
export type MarketplaceSearchResult = components["schemas"]["MarketplaceSearchResult"];
export type MarketplaceSearchInterpretation = components["schemas"]["MarketplaceSearchInterpretation"];
export type ListingStatus = components["schemas"]["ListingStatus"];
export type InventoryMode = components["schemas"]["InventoryMode"];
export type MediaAsset = components["schemas"]["MediaAsset"];
export type ListingIntakeSession = components["schemas"]["ListingIntakeSession"];
export type ListingIntakeTurnDraft = components["schemas"]["ListingIntakeTurnDraft"];
export type ListingIntakeTurn = components["schemas"]["ListingIntakeTurn"];
export type ListingIntakeFields = components["schemas"]["ListingIntakeFields"];
export type Order = components["schemas"]["Order"];
export type OrderStatus = components["schemas"]["OrderStatus"];
export type OrderAction = components["schemas"]["OrderAction"];
export type OrderFulfilment = components["schemas"]["OrderFulfilment"];
export type OrderDispute = components["schemas"]["OrderDispute"];
export type BuyerRefund = components["schemas"]["BuyerRefund"];
export type SellerPayout = components["schemas"]["SellerPayout"];
export type SellerPaymentSummary = components["schemas"]["SellerPaymentSummary"];
export type PayoutRequest = components["schemas"]["PayoutRequest"];
export type PayoutReadiness = components["schemas"]["PayoutReadiness"];
export type PayoutDestination = components["schemas"]["PayoutDestination"];
export type PayoutDestinationDraft = components["schemas"]["PayoutDestinationDraft"];
export type PayoutDestinationKind = components["schemas"]["PayoutDestinationKind"];
export type MaskedPayoutDestination = components["schemas"]["MaskedPayoutDestination"];
export type Review = components["schemas"]["Review"];
export type ReviewDraft = components["schemas"]["ReviewDraft"];
export type PublicSellerProfile = components["schemas"]["PublicSellerProfile"];
export type SellerReputation = components["schemas"]["SellerReputation"];
export type OrderDraft = components["schemas"]["OrderDraft"];
export type OrderAddress = components["schemas"]["OrderAddress"];
export type PaymentMethod = components["schemas"]["PaymentMethod"];
export type CODOption = components["schemas"]["CODOption"];
export type DeliveryMethod = components["schemas"]["DeliveryMethod"];
export type DemoPaymentConfirmation = components["schemas"]["DemoPaymentConfirmation"];
export type Negotiation = components["schemas"]["Negotiation"];
export type NegotiationProposal = components["schemas"]["NegotiationProposal"];
export type NegotiationStatus = components["schemas"]["NegotiationStatus"];
export type NegotiationStart = components["schemas"]["NegotiationStart"];
export type NegotiationAction = components["schemas"]["NegotiationAction"];
export type Notification = components["schemas"]["Notification"];
export type NotificationCollection = components["schemas"]["NotificationCollection"];
export type NotificationCount = components["schemas"]["NotificationCount"];
export type NotificationKind = components["schemas"]["NotificationKind"];

/** Where `verifyOtp` says the caller should go next. */
export type NextStep = Authentication["next_step"];
