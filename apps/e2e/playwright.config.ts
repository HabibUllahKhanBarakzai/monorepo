import { defineConfig, devices } from "@playwright/test";

/**
 * Drives the web app against a running API and a real Postgres.
 *
 * Nothing is stubbed. The point of these specs is the seam the unit tests
 * cannot reach — cookies surviving a navigation, a Server Action's redirect, the
 * OTP boxes actually submitting — and every one of those is a lie when the
 * network layer is a mock.
 *
 * Both services are expected to be running (`make up`, `make api-run`,
 * `make web-dev`); see apps/e2e/README.md. The `operations` project additionally
 * needs `make operations-dev` on :3100, because the internal app is a separate
 * origin and is deliberately not reachable from the customer app.
 */
export default defineConfig({
	testDir: "./specs",
	fullyParallel: false, // one account per phone number: parallel runs collide
	forbidOnly: Boolean(process.env.CI),
	retries: process.env.CI ? 1 : 0,
	workers: 1,
	reporter: process.env.CI ? "github" : "list",

	use: {
		baseURL: process.env.PRELOVED_WEB_URL ?? "http://localhost:3000",
		trace: "retain-on-failure",
		// The target device is a low-end Android on a slow link, so a generous
		// action timeout here is realism rather than flakiness insurance.
		actionTimeout: 10_000,
	},

	projects: [
		{ name: "chromium", testIgnore: /operations\//, use: { ...devices["Desktop Chrome"] } },
		// The device that actually matters. Most sellers photograph, list and sign
		// up on a phone, and the boutique form is the longest thing in the flow.
		{ name: "android", testIgnore: /operations\//, use: { ...devices["Pixel 7"] } },
		// Staff work at a desk on a separate origin, so the internal app gets its
		// own project rather than a second baseURL threaded through every goto.
		{
			name: "operations",
			testMatch: /operations\/.*\.spec\.ts/,
			use: {
				...devices["Desktop Chrome"],
				baseURL: process.env.PRELOVED_OPERATIONS_URL ?? "http://localhost:3100",
			},
		},
	],
});
