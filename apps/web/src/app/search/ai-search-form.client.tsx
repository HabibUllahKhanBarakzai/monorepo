"use client";

import { useRouter } from "next/navigation";
import { useState, useTransition, type FormEvent } from "react";
import { buttonVariants } from "@/ui/button";

export function AISearchForm({ initialQuery }: { readonly initialQuery: string }) {
	const router = useRouter();
	const [query, setQuery] = useState(initialQuery);
	const [isPending, startTransition] = useTransition();

	function submit(event: FormEvent<HTMLFormElement>) {
		event.preventDefault();
		const cleaned = query.trim();
		if (!cleaned) return;
		startTransition(() => router.push(`/search?mode=ai&ai=${encodeURIComponent(cleaned)}`));
	}

	return (
		<form
			onSubmit={submit}
			className="bg-surface shadow-raised rounded-card border-line mx-auto mt-7 flex max-w-4xl items-end gap-3 border p-3 sm:p-4"
		>
			<div className="min-w-0 flex-1">
				<label htmlFor="ai-marketplace-query" className="sr-only">
					Describe what you are looking for
				</label>
				<textarea
					id="ai-marketplace-query"
					rows={2}
					maxLength={500}
					value={query}
					onChange={(event) => setQuery(event.target.value)}
					onKeyDown={(event) => {
						if (event.key === "Enter" && !event.shiftKey) {
							event.preventDefault();
							event.currentTarget.form?.requestSubmit();
						}
					}}
					placeholder="Try: I need a medium formal under 20k for a mehndi in Lahore"
					className="text-ink placeholder:text-ink-subtle min-h-14 w-full resize-none bg-transparent px-2 py-2 text-base leading-6 outline-none"
				/>
			</div>
			<button disabled={isPending || !query.trim()} className={buttonVariants({ size: "lg" })}>
				{isPending ? (
					<>
						<span
							className="size-3 animate-spin rounded-full border-2 border-current border-t-transparent"
							aria-hidden="true"
						/>
						Searching…
					</>
				) : (
					<>
						Find pieces <span aria-hidden="true">→</span>
					</>
				)}
			</button>
			<p className="sr-only" role="status" aria-live="polite">
				{isPending ? "AI is interpreting your request and searching the catalogue." : ""}
			</p>
		</form>
	);
}
