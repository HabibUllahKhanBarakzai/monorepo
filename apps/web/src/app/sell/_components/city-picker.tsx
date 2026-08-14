"use client";

import { useMemo, useState } from "react";
import { cn } from "@/lib/cn";
import type { City } from "@/lib/preloved/types";
import { coverageCopy } from "@/lib/signup/registry";
import { Field, inputClassName } from "@/ui/field";

/**
 * Pick the city you ship from.
 *
 * A filter over a list rather than a `<select>`: twenty-two options is past the
 * point where a native picker on Android is pleasant, and the coverage line has
 * to be visible next to each city — it is the expectation-setting that lets
 * signup stay national instead of restricted to the two launch cities.
 *
 * The value rides in a hidden input so the form posts a city code, not a label.
 */
export function CityPicker({
	cities,
	problem,
	defaultValue,
}: {
	readonly cities: readonly City[];
	readonly problem?: string;
	readonly defaultValue?: string;
}) {
	const [selected, setSelected] = useState(defaultValue ?? "");
	const [query, setQuery] = useState("");

	const matches = useMemo(() => {
		const needle = query.trim().toLowerCase();
		if (needle === "") return cities;
		// Urdu names are searchable too: a seller typing لاہور should find Lahore.
		return cities.filter(
			(city) => city.name_en.toLowerCase().includes(needle) || city.name_ur.includes(needle),
		);
	}, [cities, query]);

	const chosen = cities.find((city) => city.code === selected);

	return (
		<div className="space-y-3">
			<input type="hidden" name="city" value={selected} />

			<Field
				id="city-search"
				label="City"
				problem={problem}
				hint={chosen ? undefined : "Start typing to narrow the list."}
				aside={
					chosen ? (
						<span className="text-ink-subtle text-[0.75rem]">
							{coverageCopy(chosen.courier_coverage).label}
						</span>
					) : null
				}
			>
				<input
					id="city-search"
					type="search"
					value={query}
					onChange={(event) => setQuery(event.target.value)}
					placeholder="Lahore, Karachi, Quetta…"
					autoComplete="address-level2"
					aria-invalid={problem ? true : undefined}
					className={cn(inputClassName, "h-11", problem ? "border-critical" : "border-line")}
				/>
			</Field>

			{/* Named distinctly from the search field above it. Both answering to
			    "City" makes the group and the input indistinguishable to a screen
			    reader working through the form by label. */}
			<div
				role="radiogroup"
				aria-label="Choose your city"
				className="rounded-card border-line bg-sunken max-h-64 overflow-y-auto border p-1"
			>
				{matches.length === 0 ? (
					<p className="text-ink-subtle px-3 py-6 text-center">
						No match. We ship nationally — try the nearest large city.
					</p>
				) : (
					matches.map((city) => {
						const coverage = coverageCopy(city.courier_coverage);
						const isSelected = city.code === selected;

						return (
							<label
								key={city.code}
								className={cn(
									"rounded-control flex cursor-pointer items-center justify-between gap-3 px-3 py-2.5",
									"transition-colors duration-[var(--tempo-instant)]",
									"hover:bg-raised",
									"has-[:focus-visible]:ring-ring has-[:focus-visible]:ring-2",
									isSelected && "bg-accent-quiet",
								)}
							>
								<input
									type="radio"
									name="city-choice"
									value={city.code}
									checked={isSelected}
									onChange={() => setSelected(city.code)}
									className="sr-only"
								/>
								<span className="flex min-w-0 items-baseline gap-2">
									<span className={cn("truncate", isSelected ? "text-ink font-medium" : "text-ink-muted")}>
										{city.name_en}
									</span>
									<span lang="ur" className="text-ink-subtle truncate text-[0.8125rem]">
										{city.name_ur}
									</span>
								</span>
								<span
									className={cn(
										"shrink-0 text-[0.75rem]",
										coverage.tone === "positive"
											? "text-positive"
											: coverage.tone === "caution"
												? "text-caution"
												: "text-ink-subtle",
									)}
								>
									{coverage.label}
								</span>
							</label>
						);
					})
				)}
			</div>
		</div>
	);
}
