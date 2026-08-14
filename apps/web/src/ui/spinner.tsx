import { cn } from "@/lib/cn";

/**
 * An inline busy indicator.
 *
 * Carries its own live-region semantics so no call site has to remember them —
 * a spinner without `role="status"` is invisible to a screen reader, and this
 * one appears on every submit in the signup flow.
 */
export function Spinner({ className, label = "Working" }: { className?: string; label?: string }) {
	return (
		<span role="status" aria-busy="true" className={cn("inline-flex items-center", className)}>
			<svg
				aria-hidden="true"
				viewBox="0 0 16 16"
				className="size-4 animate-spin motion-reduce:animate-none"
				fill="none"
			>
				<circle cx="8" cy="8" r="6.5" stroke="currentColor" strokeOpacity="0.25" strokeWidth="2" />
				<path d="M14.5 8A6.5 6.5 0 0 0 8 1.5" stroke="currentColor" strokeWidth="2" strokeLinecap="round" />
			</svg>
			<span className="sr-only">{label}</span>
		</span>
	);
}
