import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { BrowserRouter } from "react-router-dom";
import { App } from "./app";
import { AuthProvider } from "./auth/auth-context";
import "./styles.css";

const root = document.getElementById("root");
if (!root) throw new Error("Operations root element is missing");

createRoot(root).render(
	<StrictMode>
		<BrowserRouter basename={import.meta.env.BASE_URL}>
			<AuthProvider>
				<App />
			</AuthProvider>
		</BrowserRouter>
	</StrictMode>,
);
