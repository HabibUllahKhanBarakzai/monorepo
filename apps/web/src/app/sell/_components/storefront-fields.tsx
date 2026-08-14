"use client";

import { useEffect, useState, useTransition } from "react";
import { cn } from "@/lib/cn";
import type { Availability } from "@/lib/preloved/types";
import { deriveStorefrontSlug, storefrontUrl } from "@/lib/signup/planners";
import { Field, TextInput, inputClassName } from "@/ui/field";
import { Spinner } from "@/ui/spinner";
import { lookUpStorefrontSlug } from "../actions";

const DEBOUNCE_MS = 350;
const BIO_LIMIT = 280;

/**
 * Storefront name, address and bio.
 *
 * The address is derived from the name as it is typed, and stops being derived
 * the moment the seller edits it — otherwise correcting the address and then
 * fixing a typo in the name silently throws the correction away.
 *
 * The slug is an SEO surface and is effectively permanent once traffic exists,
 * so the live URL preview sits directly under the field. Nobody reads a warning
 * that says "you cannot change this later"; they do read their own URL.
 */
export function StorefrontFields({
	nameProblem,
	slugProblem,
	bioProblem,
}: {
	readonly nameProblem?: string;
	readonly slugProblem?: string;
	readonly bioProblem?: string;
}) {
	const [name, setName] = useState("");
	const [slug, setSlug] = useState("");
	const [slugEdited, setSlugEdited] = useState(false);
	const [bio, setBio] = useState("");

	const effectiveSlug = slugEdited ? slug : deriveStorefrontSlug(name);
	const availability = useSlugAvailability(effectiveSlug);

	return (
		<div className="space-y-5">
			<Field id="storefront_name" label="Boutique name" problem={nameProblem}>
				<TextInput
					id="storefront_name"
					name="storefront_name"
					value={name}
					onChange={(event) => setName(event.target.value)}
					invalid={Boolean(nameProblem)}
					autoFocus
					maxLength={60}
					placeholder="Zohra Couture"
					autoComplete="organization"
				/>
			</Field>

			<Field
				id="storefront_slug"
				label="Storefront address"
				problem={slugProblem ?? availability.problem}
				hint={<span className="text-ink-muted font-mono">{storefrontUrl(effectiveSlug)}</span>}
				aside={<SlugBadge availability={availability} />}
			>
				<TextInput
					id="storefront_slug"
					name="storefront_slug"
					value={effectiveSlug}
					onChange={(event) => {
						setSlugEdited(true);
						setSlug(deriveStorefrontSlug(event.target.value));
					}}
					invalid={Boolean(slugProblem ?? availability.problem)}
					maxLength={40}
					autoCapitalize="none"
					autoCorrect="off"
					spellCheck={false}
					autoComplete="off"
					placeholder="zohra-couture"
					className="font-mono"
				/>
			</Field>

			<Field
				id="storefront_bio"
				label="Short bio"
				hint="Optional. What you stock, and how quickly you post."
				problem={bioProblem}
				aside={
					<span
						className={cn(
							"text-[0.75rem] tabular-nums",
							bio.length > BIO_LIMIT ? "text-critical" : "text-ink-subtle",
						)}
					>
						{bio.length}/{BIO_LIMIT}
					</span>
				}
			>
				<textarea
					id="storefront_bio"
					name="storefront_bio"
					value={bio}
					onChange={(event) => setBio(event.target.value)}
					rows={3}
					// No maxLength: truncating mid-word as someone types is worse than
					// a counter that turns red and a server that says why.
					aria-invalid={bio.length > BIO_LIMIT || Boolean(bioProblem) || undefined}
					placeholder="Bridal and formal eastern wear, mostly unworn. Posted within 24 hours."
					className={cn(
						inputClassName,
						"resize-y py-2.5",
						bio.length > BIO_LIMIT || bioProblem ? "border-critical" : "border-line",
					)}
				/>
			</Field>
		</div>
	);
}

function SlugBadge({ availability }: { readonly availability: SlugState }) {
	if (availability.status === "checking") {
		return (
			<span className="text-ink-subtle inline-flex items-center gap-1.5 text-[0.75rem]">
				<Spinner label="Checking the address" />
				Checking
			</span>
		);
	}
	if (availability.status === "free") {
		return (
			<span aria-live="polite" className="text-positive text-[0.75rem] font-medium">
				Available
			</span>
		);
	}
	return null;
}

interface SlugState {
	readonly status: "idle" | "checking" | "free" | "unavailable";
	readonly problem?: string;
}

function useSlugAvailability(slug: string): SlugState {
	const [result, setResult] = useState<Availability | null>(null);
	const [isChecking, startChecking] = useTransition();

	useEffect(() => {
		// As in the handle field: the staleness guard below covers a shrinking
		// value, so there is nothing to reset here.
		if (slug.length < 3) return;

		const timer = setTimeout(() => {
			startChecking(async () => {
				setResult(await lookUpStorefrontSlug(slug));
			});
		}, DEBOUNCE_MS);

		return () => clearTimeout(timer);
	}, [slug]);

	if (slug.length < 3) return { status: "idle" };
	// A stale answer belongs to an earlier keystroke; showing it would flash
	// "taken" against an address the seller has already changed.
	if (isChecking || result === null || result.value !== slug) return { status: "checking" };
	if (result.available) return { status: "free" };

	return {
		status: "unavailable",
		problem: result.reason === "taken" ? "That address is taken." : "That address cannot be used.",
	};
}
