import type { InventoryMode, ListingStatus } from "@/lib/preloved/types";

export const CONDITIONS = [
	{ value: "new_with_tags", label: "New with tags" },
	{ value: "like_new", label: "Like new" },
	{ value: "good", label: "Good" },
	{ value: "fair", label: "Fair" },
] as const;

export const INVENTORY_MODES: ReadonlyArray<{ value: InventoryMode; label: string; hint: string }> = [
	{ value: "one_of_one", label: "One of one", hint: "The usual choice for a single preloved piece." },
	{ value: "tracked", label: "Multiple available", hint: "Keep stock for identical or bulk items." },
];

export const STATUS_LABELS: Record<ListingStatus, string> = {
	draft: "Draft",
	pending_moderation: "In review",
	published: "Live",
	paused: "Paused",
	reserved: "Reserved",
	sold: "Sold",
	rejected: "Needs changes",
	archived: "Archived",
};

export const ACTIONS_BY_STATUS = {
	draft: ["submit", "archive"],
	pending_moderation: [],
	published: ["pause", "mark_sold", "archive"],
	paused: ["resume", "archive"],
	reserved: ["mark_sold"],
	sold: [],
	rejected: ["submit", "archive"],
	archived: [],
} as const satisfies Record<ListingStatus, readonly string[]>;
