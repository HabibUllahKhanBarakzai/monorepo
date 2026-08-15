"""Deterministic routing rules for listing-intake turns."""

from preloved_ai.intake.state import (
    ListingInputMode,
    ListingIntakeState,
    ListingIntakeUpdate,
)


def classify_listing_input(state: ListingIntakeState) -> ListingIntakeUpdate:
    """Classify whether extraction requires text, media, or both."""

    message = state["request"].latest_message
    has_text = message.text is not None
    has_media = bool(message.media)

    if has_text and has_media:
        return {"input_mode": ListingInputMode.TEXT_AND_MEDIA}
    if has_media:
        return {"input_mode": ListingInputMode.MEDIA}
    return {"input_mode": ListingInputMode.TEXT}
