import { createContext, useContext } from "react";
import type { SelfUser } from "@/api/types";

export type AuthState =
	| { readonly state: "loading" }
	| { readonly state: "signed_out" }
	| { readonly state: "forbidden"; readonly account: SelfUser }
	| { readonly state: "authenticated"; readonly account: SelfUser };

export interface AuthValue {
	readonly auth: AuthState;
	readonly refresh: () => Promise<void>;
	readonly signOut: () => Promise<void>;
}

export const AuthContext = createContext<AuthValue | null>(null);

export function useAuth(): AuthValue {
	const value = useContext(AuthContext);
	if (!value) throw new Error("useAuth must be used inside AuthProvider");
	return value;
}
