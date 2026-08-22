const DEFAULT_OPERATIONS_URL = "http://localhost:3100";

/** Build a safe internal-portal URL from the server-owned environment setting. */
export function operationsURL(path = "/"): string {
	const configured = process.env.PRELOVED_OPERATIONS_URL ?? DEFAULT_OPERATIONS_URL;
	try {
		const base = new URL(configured);
		if ((base.protocol !== "http:" && base.protocol !== "https:") || base.username || base.password) {
			return new URL(path, DEFAULT_OPERATIONS_URL).href;
		}
		return new URL(path, base).href;
	} catch {
		return new URL(path, DEFAULT_OPERATIONS_URL).href;
	}
}
