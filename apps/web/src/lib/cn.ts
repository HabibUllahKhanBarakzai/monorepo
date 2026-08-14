import { clsx, type ClassValue } from "clsx";
import { twMerge } from "tailwind-merge";

/**
 * Merge class names so the last one actually wins.
 *
 * Plain string concatenation leaves `px-4 px-6` in the DOM and the outcome is
 * decided by stylesheet order rather than by the caller's intent.
 */
export function cn(...inputs: ClassValue[]): string {
	return twMerge(clsx(inputs));
}
