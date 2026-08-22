export default function MarketplaceSearchLoading() {
	return (
		<main className="mx-auto max-w-[1440px] px-4 py-14 sm:px-6 lg:px-8" aria-busy="true">
			<div className="mx-auto max-w-3xl text-center" role="status">
				<div className="bg-accent-quiet rounded-card mx-auto flex size-12 items-center justify-center">
					<span className="text-accent size-5 animate-spin rounded-full border-2 border-current border-t-transparent" />
				</div>
				<h1 className="text-ink mt-5 text-xl font-semibold">Finding the closest pieces</h1>
				<p className="text-ink-muted mt-2">Reading your priorities, then checking approved listings.</p>
				<span className="sr-only">AI marketplace search is loading.</span>
			</div>
			<div className="mt-12 grid grid-cols-2 gap-4 md:grid-cols-3 lg:grid-cols-4">
				{Array.from({ length: 8 }, (_, index) => (
					<div key={index}>
						<div className="bg-surface rounded-card border-line aspect-[4/5] animate-pulse border" />
						<div className="bg-surface rounded-pill mt-3 h-3 w-2/3 animate-pulse" />
						<div className="bg-surface rounded-pill mt-2 h-4 animate-pulse" />
					</div>
				))}
			</div>
		</main>
	);
}
