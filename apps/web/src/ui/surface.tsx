import type { ComponentProps, ReactNode } from "react";
import { cn } from "@/lib/cn";

/**
 * The card the whole flow sits on.
 *
 * One component so every step has the same width, padding and hairline. Steps
 * that each style their own container are how a flow starts shifting by four
 * pixels between screens.
 */
export function Panel({ className, ...props }: ComponentProps<"div">) {
	return (
		<div
			className={cn(
				"rounded-card border-line bg-surface shadow-raised edge-light border",
				"p-6 sm:p-8",
				className,
			)}
			{...props}
		/>
	);
}

/**
 * A step heading.
 *
 * `animate-[rise]` on the whole block rather than per element: staggered entrances
 * look considered on a laptop and look broken at 4fps on a budget phone.
 */
export function PanelHeader({
	title,
	blurb,
	className,
}: {
	readonly title: string;
	readonly blurb?: ReactNode;
	readonly className?: string;
}) {
	return (
		<header className={cn("mb-6 animate-[rise_var(--tempo-settled)_var(--ease-out)]", className)}>
			<h1 className="text-ink text-xl font-semibold tracking-[-0.02em] text-balance sm:text-2xl">{title}</h1>
			{blurb ? <p className="text-ink-muted mt-2 text-balance">{blurb}</p> : null}
		</header>
	);
}

/** A hairline divider that matches the panel border. */
export function Divider({ className }: { readonly className?: string }) {
	return <hr className={cn("border-line border-t", className)} />;
}
