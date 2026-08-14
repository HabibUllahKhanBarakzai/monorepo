import type { NextConfig } from "next";

const config: NextConfig = {
	reactStrictMode: true,

	// Low-end Android on a throttled connection is the target device, so the
	// modern formats are not an optimisation — they are most of the page weight.
	images: {
		formats: ["image/avif", "image/webp"],
	},

	// The API is reached server-side from Server Actions, never from the browser,
	// so no rewrite or CORS hop exists in the request path.
	typescript: {
		ignoreBuildErrors: false,
	},
};

export default config;
