import type { Metadata, Viewport } from "next";
import { Inter } from "next/font/google";
import "./globals.css";

/**
 * `display: "swap"` so text paints in the fallback face immediately. On a
 * throttled 3G connection, blocking on a webfont is a blank screen for a second
 * and a half — the single worst thing this app can do to its target device.
 */
const inter = Inter({
	subsets: ["latin"],
	display: "swap",
	variable: "--font-inter",
});

export const metadata: Metadata = {
	title: {
		default: "Preloved — buy and sell preloved fashion in Pakistan",
		template: "%s · Preloved",
	},
	description: "Buy and sell preloved eastern and western wear across Pakistan, with escrow on every order.",
	applicationName: "Preloved",
	formatDetection: { telephone: false },
};

export const viewport: Viewport = {
	// Zoom is never disabled. A signup form on a 5-inch screen is exactly where
	// someone needs to pinch in.
	initialScale: 1,
	width: "device-width",
	viewportFit: "cover",
	// The browser chrome colour has to be a concrete value — a <meta> tag cannot
	// read a CSS custom property. These two must be kept in step with `--canvas`
	// in brand.css by hand; there is no mechanism that can do it for us.
	themeColor: [
		{ media: "(prefers-color-scheme: dark)", color: "#0d0e12" }, // design-tokens-allow
		{ media: "(prefers-color-scheme: light)", color: "#fcfcfd" }, // design-tokens-allow
	],
};

export default function RootLayout({ children }: { readonly children: React.ReactNode }) {
	return (
		<html lang="en" className={inter.variable}>
			<body className="bg-canvas min-h-dvh antialiased">{children}</body>
		</html>
	);
}
