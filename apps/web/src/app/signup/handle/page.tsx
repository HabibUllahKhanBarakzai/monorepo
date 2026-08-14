import type { Metadata } from "next";
import { redirect } from "next/navigation";
import { readIntent, withIntent } from "@/lib/signup/planners";
import { SIGNUP_STEPS, signupRailSteps } from "@/lib/signup/registry";
import { ProgressRail } from "@/ui/progress-rail";
import { Panel, PanelHeader } from "@/ui/surface";
import { currentAccount } from "../actions";
import { HandleForm } from "../_components/handle-form";

export const metadata: Metadata = {
	title: "Pick a handle",
};

export default async function HandleStepPage({
	searchParams,
}: {
	readonly searchParams: Promise<{ next?: string }>;
}) {
	const intent = readIntent((await searchParams).next);

	const account = await currentAccount();
	if (!account) {
		redirect(withIntent(SIGNUP_STEPS.phone.path, intent));
	}
	// Already past Stage 1.3 — coming back here would offer to change something
	// that cannot be changed.
	if (account.handle !== null) {
		redirect(intent === "sell" ? "/sell" : "/");
	}

	const step = SIGNUP_STEPS.handle;

	return (
		<div className="space-y-6">
			<ProgressRail steps={signupRailSteps()} currentKey="handle" />

			<Panel>
				<PanelHeader title={step.title} blurb={step.blurb} />
				<HandleForm intent={intent} />
			</Panel>
		</div>
	);
}
