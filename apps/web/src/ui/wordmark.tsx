import Link from "next/link";
import { cn } from "@/lib/cn";

/**
 * The wordmark, as a link home.
 *
 * The mark is inline SVG rather than an image so it costs no request and paints
 * with the first byte of HTML — on a 3G connection a logo that arrives second is
 * a visible reflow at the top of every page.
 */
export function Wordmark({ className }: { readonly className?: string }) {
	return (
		<Link
			href="/"
			className={cn(
				"rounded-control text-ink inline-flex items-center gap-2 transition-opacity hover:opacity-80",
				"focus-visible:ring-ring focus-visible:ring-offset-canvas focus-visible:ring-2 focus-visible:ring-offset-4 focus-visible:outline-none",
				className,
			)}
		>
			<svg viewBox="0 0 20 20" aria-hidden="true" className="text-accent size-5">
				<path
					d="M4 16V5.5A1.5 1.5 0 0 1 5.5 4H10a4 4 0 0 1 0 8H7"
					fill="none"
					stroke="currentColor"
					strokeWidth="2.4"
					strokeLinecap="round"
					strokeLinejoin="round"
				/>
			</svg>
			<span className="text-[0.9375rem] font-semibold tracking-[-0.02em]">Preloved</span>
			<span className="sr-only">— home</span>
		</Link>
	);
}
