import { afterEach, describe, expect, it } from "vitest";
import { operationsURL } from "./operations-url";

const original = process.env.PRELOVED_OPERATIONS_URL;
afterEach(() => {
	process.env.PRELOVED_OPERATIONS_URL = original;
});

describe("operationsURL", () => {
	it("targets the separate local portal by default", () => {
		delete process.env.PRELOVED_OPERATIONS_URL;
		expect(operationsURL("/orders/123")).toBe("http://localhost:3100/orders/123");
	});

	it("fails closed when configuration contains credentials", () => {
		process.env.PRELOVED_OPERATIONS_URL = "https://staff:secret@example.com";
		expect(operationsURL("/listings")).toBe("http://localhost:3100/listings");
	});
});
