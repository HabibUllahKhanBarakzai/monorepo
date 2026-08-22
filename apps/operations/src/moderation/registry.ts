export const CONDITION_LABELS = {
	new_with_tags: "New with tags",
	like_new: "Like new",
	good: "Good",
	fair: "Fair",
} as const satisfies Record<string, string>;

export function conditionLabel(value: string): string {
	return CONDITION_LABELS[value as keyof typeof CONDITION_LABELS] ?? value;
}
