import { Wordmark } from "@/ui/wordmark";

export default function SellLayout({ children }: { readonly children: React.ReactNode }) {
	return (
		<div className="relative flex min-h-dvh flex-col">
			<div
				aria-hidden="true"
				className="pointer-events-none absolute inset-x-0 top-0 h-72 bg-[radial-gradient(60%_100%_at_50%_0%,var(--accent-quiet),transparent_70%)]"
			/>

			<header className="relative px-5 py-6 sm:px-8">
				<Wordmark />
			</header>

			{/*
			  Wider than the signup column: the boutique form has a storefront
			  section, a city list and three terms, and squeezing that into the
			  narrow measure turns one screen into four of scrolling.
			*/}
			<main className="relative flex flex-1 items-start justify-center px-5 pb-16 sm:px-8">
				<div className="w-full max-w-[34rem]">{children}</div>
			</main>
		</div>
	);
}
