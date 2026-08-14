import { describe, expect, it } from "vitest";
import {
	conflictError,
	getUserMessage,
	httpError,
	invalidError,
	networkError,
	problemsByField,
	rateLimitedError,
	unauthenticatedError,
} from "./result";

describe("retryability is decided at construction", () => {
	it("marks a server error retryable and a client error not", () => {
		expect(httpError(503, "unavailable").error.isRetryable).toBe(true);
		expect(httpError(400, "bad request").error.isRetryable).toBe(false);
	});

	it("marks a network failure retryable", () => {
		expect(networkError("refused").error.isRetryable).toBe(true);
	});

	// Retrying would spend the very allowance the user is waiting on.
	it("does not mark a rate limit automatically retryable", () => {
		expect(rateLimitedError(30, "slow down").error.isRetryable).toBe(false);
	});
});

describe("getUserMessage", () => {
	it("never leaks a network or http message to the reader", () => {
		expect(getUserMessage(networkError("ECONNREFUSED 127.0.0.1:8080").error)).not.toContain("ECONNREFUSED");
		expect(getUserMessage(httpError(500, "pq: duplicate key value").error)).not.toContain("pq:");
	});

	// Conflict messages are authored by the API for this exact state, and are
	// more useful than anything generic.
	it("passes a conflict message through", () => {
		expect(getUserMessage(conflictError(409, "You already sell on Preloved").error)).toBe(
			"You already sell on Preloved",
		);
	});

	it("counts a short wait in seconds and a long one in minutes", () => {
		expect(getUserMessage(rateLimitedError(30, "").error)).toContain("30 seconds");
		expect(getUserMessage(rateLimitedError(600, "").error)).toContain("10 minutes");
	});

	it("falls back to the first field problem when a 422 has no summary", () => {
		const error = invalidError(
			[{ field: "phone", code: "phone_unrecognised", message: "That is not a Pakistani mobile." }],
			"",
		).error;

		expect(getUserMessage(error)).toBe("That is not a Pakistani mobile.");
	});

	it("has copy for an unauthenticated session", () => {
		expect(getUserMessage(unauthenticatedError().error)).not.toBe("");
	});
});

describe("problemsByField", () => {
	// The seller form renders each of the three terms against its own control,
	// and all three arrive together.
	it("indexes every problem so each field can render its own", () => {
		const error = invalidError(
			[
				{ field: "city", code: "city_unknown", message: "Choose a city." },
				{ field: "terms.replica_policy", code: "not_accepted", message: "Accept the replica policy." },
				{
					field: "terms.on_platform_dealing",
					code: "not_accepted",
					message: "Keep deals on Preloved.",
				},
			],
			"",
		).error;

		const byField = problemsByField(error);

		expect(Object.keys(byField)).toHaveLength(3);
		expect(byField["terms.replica_policy"]?.message).toBe("Accept the replica policy.");
	});

	it("keeps the first problem when a field somehow has two", () => {
		const error = invalidError(
			[
				{ field: "handle", code: "too_short", message: "Too short." },
				{ field: "handle", code: "taken", message: "Taken." },
			],
			"",
		).error;

		expect(problemsByField(error).handle?.code).toBe("too_short");
	});

	it("is empty for an error that carries no field problems", () => {
		expect(problemsByField(networkError("offline").error)).toEqual({});
	});
});
