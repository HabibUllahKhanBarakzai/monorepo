"use client";

import { useEffect, useRef, useState, useTransition } from "react";
import {
	planListingConversation,
	READY_FOR_REVIEW_MESSAGE,
	type ListingConversationMessage,
} from "@/lib/listing/intake";
import type { ListingIntakeFields, ListingIntakeTurn } from "@/lib/preloved/types";
import { Button } from "@/ui/button";
import { Callout } from "@/ui/callout";
import { Spinner } from "@/ui/spinner";
import { processListingIntake, resumeListingIntake, type ListingIntakeActionInput } from "../intake-actions";

interface PendingAttempt {
	readonly turnSeq: number;
	readonly messageId: string;
	readonly text: string;
}

type ListingProgress = Pick<ListingIntakeTurn, "fields" | "next_question" | "ready_for_review" | "degraded">;

const AI_WAIT_STAGES = [
	{ afterSeconds: 0, label: "Reading your details" },
	{ afterSeconds: 6, label: "Organising your listing" },
	{ afterSeconds: 15, label: "Still working — your draft is on the way" },
] as const;

export function ListingAssistant({
	categoryId,
	photoCount,
	uploading,
	photoError,
	onAddPhotos,
	onFields,
	onReview,
}: {
	readonly categoryId: string;
	readonly photoCount: number;
	readonly uploading: number;
	readonly photoError?: string;
	readonly onAddPhotos: (files: FileList | null) => void;
	readonly onFields: (fields: ListingIntakeFields) => void;
	readonly onReview: () => void;
}) {
	const [sessionId, setSessionId] = useState<string>();
	const [nextTurnSeq, setNextTurnSeq] = useState(1);
	const [message, setMessage] = useState("");
	const [turn, setTurn] = useState<ListingProgress>();
	const [messages, setMessages] = useState<readonly ListingConversationMessage[]>([]);
	const [activeAttempt, setActiveAttempt] = useState<PendingAttempt>();
	const [failedAttempt, setFailedAttempt] = useState<PendingAttempt>();
	const [error, setError] = useState<string>();
	const [pendingSeconds, setPendingSeconds] = useState(0);
	const [pending, startTransition] = useTransition();
	const onFieldsRef = useRef(onFields);
	const pendingAnchorRef = useRef<HTMLDivElement>(null);
	const completion = turn?.ready_for_review
		? 100
		: Math.min(88, Math.max(12, Object.keys(turn?.fields ?? {}).length * 12));

	useEffect(() => {
		onFieldsRef.current = onFields;
	}, [onFields]);

	useEffect(() => {
		if (!pending) return;
		const timer = window.setInterval(() => setPendingSeconds((seconds) => seconds + 1), 1_000);
		return () => window.clearInterval(timer);
	}, [pending]);

	useEffect(() => {
		if (!pending) return;
		pendingAnchorRef.current?.scrollIntoView({ behavior: "smooth", block: "nearest" });
	}, [pending]);

	useEffect(() => {
		const url = new URL(window.location.href);
		const storedSessionId = url.searchParams.get("intake");
		if (!storedSessionId) return;
		startTransition(async () => {
			const result = await resumeListingIntake(storedSessionId);
			if (!result.ok || result.session.category_id !== categoryId) {
				forgetSessionInURL();
				return;
			}
			const session = result.session;
			setSessionId(session.id);
			setNextTurnSeq(session.next_turn_seq);
			setTurn({
				fields: session.fields,
				next_question: session.next_question,
				ready_for_review: session.status === "ready",
				degraded: false,
			});
			setMessages(planListingConversation(session.history));
			onFieldsRef.current(session.fields);
		});
	}, [categoryId]);

	function send(messageOverride?: string) {
		const text = (messageOverride ?? message).trim();
		if (!failedAttempt && !text) {
			setError("Tell us about the item first.");
			return;
		}
		const attempt =
			failedAttempt ??
			({
				turnSeq: nextTurnSeq,
				messageId: crypto.randomUUID(),
				text,
			} satisfies PendingAttempt);
		setError(undefined);
		setPendingSeconds(0);
		setActiveAttempt(attempt);
		startTransition(async () => {
			const input: ListingIntakeActionInput = {
				categoryId,
				...(sessionId ? { sessionId } : {}),
				turnSeq: attempt.turnSeq,
				messageId: attempt.messageId,
				text: attempt.text,
				// Photos belong to the listing draft. The intake model only needs the
				// seller's words, so uploading photos never starts image analysis.
				mediaIds: [],
				confirmFields: [],
			};
			const result = await processListingIntake(input);
			if (!result.ok) {
				if (result.sessionId) {
					setSessionId(result.sessionId);
					rememberSessionInURL(result.sessionId);
				}
				setActiveAttempt(undefined);
				setPendingSeconds(0);
				setFailedAttempt(attempt);
				setError(result.message);
				return;
			}
			setSessionId(result.sessionId);
			rememberSessionInURL(result.sessionId);
			setTurn(result.turn);
			setNextTurnSeq(result.turn.next_turn_seq);
			onFields(result.turn.fields);
			if (result.turn.degraded) {
				setActiveAttempt(undefined);
				setPendingSeconds(0);
				setFailedAttempt(attempt);
				setError("AI assistance is temporarily unavailable. Retry this message or use Manual entry.");
				return;
			}

			const reply =
				result.turn.next_question?.text ??
				(result.turn.ready_for_review
					? READY_FOR_REVIEW_MESSAGE
					: "I have updated the draft. Add anything else you want buyers to know.");
			setMessages((current) => [
				...current,
				...(attempt.text ? [{ id: attempt.messageId, author: "seller" as const, text: attempt.text }] : []),
				{ id: `reply-${attempt.messageId}`, author: "assistant", text: reply },
			]);
			setFailedAttempt(undefined);
			setActiveAttempt(undefined);
			setPendingSeconds(0);
			setMessage("");
		});
	}

	function changeMessage(value: string) {
		setMessage(value);
		if (!failedAttempt || value === failedAttempt.text) return;

		// A failed turn may only be retried with the same payload. Editing it starts a
		// fresh intake session so the API never receives a conflicting turn replay.
		setSessionId(undefined);
		setNextTurnSeq(1);
		setTurn(undefined);
		setMessages([]);
		forgetSessionInURL();
		setActiveAttempt(undefined);
		setPendingSeconds(0);
		setFailedAttempt(undefined);
		setError(undefined);
	}

	return (
		<section className="bg-canvas flex min-h-[calc(100dvh-7.5rem)] flex-col">
			<header className="border-line bg-canvas/95 border-b px-5 py-4 backdrop-blur lg:px-8">
				<div className="flex items-center gap-3">
					<AssistantMark />
					<span>
						<strong className="text-ink block text-sm font-semibold">Listing assistant</strong>
						<small className="text-ink-subtle block text-[0.75rem]">
							Describe it naturally. You stay in control.
						</small>
					</span>
				</div>
				<div className="mt-4 flex items-center gap-3 text-[0.6875rem]">
					<span className="text-ink-subtle w-20 tabular-nums">{completion}% complete</span>
					<div className="bg-raised h-1 flex-1 overflow-hidden rounded-full">
						<div
							className="bg-accent h-full rounded-full transition-[width]"
							style={{ width: `${completion}%` }}
						/>
					</div>
					<span className={turn?.ready_for_review ? "text-positive" : "text-ink-subtle"}>
						{turn?.ready_for_review ? "Ready" : "In progress"}
					</span>
				</div>
			</header>

			<div className="mx-auto flex w-full max-w-3xl flex-1 flex-col justify-end gap-4 px-5 py-8 lg:px-8">
				<Message author="assistant">
					<strong className="text-ink">Let&apos;s create your listing.</strong>
					<span className="mt-1 block">
						Describe the item naturally—include whatever you know about the brand, size, condition, price, and
						location. You can add photos too.
					</span>
				</Message>
				{messages.map((item) => (
					<Message key={item.id} author={item.author}>
						{item.text}
					</Message>
				))}
				{activeAttempt?.text ? <Message author="seller">{activeAttempt.text}</Message> : null}
				{pending ? (
					<div ref={pendingAnchorRef}>
						<AssistantThinking elapsedSeconds={pendingSeconds} resuming={!activeAttempt} />
					</div>
				) : null}
				{turn && Object.keys(turn.fields).length > 0 ? (
					<div className="ml-11 grid gap-2 sm:grid-cols-2">
						{Object.entries(turn.fields).map(([field, fieldState]) => {
							const skipped = fieldState.skipped;
							return (
								<div key={field} className="border-line bg-surface rounded-control border px-3 py-2 text-xs">
									<span className="text-ink block font-medium capitalize">{field.replaceAll("_", " ")}</span>
									<span className="text-ink-subtle block truncate">
										{skipped ? "Not specified" : displayValue(fieldState.value)}
									</span>
								</div>
							);
						})}
					</div>
				) : null}
				{turn?.ready_for_review ? (
					<div className="ml-11">
						<Button type="button" variant="secondary" onClick={onReview}>
							Review details and photos
						</Button>
					</div>
				) : null}
				{messages.length === 0 ? (
					<div className="ml-11 flex flex-wrap gap-2">
						<button
							type="button"
							onClick={() =>
								setMessage("Maria B stitched three-piece suit, worn twice, no damage, PKR 12,500 in Lahore.")
							}
							className="border-line bg-surface hover:border-accent rounded-pill border px-3 py-1.5 text-[0.75rem] transition-colors"
						>
							Use example description
						</button>
						<label className="border-line bg-surface hover:border-accent rounded-pill cursor-pointer border px-3 py-1.5 text-[0.75rem] transition-colors">
							Add listing photos
							<input
								type="file"
								accept="image/jpeg,image/png,image/webp"
								multiple
								className="sr-only"
								onChange={(event) => onAddPhotos(event.target.files)}
							/>
						</label>
					</div>
				) : null}
				{photoError ? <Callout tone="critical">{photoError}</Callout> : null}
				{error ? <Callout tone={turn?.degraded ? "caution" : "critical"}>{error}</Callout> : null}
				{turn?.next_question && !turn.ready_for_review ? (
					<button
						type="button"
						disabled={pending}
						onClick={() => send("I don't know")}
						className="text-ink-subtle hover:text-ink focus-visible:ring-accent rounded-control ml-11 self-start px-2 py-1 text-xs underline underline-offset-4 focus-visible:ring-2 focus-visible:outline-none disabled:opacity-50"
					>
						I don&apos;t know — skip this
					</button>
				) : null}
			</div>

			<div className="border-line bg-canvas/95 sticky bottom-0 border-t px-5 py-4 backdrop-blur lg:px-8">
				<div className="border-line bg-surface rounded-card shadow-raised mx-auto flex max-w-3xl items-end gap-2 border p-2">
					<label
						className="text-ink-muted hover:bg-raised rounded-control grid size-10 shrink-0 cursor-pointer place-items-center transition-colors"
						aria-label="Add photos"
					>
						<CameraIcon />
						<input
							type="file"
							accept="image/jpeg,image/png,image/webp"
							multiple
							disabled={uploading > 0}
							className="sr-only"
							onChange={(event) => onAddPhotos(event.target.files)}
						/>
					</label>
					<textarea
						id="listing-assistant-message"
						value={message}
						onChange={(event) => changeMessage(event.target.value)}
						onKeyDown={(event) => {
							if (event.key === "Enter" && !event.shiftKey) {
								event.preventDefault();
								send();
							}
						}}
						rows={1}
						maxLength={4000}
						disabled={pending}
						placeholder={
							pending
								? "AI is working…"
								: turn?.ready_for_review
									? "Ask to change anything…"
									: "Describe your item…"
						}
						className="text-ink placeholder:text-ink-subtle max-h-36 min-h-10 flex-1 resize-none bg-transparent px-2 py-2.5 text-sm outline-none disabled:cursor-wait disabled:opacity-60"
					/>
					<Button
						type="button"
						size="sm"
						onClick={() => send()}
						disabled={pending || uploading > 0 || !categoryId}
					>
						{pending ? <Spinner label="Reading listing details" /> : failedAttempt ? "Retry" : "Send"}
					</Button>
				</div>
				<p className="text-ink-subtle mx-auto mt-2 max-w-3xl text-center text-[0.6875rem]">
					{uploading
						? `Uploading ${uploading} photo${uploading === 1 ? "" : "s"}…`
						: photoCount
							? `${photoCount}/8 photos included · AI can make mistakes. Review every detail.`
							: "AI can make mistakes. You will review every detail before the draft is created."}
				</p>
			</div>
		</section>
	);
}

function Message({
	author,
	children,
}: {
	readonly author: ListingConversationMessage["author"];
	readonly children: React.ReactNode;
}) {
	return (
		<div className={`flex items-start gap-3 ${author === "seller" ? "justify-end" : ""}`}>
			{author === "assistant" ? <AssistantMark /> : null}
			<div
				className={
					author === "seller"
						? "bg-accent text-accent-ink rounded-card max-w-[80%] rounded-tr-sm px-4 py-3 text-sm"
						: "border-line bg-surface text-ink-muted rounded-card shadow-raised max-w-[82%] rounded-tl-sm border px-4 py-3 text-sm"
				}
			>
				{children}
			</div>
		</div>
	);
}

function AssistantThinking({
	elapsedSeconds,
	resuming,
}: {
	readonly elapsedSeconds: number;
	readonly resuming: boolean;
}) {
	const stage = aiWaitStage(elapsedSeconds);
	const label = resuming ? "Loading your conversation" : stage.label;
	const detail = resuming ? "Restoring your saved answers" : "Creating a clean draft from your answers";

	return (
		<div className="flex items-start gap-3" role="status" aria-live="polite" aria-busy="true">
			<AssistantMark />
			<div className="border-accent-line bg-surface rounded-card shadow-raised w-full max-w-sm rounded-tl-sm border px-4 py-3">
				<div className="flex items-center justify-between gap-4">
					<div>
						<strong className="text-ink block text-sm font-medium">{label}</strong>
						<span className="text-ink-subtle mt-0.5 block text-xs">{detail}</span>
					</div>
					<div className="flex shrink-0 items-center gap-1" aria-hidden="true">
						{[0, 1, 2].map((dot) => (
							<span
								key={dot}
								className="bg-accent size-1.5 animate-bounce rounded-full motion-reduce:animate-pulse"
								style={{ animationDelay: `${dot * 140}ms` }}
							/>
						))}
					</div>
				</div>
				<div className="bg-raised mt-3 h-1 overflow-hidden rounded-full" aria-hidden="true">
					<div className="bg-accent h-full w-2/3 animate-pulse rounded-full motion-reduce:animate-none" />
				</div>
				{elapsedSeconds > 0 ? (
					<p className="text-ink-subtle mt-2 text-[0.6875rem] tabular-nums" aria-hidden="true">
						{elapsedSeconds}s elapsed
					</p>
				) : null}
			</div>
		</div>
	);
}

function aiWaitStage(elapsedSeconds: number): (typeof AI_WAIT_STAGES)[number] {
	let stage: (typeof AI_WAIT_STAGES)[number] = AI_WAIT_STAGES[0];
	for (const candidate of AI_WAIT_STAGES) {
		if (elapsedSeconds >= candidate.afterSeconds) stage = candidate;
	}
	return stage;
}

function AssistantMark() {
	return (
		<span
			className="border-accent-line bg-accent-quiet text-accent rounded-control grid size-8 shrink-0 place-items-center border"
			aria-hidden="true"
		>
			<svg viewBox="0 0 24 24" className="size-4 fill-none stroke-current stroke-[1.8]">
				<path d="m12 3-1.2 3.8L7 8l3.8 1.2L12 13l1.2-3.8L17 8l-3.8-1.2zM5 14l-.8 2.2L2 17l2.2.8L5 20l.8-2.2L8 17l-2.2-.8z" />
			</svg>
		</span>
	);
}

function CameraIcon() {
	return (
		<svg viewBox="0 0 24 24" className="size-5 fill-none stroke-current stroke-[1.8]" aria-hidden="true">
			<path d="M4 7h3l2-3h6l2 3h3a2 2 0 0 1 2 2v10H2V9a2 2 0 0 1 2-2Z" />
			<circle cx="12" cy="13" r="4" />
		</svg>
	);
}

function displayValue(value: unknown): string {
	if (Array.isArray(value)) return value.join(", ");
	if (typeof value === "string" || typeof value === "number" || typeof value === "boolean") {
		return String(value);
	}
	return "";
}

function rememberSessionInURL(sessionId: string) {
	const url = new URL(window.location.href);
	url.searchParams.set("intake", sessionId);
	window.history.replaceState(window.history.state, "", url);
}

function forgetSessionInURL() {
	const url = new URL(window.location.href);
	url.searchParams.delete("intake");
	window.history.replaceState(window.history.state, "", url);
}
