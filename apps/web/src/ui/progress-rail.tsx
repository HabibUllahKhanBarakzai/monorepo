import { cn } from "@/lib/cn";

export interface RailStep {
	readonly key: string;
	readonly label: string;
}

/**
 * Where you are in a short flow.
 *
 * A rail rather than a numbered wizard: three steps do not need chrome, but they
 * do need an answer to "how much more of this is there", which is the question
 * that decides whether someone starts at all.
 *
 * Rendered as an ordered list so it is a list to a screen reader too, with the
 * current step marked by `aria-current` rather than by colour alone.
 */
export function ProgressRail({
	steps,
	currentKey,
	className,
}: {
	readonly steps: readonly RailStep[];
	readonly currentKey: string;
	readonly className?: string;
}) {
	const currentIndex = steps.findIndex((step) => step.key === currentKey);

	return (
		<nav aria-label="Progress" className={className}>
			<ol className="flex items-center gap-2">
				{steps.map((step, index) => {
					const state = index < currentIndex ? "done" : index === currentIndex ? "current" : "upcoming";

					return (
						<li key={step.key} className="flex flex-1 items-center gap-2">
							<div className="flex min-w-0 flex-1 flex-col gap-1.5">
								<span
									aria-hidden="true"
									className={cn(
										"rounded-pill h-0.5 w-full transition-colors duration-[var(--tempo-settled)] ease-[var(--ease-out)]",
										state === "upcoming" ? "bg-line" : "bg-accent",
									)}
								/>
								<span
									aria-current={state === "current" ? "step" : undefined}
									className={cn(
										"truncate text-[0.6875rem] font-medium tracking-[0.08em] uppercase",
										state === "current" ? "text-ink" : "text-ink-subtle",
									)}
								>
									{step.label}
								</span>
							</div>
						</li>
					);
				})}
			</ol>
		</nav>
	);
}
