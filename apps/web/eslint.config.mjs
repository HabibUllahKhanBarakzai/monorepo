import next from "eslint-config-next";
import tseslint from "typescript-eslint";

/**
 * `eslint-config-next` 16 ships a flat config array directly. Wrapping it in
 * `FlatCompat` — as every Next 14/15 template does — makes eslintrc try to
 * serialise the plugin objects and die on a circular reference.
 */
const config = [
	{
		// Generated from apps/api/openapi.yaml. Editing it is how the client and
		// the contract drift, and drift on a payments surface is a production bug
		// rather than a compile error.
		ignores: [".next/**", "node_modules/**", "src/lib/api/schema.ts"],
	},
	...next,
	{
		// Scoped to TypeScript, and carrying its own plugin reference: in flat
		// config a rule must find its plugin in the object that enables it.
		files: ["**/*.ts", "**/*.tsx"],
		plugins: { "@typescript-eslint": tseslint.plugin },
		rules: {
			"@typescript-eslint/consistent-type-imports": ["error", { prefer: "type-imports" }],
			"@typescript-eslint/no-unused-vars": ["error", { argsIgnorePattern: "^_" }],
		},
	},
];

export default config;
