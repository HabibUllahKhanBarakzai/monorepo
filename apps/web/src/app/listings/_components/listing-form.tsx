"use client";

import Image from "next/image";
import { useActionState, useMemo, useRef, useState } from "react";
import type { City, Listing, ListingCategory, MediaAsset } from "@/lib/preloved/types";
import { CONDITIONS } from "@/lib/listing/registry";
import type { ListingVariantSnapshot } from "@/lib/listing/action-state";
import { IDLE_LISTING_ACTION_STATE } from "@/lib/listing/action-state";
import { problemFor } from "@/lib/signup/action-state";
import { Callout } from "@/ui/callout";
import { Field, inputClassName, TextInput } from "@/ui/field";
import { SubmitButton } from "@/ui/submit-button";
import { saveListing } from "../actions";

interface Photo {
	readonly id: string;
	readonly url: string;
}

interface VariantRow extends ListingVariantSnapshot {
	readonly key: string;
}

export function ListingForm({
	categories,
	cities,
	listing,
}: {
	readonly categories: readonly ListingCategory[];
	readonly cities: readonly City[];
	readonly listing?: Listing;
}) {
	const [state, submit] = useActionState(saveListing, IDLE_LISTING_ACTION_STATE);
	const [categoryId, setCategoryId] = useState(
		state.values?.categoryId ?? listing?.category_id ?? categories[0]?.id ?? "",
	);
	const [inventoryMode, setInventoryMode] = useState(
		state.values?.inventoryMode ?? listing?.inventory_mode ?? "one_of_one",
	);
	const [kind, setKind] = useState(state.values?.kind ?? listing?.kind ?? "single");
	const [hasVariants, setHasVariants] = useState(
		state.values?.hasVariants ?? (listing?.variants.length ?? 0) > 1,
	);
	const nextVariantKey = useRef(100);
	const [variants, setVariants] = useState<readonly VariantRow[]>(() =>
		initialVariants(state.values?.variants, listing),
	);
	const [photos, setPhotos] = useState<readonly Photo[]>(
		state.values?.photos ?? listing?.media.map((item) => ({ id: item.id, url: item.url })) ?? [],
	);
	const [uploading, setUploading] = useState(0);
	const [uploadError, setUploadError] = useState<string>();
	const category = useMemo(() => categories.find((item) => item.id === categoryId), [categories, categoryId]);
	const initialAttributes =
		state.values?.attributes ?? (listing?.attributes as Record<string, unknown> | undefined);
	const variantFields = category?.fields.filter((field) => field.scope === "variant") ?? [];
	const visibleFields = category?.fields.filter((field) => !hasVariants || field.scope === "product") ?? [];

	async function addPhotos(files: FileList | null) {
		if (!files) return;
		const selected = Array.from(files).slice(0, 8 - photos.length);
		if (selected.length === 0) return;
		setUploadError(undefined);
		setUploading(selected.length);
		for (const original of selected) {
			try {
				const file = await compressImage(original);
				const body = new FormData();
				body.set("file", file);
				const response = await fetch("/api/listing-media", { method: "POST", body });
				const payload = (await response.json()) as MediaAsset | { message?: string };
				if (!response.ok || !("id" in payload)) {
					throw new Error("message" in payload ? payload.message : "Upload failed");
				}
				setPhotos((current) => [...current, { id: payload.id, url: payload.url }]);
			} catch (error) {
				setUploadError(error instanceof Error ? error.message : "That photo could not be uploaded.");
			} finally {
				setUploading((count) => count - 1);
			}
		}
	}

	function movePhoto(index: number, direction: -1 | 1) {
		setPhotos((current) => {
			const target = index + direction;
			if (target < 0 || target >= current.length) return current;
			const reordered = [...current];
			[reordered[index], reordered[target]] = [reordered[target]!, reordered[index]!];
			return reordered;
		});
	}

	function toggleVariants(enabled: boolean) {
		setHasVariants(enabled);
		if (!enabled) return;
		setVariants((current) => {
			const rows = [...current];
			while (rows.length < 2) {
				rows.push(blankVariant(`new-${nextVariantKey.current++}`));
			}
			return rows;
		});
	}

	return (
		<form key={state.attempt} action={submit} className="space-y-10" noValidate>
			{listing ? <input type="hidden" name="listing_id" value={listing.id} /> : null}
			{listing ? <input type="hidden" name="expected_version" value={listing.version} /> : null}
			<input type="hidden" name="kind" value={kind} />
			<input type="hidden" name="has_variants" value={String(hasVariants)} />
			<input type="hidden" name="variant_count" value={hasVariants ? variants.length : 0} />
			{photos.map((photo) => (
				<span key={photo.id}>
					<input type="hidden" name="media_id" value={photo.id} />
					<input type="hidden" name="media_url" value={photo.url} />
				</span>
			))}

			<FormSection title="Describe the item" blurb="Start with the details a buyer needs to recognise it.">
				<div className="grid gap-4 sm:grid-cols-2">
					<Field id="category_id" label="Category" problem={problemFor(state, "category_id")}>
						<select
							id="category_id"
							name="category_id"
							value={categoryId}
							onChange={(event) => setCategoryId(event.target.value)}
							className={`${inputClassName} h-11`}
						>
							{categories.map((item) => (
								<option key={item.id} value={item.id}>
									{item.name_en}
								</option>
							))}
						</select>
					</Field>
					<Field id="condition" label="Condition" problem={problemFor(state, "condition")}>
						<select
							id="condition"
							name="condition"
							defaultValue={state.values?.condition ?? listing?.condition ?? "good"}
							className={`${inputClassName} h-11`}
						>
							{CONDITIONS.map((item) => (
								<option key={item.value} value={item.value}>
									{item.label}
								</option>
							))}
						</select>
					</Field>
				</div>
				<Field id="title" label="Title" problem={problemFor(state, "title")}>
					<TextInput
						id="title"
						name="title"
						defaultValue={state.values?.title ?? listing?.title}
						maxLength={120}
						placeholder="e.g. Maria B embroidered lawn suit"
					/>
				</Field>
				<Field id="description" label="Description" problem={problemFor(state, "description")}>
					<textarea
						id="description"
						name="description"
						defaultValue={state.values?.description ?? listing?.description}
						rows={4}
						maxLength={3000}
						placeholder="What is included, how it fits, and anything else worth knowing."
						className={`${inputClassName} py-3`}
					/>
				</Field>
				{visibleFields.length ? (
					<GroupedAttributeFields
						fields={visibleFields}
						namePrefix="attribute."
						problemPrefix="attributes."
						values={initialAttributes}
						state={state}
						moreLabel="More item details"
					/>
				) : null}
			</FormSection>

			<FormSection
				title="Set the price"
				blurb="One item stays simple. Add options only when buyers choose between versions."
			>
				{variantFields.length ? (
					<label className="border-line bg-sunken rounded-control flex cursor-pointer items-start gap-3 border p-4">
						<input
							type="checkbox"
							checked={hasVariants}
							onChange={(event) => toggleVariants(event.target.checked)}
							className="accent-accent mt-1 size-4"
						/>
						<span>
							<span className="text-ink block font-medium">This item has options</span>
							<span className="text-ink-subtle mt-0.5 block text-[0.8125rem]">
								Use this for sizes, colours, or other versions with separate stock.
							</span>
						</span>
					</label>
				) : null}

				{hasVariants ? (
					<div className="space-y-3">
						{variants.map((variant, index) => (
							<VariantEditor
								key={variant.key}
								index={index}
								variant={{ ...variant, ...state.values?.variants[index] }}
								fields={variantFields}
								state={state}
								canRemove={variants.length > 2}
								onRemove={() => setVariants((rows) => rows.filter((row) => row.key !== variant.key))}
							/>
						))}
						<button
							type="button"
							onClick={() =>
								setVariants((rows) => [...rows, blankVariant(`new-${nextVariantKey.current++}`)])
							}
							className="border-line text-ink hover:bg-sunken rounded-control w-full border border-dashed px-4 py-3 text-sm font-medium transition-colors"
						>
							+ Add another option
						</button>
					</div>
				) : (
					<SimplePriceAndStock
						state={state}
						listing={listing}
						inventoryMode={inventoryMode}
						onInventoryModeChange={setInventoryMode}
					/>
				)}
			</FormSection>

			<FormSection
				title="Photos and delivery"
				blurb="Add clear photos now; you can still save an incomplete draft."
			>
				<div className="grid grid-cols-3 gap-2 sm:grid-cols-4">
					{photos.map((photo, index) => (
						<div
							key={photo.id}
							className="bg-sunken border-line rounded-control relative aspect-[4/5] overflow-hidden border"
						>
							<Image
								src={photo.url}
								alt={index === 0 ? "Listing cover" : `Listing photo ${index + 1}`}
								fill
								sizes="(max-width: 640px) 30vw, 150px"
								unoptimized
								className="object-cover"
							/>
							{index === 0 ? (
								<span className="bg-sunken/90 text-ink rounded-pill absolute top-2 left-2 px-2 py-0.5 text-[0.6875rem]">
									Cover
								</span>
							) : null}
							<button
								type="button"
								aria-label={`Remove photo ${index + 1}`}
								onClick={() => setPhotos((items) => items.filter((item) => item.id !== photo.id))}
								className="bg-sunken/90 text-ink rounded-pill absolute top-2 right-2 flex size-7 items-center justify-center"
							>
								×
							</button>
							<div className="absolute right-2 bottom-2 flex gap-1">
								{([-1, 1] as const).map((direction) => (
									<button
										key={direction}
										type="button"
										aria-label={`Move photo ${index + 1} ${direction === -1 ? "earlier" : "later"}`}
										disabled={direction === -1 ? index === 0 : index === photos.length - 1}
										onClick={() => movePhoto(index, direction)}
										className="bg-sunken/90 text-ink rounded-control flex size-7 items-center justify-center disabled:opacity-30"
									>
										{direction === -1 ? "←" : "→"}
									</button>
								))}
							</div>
						</div>
					))}
					{photos.length < 8 ? (
						<label className="border-line hover:border-accent hover:bg-accent-quiet text-ink-muted rounded-control flex aspect-[4/5] cursor-pointer flex-col items-center justify-center border border-dashed text-center transition-colors">
							<span className="text-2xl font-light">+</span>
							<span className="mt-1 text-[0.75rem]">
								{uploading ? `Uploading ${uploading}` : "Add photos"}
							</span>
							<input
								className="sr-only"
								type="file"
								accept="image/jpeg,image/png,image/webp"
								multiple
								disabled={uploading > 0}
								onChange={(event) => void addPhotos(event.target.files)}
							/>
						</label>
					) : null}
				</div>
				{uploadError ? <Callout tone="critical">{uploadError}</Callout> : null}
				{problemFor(state, "media_ids") ? (
					<p className="text-critical text-[0.8125rem]">{problemFor(state, "media_ids")}</p>
				) : null}
				<div className="grid gap-4 sm:grid-cols-2">
					<Field id="city" label="Ships from" problem={problemFor(state, "city")}>
						<select
							id="city"
							name="city"
							defaultValue={state.values?.city ?? listing?.city ?? cities[0]?.code}
							className={`${inputClassName} h-11`}
						>
							{cities.map((city) => (
								<option key={city.code} value={city.code}>
									{city.name_en}
								</option>
							))}
						</select>
					</Field>
				</div>
				<details
					className="border-line rounded-control border px-4 py-3"
					open={problemFor(state, "flaws") ? true : undefined}
				>
					<summary className="text-ink cursor-pointer text-sm font-medium">More details</summary>
					<div className="mt-4 space-y-4">
						<label className="text-ink flex items-center gap-3 text-sm">
							<input
								type="checkbox"
								checked={kind === "bundle"}
								onChange={(event) => setKind(event.target.checked ? "bundle" : "single")}
								className="accent-accent size-4"
							/>
							Several different pieces are sold together as a bundle
						</label>
						<Field id="flaws" label="Flaws or condition notes" problem={problemFor(state, "flaws")}>
							<textarea
								id="flaws"
								name="flaws"
								defaultValue={state.values?.flaws ?? listing?.flaws}
								rows={3}
								maxLength={1000}
								placeholder="Leave blank if there is nothing to disclose."
								className={`${inputClassName} py-3`}
							/>
						</Field>
					</div>
				</details>
			</FormSection>

			{state.message ? <Callout tone="critical">{state.message}</Callout> : null}
			<div className="border-line bg-canvas/90 sticky bottom-0 -mx-5 flex items-center justify-between gap-4 border-t px-5 py-4 backdrop-blur sm:-mx-8 sm:px-8">
				<p className="text-ink-subtle hidden text-[0.8125rem] sm:block">
					Save now; submit for review when it is ready.
				</p>
				<SubmitButton size="lg" pendingLabel="Saving listing" disabled={uploading > 0}>
					{listing ? "Save changes" : "Save draft"}
				</SubmitButton>
			</div>
		</form>
	);
}

function SimplePriceAndStock({
	state,
	listing,
	inventoryMode,
	onInventoryModeChange,
}: {
	readonly state: typeof IDLE_LISTING_ACTION_STATE;
	readonly listing?: Listing;
	readonly inventoryMode: string;
	readonly onInventoryModeChange: (mode: string) => void;
}) {
	return (
		<div className="space-y-4">
			<input type="hidden" name="inventory_mode" value={inventoryMode} />
			<div className="grid gap-4 sm:grid-cols-2">
				<Field id="price_rupees" label="Price (PKR)" problem={problemFor(state, "price_paisa")}>
					<TextInput
						id="price_rupees"
						name="price_rupees"
						type="number"
						min="100"
						step="1"
						defaultValue={state.values?.priceRupees ?? (listing ? listing.price_paisa / 100 : undefined)}
					/>
				</Field>
				{inventoryMode === "tracked" ? (
					<Field id="quantity" label="Units available" problem={problemFor(state, "quantity")}>
						<TextInput
							id="quantity"
							name="quantity"
							type="number"
							min="2"
							max="10000"
							defaultValue={state.values?.quantity ?? listing?.quantity_total ?? 2}
						/>
					</Field>
				) : (
					<input type="hidden" name="quantity" value="1" />
				)}
			</div>
			<label className="text-ink flex items-center gap-3 text-sm">
				<input
					type="checkbox"
					checked={inventoryMode === "tracked"}
					onChange={(event) => onInventoryModeChange(event.target.checked ? "tracked" : "one_of_one")}
					className="accent-accent size-4"
				/>
				I have multiple identical units
			</label>
		</div>
	);
}

function VariantEditor({
	index,
	variant,
	fields,
	state,
	canRemove,
	onRemove,
}: {
	readonly index: number;
	readonly variant: VariantRow;
	readonly fields: ListingCategory["fields"];
	readonly state: typeof IDLE_LISTING_ACTION_STATE;
	readonly canRemove: boolean;
	readonly onRemove: () => void;
}) {
	return (
		<fieldset className="border-line rounded-control border p-4">
			<legend className="sr-only">Option {index + 1}</legend>
			<input type="hidden" name={`variant.${index}.id`} value={variant.id} />
			<div className="mb-4 flex items-center justify-between gap-3">
				<p className="text-ink text-sm font-semibold">Option {index + 1}</p>
				{canRemove ? (
					<button type="button" onClick={onRemove} className="text-critical text-xs font-medium">
						Remove
					</button>
				) : null}
			</div>
			<div className="space-y-4">
				<GroupedAttributeFields
					fields={fields}
					namePrefix={`variant.${index}.attribute.`}
					problemPrefix={`variants.${index}.attributes.`}
					values={variant.attributes}
					state={state}
					moreLabel="More option details"
				/>
				<div className="grid gap-4 sm:grid-cols-2">
					<Field
						id={`variant.${index}.price_rupees`}
						label="Price (PKR)"
						problem={problemFor(state, `variants.${index}.price_paisa`)}
					>
						<TextInput
							id={`variant.${index}.price_rupees`}
							name={`variant.${index}.price_rupees`}
							type="number"
							min="100"
							step="1"
							defaultValue={variant.priceRupees}
						/>
					</Field>
					<Field
						id={`variant.${index}.quantity`}
						label="Units available"
						problem={problemFor(state, `variants.${index}.quantity`)}
					>
						<TextInput
							id={`variant.${index}.quantity`}
							name={`variant.${index}.quantity`}
							type="number"
							min="1"
							max="10000"
							defaultValue={variant.quantity}
						/>
					</Field>
				</div>
			</div>
		</fieldset>
	);
}

function AttributeFields({
	fields,
	namePrefix,
	problemPrefix,
	values,
	state,
}: {
	readonly fields: ListingCategory["fields"];
	readonly namePrefix: string;
	readonly problemPrefix: string;
	readonly values?: Readonly<Record<string, unknown>>;
	readonly state: typeof IDLE_LISTING_ACTION_STATE;
}) {
	return fields.map((field) => (
		<Field
			key={field.key}
			id={`${namePrefix}${field.key}`}
			label={`${field.label_en}${field.required ? " *" : ""}`}
			problem={problemFor(state, `${problemPrefix}${field.key}`)}
		>
			<TextInput
				id={`${namePrefix}${field.key}`}
				name={`${namePrefix}${field.key}`}
				type={field.value_kind === "integer" || field.value_kind === "decimal" ? "number" : "text"}
				step={field.value_kind === "decimal" ? "0.1" : undefined}
				defaultValue={String(values?.[field.key] ?? "")}
			/>
		</Field>
	));
}

function GroupedAttributeFields({
	fields,
	namePrefix,
	problemPrefix,
	values,
	state,
	moreLabel,
}: {
	readonly fields: ListingCategory["fields"];
	readonly namePrefix: string;
	readonly problemPrefix: string;
	readonly values?: Readonly<Record<string, unknown>>;
	readonly state: typeof IDLE_LISTING_ACTION_STATE;
	readonly moreLabel: string;
}) {
	const required = fields.filter((field) => field.required);
	const optional = fields.filter((field) => !field.required);
	return (
		<div className="space-y-4">
			{required.length ? (
				<div className="grid gap-4 sm:grid-cols-2">
					<AttributeFields
						fields={required}
						namePrefix={namePrefix}
						problemPrefix={problemPrefix}
						values={values}
						state={state}
					/>
				</div>
			) : null}
			{optional.length ? (
				<details
					className="border-line rounded-control border px-4 py-3"
					open={
						optional.some((field) => problemFor(state, `${problemPrefix}${field.key}`)) ? true : undefined
					}
				>
					<summary className="text-ink cursor-pointer text-sm font-medium">{moreLabel}</summary>
					<div className="mt-4 grid gap-4 sm:grid-cols-2">
						<AttributeFields
							fields={optional}
							namePrefix={namePrefix}
							problemPrefix={problemPrefix}
							values={values}
							state={state}
						/>
					</div>
				</details>
			) : null}
		</div>
	);
}

function FormSection({
	title,
	blurb,
	children,
}: {
	readonly title: string;
	readonly blurb: string;
	readonly children: React.ReactNode;
}) {
	return (
		<section className="border-line border-b pb-10 last:border-b-0">
			<div className="mb-5">
				<h2 className="text-ink text-lg font-semibold tracking-[-0.015em]">{title}</h2>
				<p className="text-ink-subtle mt-1 text-sm">{blurb}</p>
			</div>
			<div className="space-y-4">{children}</div>
		</section>
	);
}

function initialVariants(
	snapshot: readonly ListingVariantSnapshot[] | undefined,
	listing: Listing | undefined,
): readonly VariantRow[] {
	if (snapshot) {
		return snapshot.map((variant, index) => ({ ...variant, key: variant.id || `snapshot-${index}` }));
	}
	return (
		listing?.variants.map((variant, index) => ({
			key: variant.id || `listing-${index}`,
			id: variant.id ?? "",
			priceRupees: String(variant.price_paisa / 100),
			quantity: String(variant.quantity),
			attributes: Object.fromEntries(
				Object.entries(variant.attributes).map(([key, value]) => [key, String(value ?? "")]),
			),
		})) ?? []
	);
}

function blankVariant(key: string): VariantRow {
	return { key, id: "", priceRupees: "", quantity: "1", attributes: {} };
}

async function compressImage(file: File): Promise<File> {
	if (file.size > 12 * 1024 * 1024) throw new Error("Choose an image smaller than 12 MB.");
	const bitmap = await createImageBitmap(file);
	const scale = Math.min(1, 1600 / Math.max(bitmap.width, bitmap.height));
	const canvas = document.createElement("canvas");
	canvas.width = Math.round(bitmap.width * scale);
	canvas.height = Math.round(bitmap.height * scale);
	const context = canvas.getContext("2d");
	if (!context) throw new Error("This browser could not prepare the image.");
	context.drawImage(bitmap, 0, 0, canvas.width, canvas.height);
	bitmap.close();
	const blob = await new Promise<Blob | null>((resolve) => canvas.toBlob(resolve, "image/jpeg", 0.84));
	if (!blob) throw new Error("This browser could not prepare the image.");
	return new File([blob], `${file.name.replace(/\.[^.]+$/, "")}.jpg`, { type: "image/jpeg" });
}
