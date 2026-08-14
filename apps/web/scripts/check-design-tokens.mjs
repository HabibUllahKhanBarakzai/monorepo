#!/usr/bin/env node
/**
 * Fail the build if a component writes a colour literal.
 *
 * The token layer only holds if it is the only way to name a colour. One `#fff`
 * that nobody notices becomes ten, and then a rebrand or a light-mode fix is a
 * grep across the whole tree instead of an edit to `brand.css`.
 *
 * Escape hatch: put `design-tokens-allow` in a comment on the same line. Real
 * cases exist — a swatch coming from catalogue data, a themed <meta> colour.
 */
import { readdirSync, readFileSync, statSync } from "node:fs";
import { join } from "node:path";

const ROOTS = ["src/ui", "src/app"];
const EXTENSIONS = [".tsx", ".ts"];
const ALLOW = "design-tokens-allow";

// Hex, rgb(), hsl(), oklch() written inline. `brand.css` is deliberately not
// scanned: it is where these are supposed to live.
const LITERAL = /(#[0-9a-fA-F]{3,8}\b|\b(?:rgb|rgba|hsl|hsla|oklch)\s*\()/;

function* walk(directory) {
	for (const entry of readdirSync(directory)) {
		const path = join(directory, entry);
		if (statSync(path).isDirectory()) {
			yield* walk(path);
		} else if (EXTENSIONS.some((extension) => path.endsWith(extension))) {
			yield path;
		}
	}
}

const offences = [];

for (const root of ROOTS) {
	for (const path of walk(root)) {
		const lines = readFileSync(path, "utf8").split("\n");
		lines.forEach((line, index) => {
			if (LITERAL.test(line) && !line.includes(ALLOW)) {
				offences.push(`${path}:${index + 1}  ${line.trim()}`);
			}
		});
	}
}

if (offences.length > 0) {
	console.error(`\nColour literals outside the token layer (${offences.length}):\n`);
	for (const offence of offences) console.error(`  ${offence}`);
	console.error(
		`\nUse a semantic token (bg-surface, text-ink-muted, border-line) or add a` +
			` "${ALLOW}" comment on the line if it is genuinely data.\n`,
	);
	process.exit(1);
}

console.log("Design tokens: no colour literals in src/ui or src/app.");
