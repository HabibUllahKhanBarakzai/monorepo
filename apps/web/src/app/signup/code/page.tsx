import type { Metadata } from "next";
import Link from "next/link";
import { redirect } from "next/navigation";
import { devCodeVisible, readPendingChallenge } from "@/lib/preloved/session.server";
import { Callout } from "@/ui/callout";
import { readIntent, withIntent } from "@/lib/signup/planners";
import { SIGNUP_STEPS, signupRailSteps } from "@/lib/signup/registry";
import { ProgressRail } from "@/ui/progress-rail";
import { Panel, PanelHeader } from "@/ui/surface";
import { CodeForm } from "../_components/code-form";

export const metadata: Metadata = {
	title: "Enter your code",
};

export default async function CodeStepPage({
	searchParams,
}: {
	readonly searchParams: Promise<{ next?: string }>;
}) {
	const intent = readIntent((await searchParams).next);

	// The challenge lives in an HttpOnly cookie, so a refresh or a backgrounded
	// tab lands back here intact. Arriving with no cookie means a very stale tab
	// or a direct link — either way the number has to be entered again.
	const pending = await readPendingChallenge();
	if (!pending) {
		redirect(withIntent(SIGNUP_STEPS.phone.path, intent));
	}

	const step = SIGNUP_STEPS.code;

	return (
		<div className="space-y-6">
			<ProgressRail steps={signupRailSteps()} currentKey="code" />

			<Panel>
				<PanelHeader title={step.title} blurb={step.blurb} />

				{/*
				  There is no SMS provider yet, so in development the code is shown
				  here instead. Gated on both NODE_ENV and an explicit env flag, and
				  the API refuses to echo the code at all outside development — three
				  switches, all of which have to be wrong for this to leak.
				*/}
				{devCodeVisible() && pending.devCode ? (
					<Callout tone="caution" className="mb-5">
						<span className="font-medium">Development</span> — your code is{" "}
						<span data-testid="dev-otp" className="font-mono tracking-widest">
							{pending.devCode}
						</span>
					</Callout>
				) : null}

				<CodeForm
					intent={intent}
					maskedPhone={pending.maskedPhone}
					resendAvailableAt={pending.resendAvailableAt}
				/>
			</Panel>

			<p className="text-ink-subtle text-center text-[0.8125rem]">
				<Link
					href={withIntent(SIGNUP_STEPS.phone.path, intent)}
					className="rounded-control text-ink-muted hover:text-ink focus-visible:ring-ring underline-offset-4 transition-colors hover:underline focus-visible:ring-2 focus-visible:outline-none"
				>
					Use a different number
				</Link>
			</p>
		</div>
	);
}
