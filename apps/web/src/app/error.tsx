"use client";

import { useEffect } from "react";
import { Button } from "@/ui/button";
import { Panel, PanelHeader } from "@/ui/surface";

/**
 * The last resort.
 *
 * `error.message` is never rendered: in production Next replaces it with a
 * digest anyway, and in development showing a stack trace to a tester teaches
 * them to ignore this screen.
 */
export default function ErrorBoundary({
	error,
	reset,
}: {
	readonly error: Error & { digest?: string };
	readonly reset: () => void;
}) {
	useEffect(() => {
		console.error("[preloved] unhandled render failure", error);
	}, [error]);

	return (
		<div className="flex min-h-dvh items-center justify-center px-5">
			<div className="w-full max-w-[26rem]">
				<Panel>
					<PanelHeader
						title="Something went wrong"
						blurb="That is on us. Try again — nothing you entered has been lost."
					/>
					<Button block size="lg" onClick={reset}>
						Try again
					</Button>
					{error.digest ? (
						<p className="text-ink-subtle mt-4 text-center font-mono text-[0.75rem]">{error.digest}</p>
					) : null}
				</Panel>
			</div>
		</div>
	);
}
