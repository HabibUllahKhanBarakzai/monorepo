import { cva, type VariantProps } from "class-variance-authority";
import type { ReactNode } from "react";
import { cn } from "@/lib/cn";

const calloutVariants = cva(
	"flex gap-3 rounded-control border px-3.5 py-3 text-[0.8125rem] animate-[rise_var(--tempo-quick)_var(--ease-out)]",
	{
		variants: {
			tone: {
				neutral: "border-line bg-sunken text-ink-muted",
				accent: "border-accent-line bg-accent-quiet text-ink",
				positive: "border-positive/30 bg-positive-quiet text-ink",
				caution: "border-caution/30 bg-caution-quiet text-ink",
				critical: "border-critical/40 bg-critical-quiet text-ink",
			},
		},
		defaultVariants: { tone: "neutral" },
	},
);

export type CalloutTone = NonNullable<VariantProps<typeof calloutVariants>["tone"]>;

/**
 * A short block of consequence.
 *
 * `critical` carries `role="alert"` so a failed submit is announced; the other
 * tones are ambient and must not interrupt, which is why the role is tone-driven
 * rather than a prop a caller can forget to pass.
 */
export function Callout({
	tone,
	icon,
	children,
	className,
}: {
	readonly tone?: CalloutTone;
	readonly icon?: ReactNode;
	readonly children: ReactNode;
	readonly className?: string;
}) {
	return (
		<div
			role={tone === "critical" ? "alert" : undefined}
			className={cn(calloutVariants({ tone }), className)}
		>
			{icon ? (
				<span aria-hidden="true" className="mt-px shrink-0">
					{icon}
				</span>
			) : null}
			<div className="min-w-0 flex-1">{children}</div>
		</div>
	);
}
