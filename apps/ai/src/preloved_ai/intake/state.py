"""LangGraph state carried through the listing-intake workflow."""

from enum import StrEnum
from typing import NotRequired, TypedDict

from preloved_ai.intake.contracts import (
    ListingFieldPatch,
    ListingQuestion,
    ListingTurnRequest,
    ListingTurnResult,
)


class ListingInputMode(StrEnum):
    """Identify which extraction path a seller turn requires."""

    TEXT = "text"
    MEDIA = "media"
    TEXT_AND_MEDIA = "text_and_media"


class ListingIntakeInput(TypedDict):
    """Accept one validated seller turn as the graph's public input."""

    request: ListingTurnRequest


class ListingIntakeOutput(TypedDict):
    """Expose only the completed listing-turn result to graph callers."""

    result: ListingTurnResult


class ListingIntakeState(TypedDict):
    """Carry one validated seller turn through the listing-intake graph."""

    request: ListingTurnRequest
    input_mode: NotRequired[ListingInputMode]
    candidate_patches: NotRequired[tuple[ListingFieldPatch, ...]]
    accepted_patches: NotRequired[tuple[ListingFieldPatch, ...]]
    missing_fields: NotRequired[tuple[str, ...]]
    next_question: NotRequired[ListingQuestion | None]
    result: NotRequired[ListingTurnResult]


class ListingIntakeUpdate(TypedDict, total=False):
    """Describe fields that a listing-intake node may add to graph state."""

    input_mode: ListingInputMode
    candidate_patches: tuple[ListingFieldPatch, ...]
    accepted_patches: tuple[ListingFieldPatch, ...]
    missing_fields: tuple[str, ...]
    next_question: ListingQuestion | None
    result: ListingTurnResult
