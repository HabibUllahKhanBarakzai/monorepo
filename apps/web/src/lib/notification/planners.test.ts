import { describe, expect, it } from "vitest";
import { planNotificationDestination, planNotificationStreamEvent } from "./planners";

describe("planNotificationStreamEvent", () => {
	it("extracts a non-negative unread count from sync and notification events", () => {
		expect(planNotificationStreamEvent('{"unread_count":3}')).toEqual({
			action: "update",
			unreadCount: 3,
		});
	});

	it("ignores malformed and negative payloads", () => {
		expect(planNotificationStreamEvent("not-json")).toEqual({ action: "ignore", reason: "malformed" });
		expect(planNotificationStreamEvent('{"unread_count":-1}')).toEqual({
			action: "ignore",
			reason: "invalid_count",
		});
	});
});

describe("planNotificationDestination", () => {
	it("accepts known resource routes and refuses external redirects", () => {
		expect(planNotificationDestination("/offers/123e4567-e89b-12d3-a456-426614174000")).toEqual({
			action: "redirect",
			destination: "/offers/123e4567-e89b-12d3-a456-426614174000",
		});
		expect(planNotificationDestination("//evil.example/offers/123e4567-e89b-12d3-a456-426614174000")).toEqual(
			{
				action: "refuse",
				reason: "unsafe_destination",
			},
		);
	});
});
