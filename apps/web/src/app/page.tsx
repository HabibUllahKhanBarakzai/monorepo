import Link from "next/link";
import { buttonVariants } from "@/ui/button";
import { Wordmark } from "@/ui/wordmark";
import { currentAccount } from "./signup/actions";

/**
 * A placeholder home, standing in for the browse surface until the catalogue
 * lands. It exists so the signup flow has somewhere to finish and somewhere to
 * start from.
 */
export default async function HomePage() {
	const account = await currentAccount();

	return (
		<div className="relative flex min-h-dvh flex-col">
			<div
				aria-hidden="true"
				className="pointer-events-none absolute inset-x-0 top-0 h-96 bg-[radial-gradient(55%_100%_at_50%_0%,var(--accent-quiet),transparent_70%)]"
			/>

			<header className="relative flex items-center justify-between px-5 py-6 sm:px-8">
				<Wordmark />
				{account ? (
					<span className="text-ink-muted font-mono text-[0.8125rem]">@{account.handle}</span>
				) : (
					<Link href="/signup" className={buttonVariants({ variant: "ghost", size: "sm" })}>
						Sign in
					</Link>
				)}
			</header>

			<main className="relative flex flex-1 items-center justify-center px-5 pb-24 sm:px-8">
				<div className="w-full max-w-lg text-center">
					<h1 className="text-ink text-3xl font-semibold tracking-[-0.03em] text-balance sm:text-4xl">
						Preloved fashion, bought and sold safely
					</h1>
					<p className="text-ink-muted mx-auto mt-4 max-w-md text-balance">
						Escrow on every order. Your real name and address are never shown to the person on the other side.
					</p>

					<div className="mt-8 flex flex-col gap-3 sm:flex-row sm:justify-center">
						{account?.seller ? (
							<Link href="/listings" className={buttonVariants({ size: "lg" })}>
								Your selling dashboard
							</Link>
						) : (
							<Link href={account ? "/sell" : "/signup?next=sell"} className={buttonVariants({ size: "lg" })}>
								Start selling
							</Link>
						)}
						{account ? null : (
							<Link href="/signup" className={buttonVariants({ variant: "secondary", size: "lg" })}>
								Create an account
							</Link>
						)}
					</div>
				</div>
			</main>
		</div>
	);
}
