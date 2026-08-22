export function formatPaisa(paisa: number): string {
	return `PKR ${Math.round(paisa / 100).toLocaleString("en-PK")}`;
}

export function formatDateTime(value: string): string {
	return new Intl.DateTimeFormat("en-PK", { dateStyle: "medium", timeStyle: "short" }).format(
		new Date(value),
	);
}

export function humanize(value: string): string {
	return value.replaceAll("_", " ").replace(/^./, (letter) => letter.toUpperCase());
}
