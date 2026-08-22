import { useCallback, useEffect, useState, type DependencyList } from "react";
import type { ApiError, Result } from "@/api/result";

export type RemoteData<T> =
	| { readonly state: "loading" }
	| { readonly state: "failure"; readonly error: ApiError }
	| { readonly state: "success"; readonly data: T };

/** Load a Result-returning boundary and expose explicit loading, success, and failure states. */
export function useRemoteData<T>(load: () => Promise<Result<T>>, dependencies: DependencyList) {
	const [revision, setRevision] = useState(0);
	const [remote, setRemote] = useState<RemoteData<T>>({ state: "loading" });
	const reload = useCallback(() => setRevision((value) => value + 1), []);

	useEffect(() => {
		let active = true;
		setRemote({ state: "loading" });
		void load().then((result) => {
			if (!active) return;
			setRemote(
				result.ok ? { state: "success", data: result.data } : { state: "failure", error: result.error },
			);
		});
		return () => {
			active = false;
		};
		// The caller owns the dependency list, matching React's effect contract.
		// eslint-disable-next-line react-hooks/exhaustive-deps
	}, [...dependencies, revision]);

	return { remote, reload } as const;
}
