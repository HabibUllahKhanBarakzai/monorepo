import { Navigate, Outlet, useLocation } from "react-router-dom";
import { useAuth } from "./auth-store";

export function RequireStaff() {
	const { auth } = useAuth();
	const location = useLocation();
	if (auth.state === "loading")
		return (
			<div className="screen-center">
				<div className="loader" />
				<p>Checking staff access…</p>
			</div>
		);
	if (auth.state === "signed_out")
		return <Navigate to="/login" state={{ from: location.pathname }} replace />;
	if (auth.state === "forbidden")
		return (
			<div className="screen-center">
				<div className="access-card">
					<p className="eyebrow">Restricted</p>
					<h1>Operations access required</h1>
					<p>@{auth.account.handle ?? "account"} is signed in but is not an administrator.</p>
				</div>
			</div>
		);
	return <Outlet />;
}
