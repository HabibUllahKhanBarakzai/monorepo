import type { ComponentProps, ReactNode } from "react";
import { cn } from "@/lib/cn";

/**
 * A radio rendered as a card.
 *
 * The native input stays in the DOM, visually hidden but focusable, so keyboard
 * navigation, form submission and screen-reader semantics all come from the
 * platform. A div with `role="radio"` and a click handler would have to
 * reimplement arrow-key roving, and would get it slightly wrong.
 *
 * Selection is signalled by border, background and a filled dot together —
 * never by colour alone.
 */
export interface ChoiceCardProps extends Omit<ComponentProps<"input">, "type" | "children"> {
	readonly label: string;
	readonly description?: ReactNode;
	readonly children?: ReactNode;
}

export function ChoiceCard({ label, description, children, className, ...props }: ChoiceCardProps) {
	return (
		<label
			className={cn(
				"group rounded-card border-line bg-surface relative flex cursor-pointer gap-3 border p-4",
				"transition-[border-color,background-color,box-shadow] duration-[var(--tempo-quick)] ease-[var(--ease-out)]",
				"hover:border-line-strong hover:bg-raised",
				"has-[:checked]:border-accent has-[:checked]:bg-accent-quiet has-[:checked]:shadow-accent",
				"has-[:focus-visible]:ring-ring has-[:focus-visible]:ring-offset-canvas has-[:focus-visible]:ring-2 has-[:focus-visible]:ring-offset-2",
				"has-[:disabled]:cursor-not-allowed has-[:disabled]:opacity-60",
				className,
			)}
		>
			<input type="radio" className="peer sr-only" {...props} />

			<span
				aria-hidden="true"
				className={cn(
					"rounded-pill border-line-strong mt-0.5 grid size-4 shrink-0 place-items-center border",
					"transition-colors duration-[var(--tempo-instant)]",
					"peer-checked:border-accent peer-checked:bg-accent",
				)}
			>
				{/* The dot is a descendant, not a sibling, of the input — so it reads
				    the checked state off the label via `group-has`, not via `peer`. */}
				<span className="rounded-pill bg-accent-ink size-1.5 opacity-0 transition-opacity group-has-[:checked]:opacity-100" />
			</span>

			<span className="min-w-0 flex-1">
				<span className="text-ink block font-medium">{label}</span>
				{description ? <span className="text-ink-muted mt-0.5 block">{description}</span> : null}
				{children}
			</span>
		</label>
	);
}
