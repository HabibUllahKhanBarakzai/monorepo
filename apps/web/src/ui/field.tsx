import type { ComponentProps, ReactNode } from "react";
import { cn } from "@/lib/cn";

/**
 * The one input shell.
 *
 * It owns the label association, the hint, and the problem message, because
 * those three are what get forgotten when a form is assembled by hand — and a
 * validation message that is not wired to `aria-describedby` is a message a
 * screen reader user never hears.
 */

export interface FieldProps {
	readonly id: string;
	readonly label: string;
	readonly hint?: ReactNode;
	/** The API's message for this field, if it rejected one. */
	readonly problem?: string;
	/** Rendered at the right of the label row — a counter, a status, a link. */
	readonly aside?: ReactNode;
	readonly children: ReactNode;
	readonly className?: string;
}

export function Field({ id, label, hint, problem, aside, children, className }: FieldProps) {
	return (
		<div className={cn("space-y-1.5", className)}>
			<div className="flex items-baseline justify-between gap-3">
				<label htmlFor={id} className="text-ink text-[0.8125rem] font-medium">
					{label}
				</label>
				{aside}
			</div>

			{children}

			{problem ? (
				<p id={`${id}-problem`} role="alert" className="text-critical text-[0.8125rem]">
					{problem}
				</p>
			) : hint ? (
				<p id={`${id}-hint`} className="text-ink-subtle text-[0.8125rem]">
					{hint}
				</p>
			) : null}
		</div>
	);
}

export const inputClassName = cn(
	"w-full rounded-control border bg-sunken px-3 text-ink",
	"placeholder:text-ink-subtle",
	"transition-[border-color,box-shadow,background-color] duration-[var(--tempo-instant)] ease-[var(--ease-out)]",
	"focus:outline-none focus:border-accent focus:bg-surface focus:ring-4 focus:ring-accent-quiet",
	"disabled:cursor-not-allowed disabled:opacity-60",
);

export interface TextInputProps extends ComponentProps<"input"> {
	/** Renders the invalid border and wires `aria-invalid` in one place. */
	readonly invalid?: boolean;
	/** Fixed text inside the field, before the caret — a dial code, a URL prefix. */
	readonly prefix?: string;
}

export function TextInput({ className, invalid, prefix, ...props }: TextInputProps) {
	const input = (
		<input
			aria-invalid={invalid || undefined}
			aria-describedby={invalid ? `${props.id}-problem` : `${props.id}-hint`}
			className={cn(
				inputClassName,
				"h-11 text-[0.9375rem]",
				invalid ? "border-critical focus:border-critical focus:ring-critical-quiet" : "border-line",
				prefix && "rounded-l-none border-l-0 pl-0",
				className,
			)}
			{...props}
		/>
	);

	if (!prefix) return input;

	// The prefix is a sibling rather than a background image so it stays
	// selectable-around and does not drift when the field font falls back.
	return (
		<div className="flex">
			<span
				aria-hidden="true"
				className={cn(
					"rounded-l-control bg-sunken inline-flex h-11 items-center border border-r-0 px-3 select-none",
					"text-ink-subtle text-[0.9375rem]",
					invalid ? "border-critical" : "border-line",
				)}
			>
				{prefix}
			</span>
			{input}
		</div>
	);
}
