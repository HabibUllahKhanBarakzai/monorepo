import { Navigate, Route, Routes } from "react-router-dom";
import { LoginPage } from "@/auth/login-page";
import { RequireStaff } from "@/auth/require-staff";
import { ListingDetailPage } from "@/moderation/listing-detail-page";
import { ListingsPage } from "@/moderation/listings-page";
import { OrderDetailPage } from "@/orders/order-detail-page";
import { OrdersPage } from "@/orders/orders-page";
import { PaymentsPage } from "@/payments/payments-page";
import { ReviewsPage } from "@/reviews/reviews-page";
import { OperationsShell } from "@/shell/operations-shell";

export function App() {
	return (
		<Routes>
			<Route path="/login" element={<LoginPage />} />
			<Route element={<RequireStaff />}>
				<Route element={<OperationsShell />}>
					<Route index element={<Navigate to="/orders" replace />} />
					<Route path="orders" element={<OrdersPage />} />
					<Route path="orders/:orderId" element={<OrderDetailPage />} />
					<Route path="payments" element={<PaymentsPage />} />
					<Route path="reviews" element={<ReviewsPage />} />
					<Route path="listings" element={<ListingsPage />} />
					<Route path="listings/:listingId" element={<ListingDetailPage />} />
				</Route>
			</Route>
			<Route path="*" element={<Navigate to="/orders" replace />} />
		</Routes>
	);
}
