import { cn } from "@/lib/cn";
import type { SellerTerm } from "@/lib/signup/registry";

/**
 * One of the three seller acceptances.
 *
 * A checkbox, not a switch: a switch implies a preference that can be toggled
 * back, and these are commitments. The consequence line is always visible rather
 * than behind a disclosure — the whole reason these are three controls instead
 * of one is so the seller reads what each of them costs.
 */
export function TermToggle({
	term,
	defaultChecked,
	problem,
}: {
	readonly term: SellerTerm;
	readonly defaultChecked?: boolean;
	readonly problem?: string;
}) {
	const inputId = `term-${term.id}`;

	return (
		<label
			htmlFor={inputId}
			className={cn(
				"group rounded-card bg-surface flex cursor-pointer gap-3 border p-4",
				"transition-[border-color,background-color] duration-[var(--tempo-quick)] ease-[var(--ease-out)]",
				"hover:bg-raised",
				"has-[:checked]:border-accent-line has-[:checked]:bg-accent-quiet",
				"has-[:focus-visible]:ring-ring has-[:focus-visible]:ring-offset-canvas has-[:focus-visible]:ring-2 has-[:focus-visible]:ring-offset-2",
				problem ? "border-critical" : "border-line",
			)}
		>
			<input
				id={inputId}
				name={term.id}
				type="checkbox"
				defaultChecked={defaultChecked}
				aria-describedby={`${inputId}-consequence`}
				aria-invalid={problem ? true : undefined}
				className="peer sr-only"
			/>

			<span
				aria-hidden="true"
				className={cn(
					"border-line-strong bg-sunken mt-0.5 grid size-[1.125rem] shrink-0 place-items-center rounded-[0.3rem] border",
					"transition-colors duration-[var(--tempo-instant)]",
					"peer-checked:border-accent peer-checked:bg-accent",
				)}
			>
				<svg
					viewBox="0 0 12 12"
					fill="none"
					className="text-accent-ink size-3 opacity-0 transition-opacity duration-[var(--tempo-instant)] group-has-[:checked]:opacity-100"
				>
					<path
						d="M2.5 6.2 4.8 8.5 9.5 3.8"
						stroke="currentColor"
						strokeWidth="1.8"
						strokeLinecap="round"
						strokeLinejoin="round"
					/>
				</svg>
			</span>

			<span className="min-w-0 flex-1 space-y-1">
				<span className="text-ink block font-medium">{term.title}</span>
				<span className="text-ink-muted block">{term.summary}</span>
				<span id={`${inputId}-consequence`} className="text-ink-subtle block text-[0.8125rem]">
					{term.consequence}
				</span>
				{problem ? (
					<span role="alert" className="text-critical block text-[0.8125rem] font-medium">
						{problem}
					</span>
				) : null}
			</span>
		</label>
	);
}
