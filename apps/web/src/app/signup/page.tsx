import type { Metadata } from "next";
import { readIntent } from "@/lib/signup/planners";
import { SIGNUP_STEPS, signupRailSteps } from "@/lib/signup/registry";
import { ProgressRail } from "@/ui/progress-rail";
import { Panel, PanelHeader } from "@/ui/surface";
import { PhoneForm } from "./_components/phone-form";

export const metadata: Metadata = {
	title: "Create your account",
};

export default async function PhoneStepPage({
	searchParams,
}: {
	readonly searchParams: Promise<{ next?: string }>;
}) {
	const intent = readIntent((await searchParams).next);
	const step = SIGNUP_STEPS.phone;

	return (
		<div className="space-y-6">
			<ProgressRail steps={signupRailSteps()} currentKey="phone" />

			<Panel>
				<PanelHeader
					title={intent === "sell" ? "Start selling on Preloved" : step.title}
					blurb={intent === "sell" ? "First, the account. It takes about a minute." : step.blurb}
				/>
				<PhoneForm intent={intent} />
			</Panel>
		</div>
	);
}
