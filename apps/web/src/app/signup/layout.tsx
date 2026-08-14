import { Wordmark } from "@/ui/wordmark";

/**
 * The shell every signup step shares.
 *
 * A Server Component with no state, so the only JavaScript on the phone step is
 * the field itself. The centred column caps at a narrow measure on purpose: this
 * is a form, and a form that spans a laptop screen reads as an admin panel.
 */
export default function SignupLayout({ children }: { readonly children: React.ReactNode }) {
	return (
		<div className="relative flex min-h-dvh flex-col">
			{/*
			  A single soft wash behind the header. One gradient, no blur filter:
			  backdrop-filter on a 2GB Android device costs several frames per
			  scroll, and this is decoration.
			*/}
			<div
				aria-hidden="true"
				className="pointer-events-none absolute inset-x-0 top-0 h-72 bg-[radial-gradient(60%_100%_at_50%_0%,var(--accent-quiet),transparent_70%)]"
			/>

			<header className="relative px-5 py-6 sm:px-8">
				<Wordmark />
			</header>

			<main className="relative flex flex-1 items-start justify-center px-5 pb-16 sm:px-8">
				<div className="w-full max-w-[26rem]">{children}</div>
			</main>
		</div>
	);
}
