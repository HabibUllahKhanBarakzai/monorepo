import { useCallback, useEffect, useMemo, useState, type ReactNode } from "react";
import type { Result } from "@/api/result";
import type { SelfUser } from "@/api/types";
import { fetchCurrentStaff, signOutStaff } from "./api";
import { AuthContext, type AuthState } from "./auth-store";

export function AuthProvider({ children }: { readonly children: ReactNode }) {
	const [auth, setAuth] = useState<AuthState>({ state: "loading" });
	const refresh = useCallback(async () => {
		const result = await fetchCurrentStaff();
		setAuth(authStateFrom(result));
	}, []);
	const signOut = useCallback(async () => {
		await signOutStaff();
		setAuth({ state: "signed_out" });
	}, []);

	useEffect(() => {
		let active = true;
		void fetchCurrentStaff().then((result) => {
			if (active) setAuth(authStateFrom(result));
		});
		return () => {
			active = false;
		};
	}, []);

	const value = useMemo(() => ({ auth, refresh, signOut }), [auth, refresh, signOut]);
	return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

function authStateFrom(result: Result<SelfUser>): AuthState {
	if (!result.ok) return { state: "signed_out" };
	return result.data.staff_role === "admin"
		? { state: "authenticated", account: result.data }
		: { state: "forbidden", account: result.data };
}
