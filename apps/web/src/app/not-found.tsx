import Link from "next/link";
import { buttonVariants } from "@/ui/button";
import { Panel, PanelHeader } from "@/ui/surface";

export default function NotFound() {
	return (
		<div className="flex min-h-dvh items-center justify-center px-5">
			<div className="w-full max-w-[26rem]">
				<Panel>
					<PanelHeader title="Page not found" blurb="That link does not lead anywhere." />
					<Link href="/" className={buttonVariants({ block: true, variant: "secondary" })}>
						Back to Preloved
					</Link>
				</Panel>
			</div>
		</div>
	);
}
