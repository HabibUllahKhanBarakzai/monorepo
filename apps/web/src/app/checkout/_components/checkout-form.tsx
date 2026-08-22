"use client";

import { useActionState, useState } from "react";
import Link from "next/link";
import type { City, CODOption, DeliveryMethod, PaymentMethod, PublicListing } from "@/lib/preloved/types";
import { IDLE_CHECKOUT_ACTION_STATE } from "@/lib/checkout/action-state";
import { calculateCheckoutTotals, formatPaisa } from "@/lib/checkout/planners";
import { DELIVERY_OPTIONS, DELIVERY_ORDER, PAYMENT_OPTIONS, PAYMENT_ORDER } from "@/lib/checkout/registry";
import { Callout } from "@/ui/callout";
import { Field, inputClassName, TextInput } from "@/ui/field";
import { SubmitButton } from "@/ui/submit-button";
import { cn } from "@/lib/cn";
import { startCheckout } from "../actions";

export function CheckoutForm({
	listing,
	cities,
	idempotencyKey,
	phone,
	acceptedOfferId,
	itemPricePKR,
	codOption,
}: {
	readonly listing: PublicListing;
	readonly cities: readonly City[];
	readonly idempotencyKey: string;
	readonly phone: string;
	readonly acceptedOfferId?: string;
	readonly itemPricePKR?: number;
	readonly codOption?: CODOption;
}) {
	const [state, action] = useActionState(startCheckout, IDLE_CHECKOUT_ACTION_STATE);
	const [deliveryMethod, setDeliveryMethod] = useState<DeliveryMethod>("home_delivery");
	const [paymentMethod, setPaymentMethod] = useState<PaymentMethod>("card");
	const totals = calculateCheckoutTotals(itemPricePKR ?? listing.price_pkr, deliveryMethod);
	const problems = state.problems ?? {};
	const cover = listing.media[0];

	return (
		<form action={action} className="grid gap-5 lg:grid-cols-[minmax(0,1fr)_22rem] lg:items-start">
			<input type="hidden" name="listing_id" value={listing.id} />
			<input type="hidden" name="idempotency_key" value={idempotencyKey} />
			{acceptedOfferId ? <input type="hidden" name="accepted_offer_id" value={acceptedOfferId} /> : null}

			<div className="rounded-card border-line bg-surface shadow-raised overflow-hidden border">
				<CheckoutSection
					step="1"
					title="Where should we deliver?"
					detail="Used by the courier only. The seller never sees this address."
				>
					<Callout tone="neutral" className="mb-5">
						<strong className="text-ink block">Delivering within Pakistan</strong>
						<span className="text-ink-subtle mt-0.5 block text-xs">
							Courier coverage is confirmed before payment.
						</span>
					</Callout>
					<div className="grid gap-4 sm:grid-cols-2">
						<Field id="first-name" label="First name" problem={problems["address.first_name"]?.message}>
							<TextInput
								id="first-name"
								name="first_name"
								autoComplete="given-name"
								required
								invalid={Boolean(problems["address.first_name"])}
							/>
						</Field>
						<Field id="last-name" label="Last name" problem={problems["address.last_name"]?.message}>
							<TextInput
								id="last-name"
								name="last_name"
								autoComplete="family-name"
								required
								invalid={Boolean(problems["address.last_name"])}
							/>
						</Field>
						<Field
							id="address-line"
							label="House, street and area"
							problem={problems["address.line"]?.message}
							className="sm:col-span-2"
						>
							<TextInput
								id="address-line"
								name="address_line"
								autoComplete="street-address"
								placeholder="e.g. House 18, Street 4, Gulberg III"
								required
								invalid={Boolean(problems["address.line"])}
							/>
						</Field>
						<Field id="city" label="City" problem={problems["address.city"]?.message}>
							<select
								id="city"
								name="city"
								autoComplete="address-level2"
								required
								className={cn(inputClassName, "border-line h-11")}
								defaultValue=""
							>
								<option value="" disabled>
									Choose city
								</option>
								{cities.map((city) => (
									<option key={city.code} value={city.code}>
										{city.name_en}
									</option>
								))}
							</select>
						</Field>
						<Field
							id="landmark"
							label="Nearby landmark"
							aside={<span className="text-ink-subtle text-xs">Optional</span>}
						>
							<TextInput id="landmark" name="landmark" placeholder="Helps the courier find you" />
						</Field>
						<Field
							id="phone"
							label="Phone for courier"
							problem={problems["address.phone"]?.message}
							className="sm:col-span-2"
						>
							<TextInput
								id="phone"
								name="phone"
								defaultValue={phone}
								inputMode="tel"
								autoComplete="tel"
								required
								invalid={Boolean(problems["address.phone"])}
							/>
						</Field>
					</div>
				</CheckoutSection>

				<CheckoutSection
					step="2"
					title="Choose delivery"
					detail="We select a tracked courier based on both cities."
				>
					<div className="grid gap-2">
						{DELIVERY_ORDER.map((key) => {
							const option = DELIVERY_OPTIONS[key];
							return (
								<Choice
									key={key}
									checked={deliveryMethod === key}
									name="delivery_method"
									value={key}
									onChange={() => setDeliveryMethod(key)}
									label={option.label}
									detail={option.detail}
									aside={formatPaisa(option.feePaisa)}
								/>
							);
						})}
					</div>
					<p className="text-ink-subtle mt-3 text-xs">
						Tracking and a four-digit delivery code will appear in your order.
					</p>
				</CheckoutSection>

				<CheckoutSection
					step="3"
					title="How would you like to pay?"
					detail="Prepaid orders receive full payment protection."
					last
				>
					<div className="grid gap-2 sm:grid-cols-2">
						{PAYMENT_ORDER.map((key) => {
							const option = PAYMENT_OPTIONS[key];
							const disabled = key === "cod" && !codOption?.eligible;
							return (
								<Choice
									key={key}
									checked={paymentMethod === key}
									name="payment_method"
									value={key}
									onChange={() => setPaymentMethod(key)}
									disabled={disabled}
									label={option.label}
									detail={option.detail}
									compact
								/>
							);
						})}
					</div>
					<Callout tone="positive" className="mt-3">
						<strong className="text-ink block">
							{paymentMethod === "cod"
								? "Only the shipping fee is paid now"
								: paymentMethod === "card"
									? "Card details stay with the payment provider"
									: "Wallet authorization stays with the provider"}
						</strong>
						<span className="text-ink-muted mt-1 block text-xs leading-5">
							{paymentMethod === "cod"
								? `Authorize ${formatPaisa(codOption?.advance_paisa ?? totals.deliveryPaisa)} shipping on the hosted page, then pay ${formatPaisa(codOption?.amount_due_paisa ?? totals.itemPaisa + totals.protectionPaisa)} to the courier.`
								: "After reviewing the order, you’ll continue to the licensed provider’s hosted page. Preloved never receives your card number, security code, or wallet PIN."}
						</span>
					</Callout>
					{!codOption?.eligible ? (
						<div className="border-line bg-sunken text-ink-subtle rounded-control mt-3 border px-4 py-3 text-xs">
							{codReason(codOption?.reason)}
						</div>
					) : null}
				</CheckoutSection>
			</div>

			<aside className="rounded-card border-line bg-surface shadow-raised overflow-hidden border lg:sticky lg:top-6">
				<div className="border-line flex items-center justify-between border-b px-5 py-4">
					<h2 className="text-ink font-semibold">Order summary</h2>
					<Link href={`/items/${listing.id}`} className="text-accent text-xs">
						Edit
					</Link>
				</div>
				{acceptedOfferId ? (
					<div className="border-positive/30 bg-positive-quiet text-positive border-b px-5 py-3 text-xs font-medium">
						Accepted offer applied
					</div>
				) : null}
				<div className="border-line flex gap-3 border-b p-5">
					{cover ? (
						// Listing media can come from any configured object-store host; the media boundary owns its resizing policy.
						// eslint-disable-next-line @next/next/no-img-element
						<img
							src={cover.url}
							alt={cover.alt_text || listing.title}
							className="rounded-control h-20 w-16 shrink-0 object-cover"
						/>
					) : (
						<div className="rounded-control bg-accent-quiet text-accent grid h-20 w-16 shrink-0 place-items-center text-xl font-semibold">
							{listing.title[0]}
						</div>
					)}
					<div className="min-w-0 flex-1">
						<strong className="text-ink line-clamp-2 text-sm">{listing.title}</strong>
						<span className="text-ink-subtle mt-1 block text-xs">{listing.category_name_en}</span>
						<strong className="text-ink mt-2 block text-sm">{formatPaisa(totals.itemPaisa)}</strong>
					</div>
				</div>
				<div className="space-y-2.5 p-5 text-sm">
					<SummaryLine label="Item" value={formatPaisa(totals.itemPaisa)} />
					<SummaryLine label="Delivery" value={formatPaisa(totals.deliveryPaisa)} />
					<SummaryLine label="Buyer protection" value={formatPaisa(totals.protectionPaisa)} />
					<div className="border-line flex justify-between border-t pt-3 text-base font-semibold">
						<span>{paymentMethod === "cod" ? "Pay now" : "Total"}</span>
						<span>{formatPaisa(paymentMethod === "cod" ? totals.deliveryPaisa : totals.totalPaisa)}</span>
					</div>
					{paymentMethod === "cod" ? (
						<SummaryLine
							label="Due at delivery"
							value={formatPaisa(totals.itemPaisa + totals.protectionPaisa)}
						/>
					) : null}
				</div>
				<div className="px-5 pb-5">
					{state.message ? (
						<Callout tone="critical" className="mb-3">
							{state.message}
						</Callout>
					) : null}
					<SubmitButton size="lg" block pendingLabel="Preparing secure payment">
						{paymentMethod === "cod" ? "Pay shipping and confirm order" : "Continue to secure payment"}
					</SubmitButton>
					<p className="text-ink-subtle mt-3 text-center text-[0.6875rem] leading-4">
						You’ll authorize {formatPaisa(paymentMethod === "cod" ? totals.deliveryPaisa : totals.totalPaisa)}{" "}
						on the provider’s hosted page. Returning alone never marks an unpaid order as paid.
					</p>
				</div>
			</aside>
		</form>
	);
}

function CheckoutSection({
	step,
	title,
	detail,
	last,
	children,
}: {
	readonly step: string;
	readonly title: string;
	readonly detail: string;
	readonly last?: boolean;
	readonly children: React.ReactNode;
}) {
	return (
		<section className={cn("p-5 sm:p-6", !last && "border-line border-b")}>
			<header className="mb-5 flex gap-3">
				<span className="border-accent-line bg-accent-quiet text-accent grid size-7 shrink-0 place-items-center rounded-full border font-mono text-xs">
					{step}
				</span>
				<div>
					<h2 className="text-ink font-semibold">{title}</h2>
					<p className="text-ink-subtle mt-0.5 text-xs">{detail}</p>
				</div>
			</header>
			{children}
		</section>
	);
}

function Choice({
	checked,
	name,
	value,
	onChange,
	label,
	detail,
	aside,
	compact,
	disabled,
}: {
	readonly checked: boolean;
	readonly name: string;
	readonly value: string;
	readonly onChange: () => void;
	readonly label: string;
	readonly detail: string;
	readonly aside?: string;
	readonly compact?: boolean;
	readonly disabled?: boolean;
}) {
	return (
		<label
			className={cn(
				"rounded-control border-line bg-sunken hover:border-accent-line flex cursor-pointer items-center gap-3 border p-3.5 transition-colors",
				checked && "border-accent-line bg-accent-quiet",
				disabled && "cursor-not-allowed opacity-55",
				compact && "min-h-16",
			)}
		>
			<input
				className="sr-only"
				type="radio"
				name={name}
				value={value}
				checked={checked}
				disabled={disabled}
				onChange={onChange}
			/>
			<span
				className={cn(
					"border-line-strong grid size-4 shrink-0 place-items-center rounded-full border",
					checked && "border-accent bg-accent",
				)}
			>
				<span className="bg-accent-ink size-1.5 rounded-full" />
			</span>
			<span className="min-w-0 flex-1">
				<strong className="text-ink block text-sm">{label}</strong>
				<small className="text-ink-subtle mt-0.5 block">{detail}</small>
			</span>
			{aside ? <span className="text-ink font-mono text-xs">{aside}</span> : null}
		</label>
	);
}

function codReason(reason?: string): string {
	if (reason === "listing_disabled") return "The seller has turned off cash on delivery for this item.";
	if (reason === "seller_disabled") return "Cash on delivery is currently unavailable from this seller.";
	if (reason === "seller_ceiling_exceeded" || reason === "buyer_ceiling_exceeded")
		return "This item is above the current cash-on-delivery limit.";
	return "Cash on delivery unlocks after your first successfully delivered prepaid order.";
}

function SummaryLine({ label, value }: { readonly label: string; readonly value: string }) {
	return (
		<div className="text-ink-muted flex justify-between gap-3">
			<span>{label}</span>
			<span>{value}</span>
		</div>
	);
}
