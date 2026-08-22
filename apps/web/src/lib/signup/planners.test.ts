import { describe, expect, it } from "vitest";
import {
	deriveStorefrontSlug,
	formatPhoneAsTyped,
	looksSubmittable,
	planDestination,
	planResend,
	planSellerRegistration,
	readIntent,
	readTerms,
	withIntent,
} from "./planners";

describe("formatPhoneAsTyped", () => {
	it("groups a local number after the operator code", () => {
		expect(formatPhoneAsTyped("03001234567")).toBe("0300 1234567");
	});

	it("rewrites a pasted E.164 number into the local form people recognise", () => {
		expect(formatPhoneAsTyped("+923001234567")).toBe("0300 1234567");
	});

	it("rewrites a pasted IDD number into the local form", () => {
		expect(formatPhoneAsTyped("00923001234567")).toBe("0300 1234567");
	});

	it("adds the trunk zero to significant digits typed alone", () => {
		expect(formatPhoneAsTyped("3001234567")).toBe("0300 1234567");
	});

	it("keeps a part-typed number stable so the caret does not jump", () => {
		expect(formatPhoneAsTyped("030")).toBe("030");
		expect(formatPhoneAsTyped("0300")).toBe("0300");
		expect(formatPhoneAsTyped("03001")).toBe("0300 1");
	});

	it("ignores punctuation the user or their contacts app added", () => {
		expect(formatPhoneAsTyped("(0300) 123-4567")).toBe("0300 1234567");
	});

	it("stops at a full number rather than accepting extra digits", () => {
		expect(formatPhoneAsTyped("030012345678999")).toBe("0300 1234567");
	});

	it("leaves an empty field empty", () => {
		expect(formatPhoneAsTyped("")).toBe("");
	});
});

describe("looksSubmittable", () => {
	it("accepts every spelling of a complete mobile number", () => {
		for (const spelling of [
			"0300 1234567",
			"+92 300 1234567",
			"0092 300 1234567",
			"3001234567",
			"03001234567",
		]) {
			expect(looksSubmittable(spelling), spelling).toBe(true);
		}
	});

	it("rejects an incomplete number", () => {
		expect(looksSubmittable("0300 123")).toBe(false);
	});

	// A landline cannot receive an SMS, so it cannot hold an account.
	it("rejects a landline", () => {
		expect(looksSubmittable("042 1234567")).toBe(false);
	});
});

describe("planDestination", () => {
	it("returns a buyer to the exact checkout after authentication", () => {
		expect(
			planDestination({
				profileComplete: true,
				alreadySells: false,
				intent: "checkout:216c8005-17a4-4edb-9038-5130473c389c",
			}),
		).toEqual({ action: "enter_app", path: "/checkout/216c8005-17a4-4edb-9038-5130473c389c" });
	});
	it("returns a buyer to the item offer form after authentication", () => {
		expect(
			planDestination({
				profileComplete: true,
				alreadySells: false,
				intent: "offer:216c8005-17a4-4edb-9038-5130473c389c",
			}),
		).toEqual({ action: "enter_app", path: "/items/216c8005-17a4-4edb-9038-5130473c389c?offer=1" });
	});
	it("sends an account with no handle to the handle step, whatever it came for", () => {
		expect(planDestination({ profileComplete: false, alreadySells: false, intent: "sell" })).toEqual({
			action: "choose_handle",
			path: "/signup/handle",
		});
	});

	it("sends someone who came to sell to the seller chooser", () => {
		expect(planDestination({ profileComplete: true, alreadySells: false, intent: "sell" })).toEqual({
			action: "start_selling",
			path: "/sell",
		});
	});

	it("goes straight to the chosen kind when one was already picked", () => {
		expect(
			planDestination({
				profileComplete: true,
				alreadySells: false,
				intent: "sell",
				sellerKind: "boutique",
			}),
		).toEqual({ action: "start_selling", path: "/sell/boutique" });
	});

	// Selling is a capability. Sending someone who has it back through the flow
	// could only produce a 409.
	it("does not re-offer selling to an account that already sells", () => {
		expect(planDestination({ profileComplete: true, alreadySells: true, intent: "sell" })).toEqual({
			action: "enter_app",
			path: "/",
		});
	});

	it("sends a buyer into the app", () => {
		expect(planDestination({ profileComplete: true, alreadySells: false, intent: "browse" })).toEqual({
			action: "enter_app",
			path: "/",
		});
	});
});

describe("readIntent and withIntent", () => {
	it("treats anything that is not 'sell' as browsing", () => {
		expect(readIntent("sell")).toBe("sell");
		expect(readIntent("browse")).toBe("browse");
		expect(readIntent("../../etc")).toBe("browse");
		expect(readIntent(undefined)).toBe("browse");
		expect(readIntent(null)).toBe("browse");
	});

	it("carries the selling intent across a redirect and leaves browsing clean", () => {
		expect(withIntent("/signup/code", "sell")).toBe("/signup/code?next=sell");
		expect(withIntent("/signup/code", "browse")).toBe("/signup/code");
	});
});

describe("planResend", () => {
	const now = Date.parse("2026-03-14T09:00:00Z");

	it("counts down to the moment a resend is allowed", () => {
		expect(planResend("2026-03-14T09:00:45Z", now)).toEqual({ action: "wait", seconds: 45 });
	});

	it("is ready once the cooldown has passed", () => {
		expect(planResend("2026-03-14T08:59:59Z", now)).toEqual({ action: "ready" });
	});

	// A clock skewed forward would otherwise show a countdown that never ends.
	it("clamps a far-future timestamp rather than showing an endless wait", () => {
		expect(planResend("2027-01-01T00:00:00Z", now)).toEqual({ action: "wait", seconds: 300 });
	});

	it("treats an unparseable timestamp as ready rather than blocking the user", () => {
		expect(planResend("not a date", now)).toEqual({ action: "ready" });
	});
});

describe("deriveStorefrontSlug", () => {
	// These cases mirror the Go implementation's tests exactly. The two must
	// agree, or the pre-filled default fails its own form on submit.
	it.each([
		["Zohra Couture", "zohra-couture"],
		["  Zohra   Couture  ", "zohra-couture"],
		["Zohra & Co.", "zohra-co"],
		["Zohra-Couture", "zohra-couture"],
		["Zohra_Couture", "zohra-couture"],
		["THE Lawn Room", "the-lawn-room"],
		["Studio 47", "studio-47"],
		["---Zohra---", "zohra"],
		["Zohra!!! Couture???", "zohra-couture"],
		[
			"a very very very very very long boutique name that overflows",
			"a-very-very-very-very-very-long-boutique",
		],
	])("turns %j into %j", (name, expected) => {
		expect(deriveStorefrontSlug(name)).toBe(expected);
	});

	// Dropped rather than transliterated: a wrong transliteration in a permanent,
	// indexed URL is worse than a short one the seller can edit.
	it("drops Urdu script instead of guessing at a romanisation", () => {
		expect(deriveStorefrontSlug("زہرہ کوتور")).toBe("");
		expect(deriveStorefrontSlug("Zohra زہرہ Couture")).toBe("zohra-couture");
	});

	it("never emits a leading or trailing dash, even after truncation", () => {
		const slug = deriveStorefrontSlug("abcdefghij klmnopqrst uvwxyzabcd efghijklmn opqrstuvwx");
		expect(slug.startsWith("-")).toBe(false);
		expect(slug.endsWith("-")).toBe(false);
		expect(slug.length).toBeLessThanOrEqual(40);
	});
});

describe("planSellerRegistration", () => {
	const terms = { replica_policy: true, condition_disclosure: true, on_platform_dealing: true };

	// A solo seller carrying storefront fields is a 422, and absorbing it would
	// produce an account the buyer-facing code cannot classify.
	it("omits storefront fields for a solo seller even when the form carried them", () => {
		const registration = planSellerRegistration({
			kind: "solo",
			city: "lahore",
			terms,
			storefront: { name: "Sneaky Shop", slug: "sneaky-shop", bio: "hi" },
			fbrStatus: "filer",
		});

		expect(registration).toEqual({ kind: "solo", city: "lahore", terms });
		expect(registration).not.toHaveProperty("storefront");
		expect(registration).not.toHaveProperty("fbr_status");
	});

	it("sends the storefront for a boutique", () => {
		expect(
			planSellerRegistration({
				kind: "boutique",
				city: "karachi",
				terms,
				storefront: { name: " Zohra Couture ", slug: " zohra-couture ", bio: " Bridal wear " },
				fbrStatus: "filer",
			}),
		).toEqual({
			kind: "boutique",
			city: "karachi",
			terms,
			storefront: { name: "Zohra Couture", slug: "zohra-couture", bio: "Bridal wear" },
			fbr_status: "filer",
		});
	});

	// Two ways to say "no bio" is one more than the column should have to store.
	it("sends a blank bio as null rather than as an empty string", () => {
		const registration = planSellerRegistration({
			kind: "boutique",
			city: "karachi",
			terms,
			storefront: { name: "Zohra", slug: "zohra", bio: "   " },
			fbrStatus: "",
		});

		expect(registration.storefront?.bio).toBeNull();
	});

	it("omits an FBR status that is not one of the three we know", () => {
		const registration = planSellerRegistration({
			kind: "boutique",
			city: "karachi",
			terms,
			storefront: { name: "Zohra", slug: "zohra", bio: "" },
			fbrStatus: "probably",
		});

		expect(registration).not.toHaveProperty("fbr_status");
	});
});

describe("readTerms", () => {
	it("reads each acceptance independently", () => {
		const form = new FormData();
		form.set("replica_policy", "on");
		form.set("on_platform_dealing", "on");

		expect(readTerms(form)).toEqual({
			replica_policy: true,
			condition_disclosure: false,
			on_platform_dealing: true,
		});
	});

	it("treats an untouched form as three refusals, not three acceptances", () => {
		expect(readTerms(new FormData())).toEqual({
			replica_policy: false,
			condition_disclosure: false,
			on_platform_dealing: false,
		});
	});
});
