import { userMessage, type ApiError } from "@/api/result";

export function LoadingPanel({ label = "Loading queue…" }: { readonly label?: string }) {
	return (
		<div className="remote-panel">
			<div className="loader" />
			<p>{label}</p>
		</div>
	);
}

export function FailurePanel({ error, retry }: { readonly error: ApiError; readonly retry: () => void }) {
	return (
		<div className="remote-panel critical">
			<h2>Could not load this workspace</h2>
			<p>{userMessage(error)}</p>
			<button className="button secondary" onClick={retry}>
				Try again
			</button>
		</div>
	);
}
