import type { NextConfig } from "next";

const config: NextConfig = {
	reactStrictMode: true,

	// Emit a self-contained server bundle in .next/standalone, containing only
	// the files actually reached at runtime.
	//
	// This is the single biggest lever on image size. Without it the runtime
	// image needs the full node_modules tree — several hundred megabytes, most
	// of it build-time tooling that never executes in production.
	output: "standalone",

	// Next traces which files the server actually reaches and copies only those.
	// The tracer is conservative, and two things it keeps are pure waste in a
	// container:
	//
	//   typescript — 19 MB, pulled in only because this config file is .ts. It
	//   is a build-time compiler and never runs in production.
	//
	//   the glibc build of libvips — 16 MB. sharp ships a prebuilt binary per
	//   platform and the runtime image is Alpine, so the musl build is the one
	//   that loads and the glibc one can never be used. Excluding musl instead
	//   would break image optimisation, so the pattern below is deliberately
	//   specific about which of the two goes.
	// Each pattern is anchored at the pnpm store entry rather than matched
	// loosely. `node_modules/**/typescript/**` looks equivalent and is not: it
	// also matches next/dist/lib/typescript/, which the server requires at
	// startup, and removing it makes the container exit with MODULE_NOT_FOUND
	// before it serves anything.
	outputFileTracingExcludes: {
		"*": [
			"node_modules/.pnpm/typescript@*/**",
			"node_modules/.pnpm/@img+sharp-libvips-linux-x64@*/**",
			"node_modules/.pnpm/@img+sharp-libvips-linux-arm64@*/**",
		],
	},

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
