import Link from "next/link";
import { notFound } from "next/navigation";
import { DemoProviderForm } from "../_components/demo-provider-form";

export default async function DemoProviderPage({
	searchParams,
}: {
	readonly searchParams: Promise<{ attempt_id?: string; token?: string }>;
}) {
	if (process.env.NODE_ENV === "production") notFound();
	const { attempt_id: attemptId, token } = await searchParams;
	if (!attemptId || !token) notFound();

	return (
		<div className="bg-sunken min-h-dvh px-5 py-10">
			<main className="rounded-card border-line bg-surface shadow-float mx-auto max-w-lg border p-6 sm:p-8">
				<header className="border-line flex items-center justify-between border-b pb-5">
					<div>
						<p className="text-ink text-lg font-semibold">HostedPay</p>
						<p className="text-ink-subtle text-xs">Local payment-provider simulator</p>
					</div>
					<span className="bg-positive-quiet text-positive rounded-pill px-3 py-1 text-xs">
						Secure session
					</span>
				</header>
				<div className="py-7 text-center">
					<div className="bg-accent-quiet text-accent mx-auto grid size-12 place-items-center rounded-full text-xl">
						↗
					</div>
					<p className="text-accent mt-5 text-xs font-semibold tracking-[0.14em] uppercase">
						Provider boundary
					</p>
					<h1 className="text-ink mt-2 text-2xl font-semibold tracking-[-0.03em]">Authorize your payment</h1>
					<p className="text-ink-muted mt-3 leading-6">
						In production, the contracted provider renders its own card or wallet fields here. This local
						simulator intentionally collects no real payment credentials.
					</p>
				</div>
				<div className="border-line bg-sunken rounded-control border p-4">
					<div className="flex items-center justify-between">
						<span className="text-ink-muted">Payment status</span>
						<strong className="text-caution">Not paid yet</strong>
					</div>
					<p className="text-ink-subtle mt-2 text-xs">
						Only provider confirmation—not visiting or leaving this page—can mark the order paid.
					</p>
				</div>
				<DemoProviderForm attemptId={attemptId} token={token} />
				<Link href="/search" className="text-ink-subtle hover:text-ink mt-4 block text-center text-xs">
					Cancel payment and return to Preloved
				</Link>
			</main>
		</div>
	);
}
