import { NavLink, Outlet } from "react-router-dom";
import { useAuth } from "@/auth/auth-store";

export function OperationsShell() {
	const { auth, signOut } = useAuth();
	if (auth.state !== "authenticated") return null;
	return (
		<div className="app-shell">
			<aside className="sidebar">
				<div className="wordmark">
					<span className="brand-mark small">P</span>
					<span>Preloved</span>
				</div>
				<p className="eyebrow sidebar-label">Operations</p>
				<nav>
					<NavItem to="/orders" label="Order operations" />
					<NavItem to="/payments" label="Manual payments" />
					<NavItem to="/reviews" label="Transaction reviews" />
					<NavItem to="/listings" label="Listing reviews" />
				</nav>
				<div className="staff-card">
					<strong>@{auth.account.handle ?? "staff"}</strong>
					<span>Administrator</span>
					<button onClick={() => void signOut()}>Sign out</button>
				</div>
			</aside>
			<div className="workspace">
				<header className="topbar">
					<div>
						<span className="mobile-wordmark">Preloved Ops</span>
						<span className="desktop-context">Internal operations workspace</span>
					</div>
					<span className="environment">Local development</span>
				</header>
				<Outlet />
			</div>
		</div>
	);
}

function NavItem({ to, label }: { readonly to: string; readonly label: string }) {
	return (
		<NavLink to={to} className={({ isActive }) => `nav-item${isActive ? " active" : ""}`}>
			{label}
		</NavLink>
	);
}
