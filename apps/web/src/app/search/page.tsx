import Link from "next/link";
import { MarketplaceShell } from "../_components/marketplace-shell";
import { ProductGrid } from "../_components/product-grid";
import { currentAccount } from "../signup/actions";
import {
	interpretMarketplaceSearch,
	listCities,
	listListingCategories,
	listPublicListings,
} from "@/lib/preloved/client.server";
import { MARKETPLACE_CONDITIONS, conditionLabel, planMarketplaceSearch } from "@/lib/marketplace/planners";
import type { MarketplaceSearchResult } from "@/lib/preloved/types";
import { buttonVariants } from "@/ui/button";
import { cn } from "@/lib/cn";
import { AISearchForm } from "./ai-search-form.client";

interface SearchPageProps {
	readonly searchParams: Promise<Record<string, string | string[] | undefined>>;
}

const AI_STARTERS = [
	{ title: "Shop for an occasion", example: "A medium formal under 20k for a mehndi in Lahore" },
	{ title: "Find something specific", example: "Black embroidered kurta under 8k" },
	{ title: "Roman Urdu mein poochain", example: "Shaadi ka medium jora 20 hazar se kam Lahore mein" },
] as const;

export const metadata = { title: "Search preloved fashion" };

export default async function SearchPage({ searchParams }: SearchPageProps) {
	const rawParams = await searchParams;
	const mode = first(rawParams.mode) === "filters" ? "filters" : "ai";
	const aiQuery = first(rawParams.ai).trim().slice(0, 500);
	const condition = first(rawParams.ai_condition);
	const plan = planMarketplaceSearch(rawParams);

	const [account, categoryResult, cityResult] = await Promise.all([
		currentAccount(),
		listListingCategories(),
		listCities(),
	]);
	const categories = categoryResult.ok ? categoryResult.data : [];
	const cities = cityResult.ok ? cityResult.data : [];

	if (mode === "filters") {
		const listingResult = await listPublicListings(plan.filters);
		return (
			<MarketplaceShell account={account} categories={categories}>
				<FilterSearch
					plan={plan}
					categories={categories}
					cities={cities}
					listings={listingResult.ok ? listingResult.data : []}
					failed={!listingResult.ok}
				/>
			</MarketplaceShell>
		);
	}

	const searchResult = aiQuery
		? await interpretMarketplaceSearch({ query: aiQuery, ...(condition ? { condition } : {}) })
		: null;
	const freshResult = searchResult ? null : await listPublicListings();
	return (
		<MarketplaceShell account={account} categories={categories}>
			<AISearch
				query={aiQuery}
				result={searchResult?.ok ? searchResult.data : null}
				freshListings={freshResult?.ok ? freshResult.data : []}
				failed={searchResult !== null && !searchResult.ok}
			/>
		</MarketplaceShell>
	);
}

function AISearch({
	query,
	result,
	freshListings,
	failed,
}: {
	readonly query: string;
	readonly result: MarketplaceSearchResult | null;
	readonly freshListings: readonly MarketplaceSearchResult["listings"][number][];
	readonly failed: boolean;
}) {
	const listings = result?.listings ?? freshListings;
	return (
		<main className="mx-auto max-w-[1440px] px-4 py-8 sm:px-6 lg:px-8">
			<div className="flex justify-end">
				<SearchModeSwitch mode="ai" />
			</div>
			<section className="mx-auto mt-9 max-w-3xl text-center">
				<div className="bg-accent-quiet text-accent rounded-card border-accent-line mx-auto flex size-12 items-center justify-center border">
					<SparklesIcon />
				</div>
				<h1 className="text-ink mt-5 text-3xl font-semibold tracking-[-0.035em] sm:text-4xl">
					What are you looking for?
				</h1>
				<p className="text-ink-muted mx-auto mt-3 max-w-2xl leading-6 text-balance">
					Describe the piece, occasion, budget, size, colour, city—or even the feeling you want. I’ll turn it
					into a catalogue search you can inspect and change.
				</p>
			</section>
			<AISearchForm initialQuery={query} />
			<div className="text-ink-subtle mx-auto mt-3 flex max-w-4xl flex-col justify-between gap-2 text-xs sm:flex-row">
				<span>✓ You’ll always see what AI understood</span>
				<span>English, Urdu, and Roman Urdu supported</span>
			</div>

			{result ? <AIInterpretationPanel result={result} /> : <AIStarters />}
			{failed ? (
				<div className="bg-critical-quiet text-critical rounded-card border-critical/20 mx-auto mt-6 max-w-4xl border px-5 py-4 text-sm">
					AI search could not complete this request. Your catalogue is still available under Use filters.
				</div>
			) : null}

			{!result ? (
				<div className="text-ink-subtle before:bg-line after:bg-line mx-auto mt-10 flex max-w-4xl items-center gap-3 text-xs before:h-px before:flex-1 after:h-px after:flex-1">
					Or browse fresh listings
				</div>
			) : null}
			<section className="mx-auto mt-8 max-w-6xl">
				<div className="mb-5 flex items-center justify-between gap-3">
					<div>
						<strong className="text-ink">
							{result ? "Best matches for your request" : "Fresh listings"}
						</strong>
						<span className="text-ink-subtle text-xs">
							{" "}
							· {listings.length} {listings.length === 1 ? "item" : "items"}
						</span>
					</div>
					<span className="text-ink-muted text-xs">{result ? "Best match" : "Newest first"}</span>
				</div>
				<ProductGrid listings={listings} />
			</section>
		</main>
	);
}

function AIInterpretationPanel({ result }: { readonly result: MarketplaceSearchResult }) {
	const query = encodeURIComponent(result.interpretation.query);
	return (
		<section className="from-accent-quiet to-surface rounded-card border-accent-line mx-auto mt-7 max-w-4xl overflow-hidden border bg-gradient-to-br">
			<div className="flex items-start gap-3 p-5">
				<div className="bg-positive-quiet text-positive rounded-control flex size-8 shrink-0 items-center justify-center">
					✓
				</div>
				<div className="min-w-0 flex-1">
					<strong className="text-ink">
						I found {result.listings.length} promising {result.listings.length === 1 ? "match" : "matches"}
					</strong>
					<p className="text-ink-muted mt-1 text-sm">{result.interpretation.summary}</p>
				</div>
				<Link
					href={`/search?mode=ai&ai=${query}`}
					className="text-accent hover:text-accent-hover text-xs font-medium"
				>
					Change request
				</Link>
			</div>
			{result.interpretation.understood.length > 0 ? (
				<div className="flex flex-wrap gap-2 px-5 pb-5 sm:pl-16">
					{result.interpretation.understood.map((chip) => (
						<span
							key={chip}
							className="bg-canvas text-ink rounded-pill border-line border px-3 py-1.5 text-xs"
						>
							✓ {chip}
						</span>
					))}
				</div>
			) : null}
			<div className="bg-sunken/70 border-line flex flex-col items-start gap-3 border-t px-5 py-4 sm:flex-row sm:items-center">
				<span className="text-ink-muted text-sm">
					One quick refinement: how flexible are you on condition?
				</span>
				<div className="flex gap-2 sm:ml-auto">
					<Link
						href={`/search?mode=ai&ai=${query}&ai_condition=like_new`}
						className="bg-surface text-ink-muted hover:border-accent-line hover:text-ink rounded-control border-line border px-3 py-2 text-xs"
					>
						Like new only
					</Link>
					<Link
						href={`/search?mode=ai&ai=${query}`}
						className="bg-accent-quiet text-ink rounded-control border-accent-line border px-3 py-2 text-xs"
					>
						Any condition
					</Link>
				</div>
			</div>
			{result.degraded ? (
				<p className="text-caution border-line border-t px-5 py-3 text-xs">
					The model was slow, so a safe local interpretation kept this search moving.
				</p>
			) : null}
		</section>
	);
}

function AIStarters() {
	return (
		<section className="mx-auto mt-8 max-w-4xl">
			<p className="text-ink-subtle text-center text-[0.6875rem] font-semibold tracking-[0.14em] uppercase">
				Or start with an idea
			</p>
			<div className="mt-3 grid gap-3 md:grid-cols-3">
				{AI_STARTERS.map((starter) => (
					<Link
						key={starter.title}
						href={`/search?mode=ai&ai=${encodeURIComponent(starter.example)}`}
						className="bg-surface hover:border-accent-line group rounded-card border-line flex min-h-24 items-start gap-3 border p-4 transition-colors"
					>
						<span className="text-accent mt-0.5">
							<SparklesIcon />
						</span>
						<span>
							<strong className="text-ink block text-sm">{starter.title}</strong>
							<small className="text-ink-subtle mt-1 block leading-5">{starter.example}</small>
						</span>
					</Link>
				))}
			</div>
		</section>
	);
}

function FilterSearch({
	plan,
	categories,
	cities,
	listings,
	failed,
}: {
	readonly plan: ReturnType<typeof planMarketplaceSearch>;
	readonly categories: readonly { id: string; slug: string; name_en: string }[];
	readonly cities: readonly { code: string; name_en: string }[];
	readonly listings: readonly MarketplaceSearchResult["listings"][number][];
	readonly failed: boolean;
}) {
	return (
		<main className="mx-auto max-w-[1440px] px-4 py-10 sm:px-6 lg:px-8">
			<div className="mb-8 flex items-end justify-between gap-5">
				<div>
					<p className="text-accent text-xs font-semibold tracking-[0.16em] uppercase">Buyer catalogue</p>
					<h1 className="text-ink mt-2 text-3xl font-semibold tracking-[-0.03em]">Search every listing</h1>
					<p className="text-ink-muted mt-2">Combine keywords with exact catalogue filters.</p>
				</div>
				<SearchModeSwitch mode="filters" />
			</div>
			<div className="flex flex-col gap-8 lg:flex-row lg:items-start">
				<aside
					className="bg-surface rounded-card border-line w-full shrink-0 border p-5 lg:sticky lg:top-32 lg:w-64"
					aria-label="Catalogue filters"
				>
					<div className="flex items-center justify-between">
						<h2 className="text-ink text-lg font-semibold">Filters</h2>
						<Link href="/search?mode=filters" className="text-ink-subtle hover:text-ink text-xs">
							Clear
						</Link>
					</div>
					<form action="/search" className="mt-5 space-y-5">
						<input type="hidden" name="mode" value="filters" />
						<FilterField label="Search">
							<input
								name="q"
								defaultValue={plan.values.q}
								placeholder="Brand, colour, item…"
								className={fieldClass}
							/>
						</FilterField>
						<FilterField label="Category">
							<select name="category" defaultValue={plan.values.category} className={fieldClass}>
								<option value="">All categories</option>
								{categories.map((category) => (
									<option key={category.id} value={category.slug}>
										{category.name_en}
									</option>
								))}
							</select>
						</FilterField>
						<FilterField label="Condition">
							<select name="condition" defaultValue={plan.values.condition} className={fieldClass}>
								<option value="">Any condition</option>
								{MARKETPLACE_CONDITIONS.map((item) => (
									<option key={item} value={item}>
										{conditionLabel(item)}
									</option>
								))}
							</select>
						</FilterField>
						<FilterField label="City">
							<select name="city" defaultValue={plan.values.city} className={fieldClass}>
								<option value="">Anywhere in Pakistan</option>
								{cities.map((city) => (
									<option key={city.code} value={city.code}>
										{city.name_en}
									</option>
								))}
							</select>
						</FilterField>
						<div className="grid grid-cols-2 gap-3">
							<FilterField label="Min price">
								<input
									name="min_price"
									inputMode="numeric"
									defaultValue={plan.values.minPrice}
									placeholder="0"
									className={fieldClass}
								/>
							</FilterField>
							<FilterField label="Max price">
								<input
									name="max_price"
									inputMode="numeric"
									defaultValue={plan.values.maxPrice}
									placeholder="Any"
									className={fieldClass}
								/>
							</FilterField>
						</div>
						<button className={buttonVariants({ block: true })}>Apply filters</button>
					</form>
				</aside>
				<section className="min-w-0 flex-1">
					<div className="mb-7 flex items-end justify-between gap-4">
						<h2 className="text-ink text-xl font-semibold">
							{plan.values.q ? `Results for “${plan.values.q}”` : "All listings"}
						</h2>
						{!failed ? (
							<p className="text-ink-subtle text-xs">
								{listings.length} {listings.length === 1 ? "item" : "items"}
							</p>
						) : null}
					</div>
					{failed ? (
						<div className="bg-critical-quiet text-critical rounded-card border-critical/20 border px-5 py-10 text-center">
							We could not load the catalogue. Please try again.
						</div>
					) : (
						<ProductGrid listings={listings} />
					)}
				</section>
			</div>
		</main>
	);
}

function SearchModeSwitch({ mode }: { readonly mode: "ai" | "filters" }) {
	return (
		<div
			className="bg-surface rounded-control border-line inline-flex border p-1"
			role="tablist"
			aria-label="Search mode"
		>
			<Link
				href="/search"
				role="tab"
				aria-selected={mode === "ai"}
				className={cn(
					"rounded-control px-3 py-2 text-xs font-medium",
					mode === "ai" ? "bg-accent-quiet text-accent" : "text-ink-muted hover:text-ink",
				)}
			>
				✦ Ask AI
			</Link>
			<Link
				href="/search?mode=filters"
				role="tab"
				aria-selected={mode === "filters"}
				className={cn(
					"rounded-control px-3 py-2 text-xs font-medium",
					mode === "filters" ? "bg-raised text-ink" : "text-ink-muted hover:text-ink",
				)}
			>
				☷ Use filters
			</Link>
		</div>
	);
}

const fieldClass =
	"bg-canvas text-ink placeholder:text-ink-subtle focus:border-accent h-10 w-full rounded-control border border-line px-3 text-sm outline-none";
function FilterField({ label, children }: { readonly label: string; readonly children: React.ReactNode }) {
	return (
		<label className="block">
			<span className="text-ink-muted mb-2 block text-xs font-medium">{label}</span>
			{children}
		</label>
	);
}
function SparklesIcon() {
	return (
		<svg viewBox="0 0 24 24" className="size-5" fill="none" aria-hidden="true">
			<path
				d="M12 2c.6 5.4 3.4 8.2 8 9-4.6.8-7.4 3.6-8 9-.6-5.4-3.4-8.2-8-9 4.6-.8 7.4-3.6 8-9Z"
				stroke="currentColor"
				strokeWidth="1.5"
			/>
			<path d="M19 3v4M21 5h-4" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" />
		</svg>
	);
}
function first(value: string | string[] | undefined): string {
	return Array.isArray(value) ? (value[0] ?? "") : (value ?? "");
}
