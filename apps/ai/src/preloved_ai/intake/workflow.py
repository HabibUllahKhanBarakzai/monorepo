"""Deterministic policies for the listing-intake workflow."""

from preloved_ai.intake.contracts import (
    ListingFieldStatus,
    ListingQuestion,
    ListingTurnResult,
    listing_value_matches_definition,
)
from preloved_ai.intake.state import ListingIntakeState, ListingIntakeUpdate

_MISSING_LISTING_TEXT_VALUES = frozenset(
    {
        "n/a",
        "na",
        "none",
        "not applicable",
        "not given",
        "not mentioned",
        "not provided",
        "not specified",
        "null",
        "unknown",
        "unspecified",
    }
)
_NEGATED_LISTING_TEXT_PREFIXES = ("no ", "not ", "without ")


def accept_safe_listing_patches(state: ListingIntakeState) -> ListingIntakeUpdate:
    """Accept allowed patches without overwriting seller-confirmed fields."""

    request = state["request"]
    definitions_by_key = {
        definition.key: definition for definition in request.field_definitions
    }
    allowed_evidence_sources = {
        request.latest_message.id,
        *(media.id for media in request.latest_message.media),
    }
    confirmed_fields = {
        field.key
        for field in request.current_fields
        if field.status == ListingFieldStatus.CONFIRMED
    }
    accepted_fields: set[str] = set()
    accepted_patches = []

    for patch in state["candidate_patches"]:
        definition = definitions_by_key.get(patch.field)
        patch_is_unsafe = (
            definition is None
            or patch.evidence.source_id not in allowed_evidence_sources
            or patch.field in confirmed_fields
            or patch.field in accepted_fields
            or not listing_value_matches_definition(definition, patch.value)
            or not _listing_value_is_filled(patch.value)
        )
        if patch_is_unsafe:
            continue

        accepted_patch = patch
        if patch.field == "price_pkr" and not patch.review_required:
            accepted_patch = patch.model_copy(update={"review_required": True})
        accepted_patches.append(accepted_patch)
        accepted_fields.add(patch.field)

    return {"accepted_patches": tuple(accepted_patches)}


def calculate_missing_listing_fields(state: ListingIntakeState) -> ListingIntakeUpdate:
    """Calculate required fields that remain empty after accepted patches."""

    request = state["request"]
    filled_fields = {
        field.key
        for field in request.current_fields
        if _listing_value_is_filled(field.value)
    }
    filled_fields.update(
        patch.field
        for patch in state["accepted_patches"]
        if _listing_value_is_filled(patch.value)
    )
    missing_fields = tuple(
        definition.key
        for definition in request.field_definitions
        if definition.required and definition.key not in filled_fields
    )
    return {"missing_fields": missing_fields}


def select_next_listing_question(state: ListingIntakeState) -> ListingIntakeUpdate:
    """Select the first configured question for a missing required field."""

    if not state["missing_fields"]:
        return {"next_question": None}

    next_field = state["missing_fields"][0]
    definition = next(
        definition
        for definition in state["request"].field_definitions
        if definition.key == next_field
    )
    return {
        "next_question": ListingQuestion(
            field=definition.key,
            text=definition.question,
        )
    }


def build_listing_turn_result(state: ListingIntakeState) -> ListingIntakeUpdate:
    """Build the structured result returned by the listing-intake graph."""

    return {
        "result": ListingTurnResult(
            patches=state["accepted_patches"],
            next_question=state["next_question"],
            ready_for_review=not state["missing_fields"],
        )
    }


def _listing_value_is_filled(value: object) -> bool:
    if value is None:
        return False
    if isinstance(value, str):
        normalized_value = " ".join(value.casefold().split()).strip(" .-_")
        return (
            bool(normalized_value)
            and normalized_value not in _MISSING_LISTING_TEXT_VALUES
            and not normalized_value.startswith(_NEGATED_LISTING_TEXT_PREFIXES)
        )
    if isinstance(value, list):
        return any(_listing_value_is_filled(item) for item in value)
    if isinstance(value, dict):
        return bool(value)
    return True
