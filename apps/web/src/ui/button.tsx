import { cva, type VariantProps } from "class-variance-authority";
import type { ComponentProps } from "react";
import { cn } from "@/lib/cn";

/**
 * Visual matrix for buttons and button-shaped links.
 *
 * The focus ring lives in the base rather than in a variant: accessibility is
 * not opt-in, and a variant added later would otherwise ship without one.
 *
 * Motion is deliberately short. On a 2GB Android device a 300ms transition on a
 * tap reads as lag, not polish.
 */
export const buttonVariants = cva(
	cn(
		"relative inline-flex select-none items-center justify-center gap-2 whitespace-nowrap",
		"rounded-control font-medium tracking-[-0.01em]",
		"transition-[background-color,border-color,color,box-shadow,transform] duration-[var(--tempo-instant)] ease-[var(--ease-out)]",
		"active:scale-[0.985]",
		"focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-canvas",
	),
	{
		variants: {
			variant: {
				primary: cn(
					"bg-accent text-accent-ink shadow-accent",
					"hover:bg-accent-hover",
					"disabled:bg-surface disabled:text-ink-subtle disabled:shadow-none",
				),
				secondary: cn(
					"border border-line bg-surface text-ink edge-light",
					"hover:border-line-strong hover:bg-raised",
					"disabled:text-ink-subtle",
				),
				ghost: cn("text-ink-muted", "hover:bg-surface hover:text-ink", "disabled:text-ink-subtle"),
				danger: cn("bg-critical text-accent-ink", "hover:brightness-110", "disabled:opacity-50"),
			},
			size: {
				sm: "h-8 px-3 text-[0.8125rem]",
				md: "h-10 px-4 text-sm",
				lg: "h-12 px-5 text-[0.9375rem]",
			},
			block: {
				true: "w-full",
				false: "",
			},
		},
		defaultVariants: { variant: "primary", size: "md", block: false },
	},
);

export type ButtonVariant = NonNullable<VariantProps<typeof buttonVariants>["variant"]>;
export type ButtonSize = NonNullable<VariantProps<typeof buttonVariants>["size"]>;

/**
 * Disabled styling is computed here rather than as a compound variant.
 *
 * A `<button disabled>` and an `<a aria-disabled>` need different selectors, and
 * expressing that in the cva matrix would take a 2×4 compound table to say what
 * one branch says plainly. Do not "clean this up" into the matrix.
 */
export const ariaDisabledClassName =
	"aria-disabled:pointer-events-none aria-disabled:cursor-not-allowed aria-disabled:opacity-60";

export interface ButtonProps
	extends ComponentProps<"button">,
		Omit<VariantProps<typeof buttonVariants>, "block"> {
	readonly block?: boolean;
}

export function Button({ className, variant, size, block, type = "button", ...props }: ButtonProps) {
	return (
		<button
			type={type}
			className={cn(
				buttonVariants({ variant, size, block: block ?? false }),
				"disabled:pointer-events-none disabled:cursor-not-allowed",
				className,
			)}
			{...props}
		/>
	);
}
