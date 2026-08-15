"""Behavior tests for listing-intake contracts."""

from uuid import uuid4

import pytest
from pydantic import ValidationError

from preloved_ai.intake.contracts import ListingTurnRequest


def test_listing_turn_accepts_trimmed_seller_text() -> None:
    # when
    turn = ListingTurnRequest.model_validate(
        {
            "session_id": str(uuid4()),
            "turn_seq": 1,
            "latest_message": {
                "id": str(uuid4()),
                "text": "  Maria B three-piece suit  ",
                "media": [],
            },
        }
    )

    # then
    assert turn.latest_message.text == "Maria B three-piece suit"
    assert turn.latest_message.media == ()


def test_listing_turn_accepts_a_photo_only_message() -> None:
    # given
    media_id = uuid4()

    # when
    turn = ListingTurnRequest.model_validate(
        {
            "session_id": str(uuid4()),
            "turn_seq": 2,
            "latest_message": {
                "id": str(uuid4()),
                "media": [
                    {
                        "id": str(media_id),
                        "url": "https://media.example/listing.jpg",
                    }
                ],
            },
        }
    )

    # then
    assert turn.latest_message.text is None
    assert tuple(media.id for media in turn.latest_message.media) == (media_id,)


@pytest.mark.parametrize(
    "latest_message",
    (
        {"id": str(uuid4())},
        {"id": str(uuid4()), "text": "   ", "media": []},
    ),
)
def test_listing_turn_rejects_a_message_without_content(
    latest_message: dict[str, object],
) -> None:
    # when / then
    with pytest.raises(ValidationError, match="requires text or media"):
        ListingTurnRequest.model_validate(
            {
                "session_id": str(uuid4()),
                "turn_seq": 1,
                "latest_message": latest_message,
            }
        )


def test_listing_turn_rejects_an_out_of_order_sequence_number() -> None:
    # when / then
    with pytest.raises(ValidationError):
        ListingTurnRequest.model_validate(
            {
                "session_id": str(uuid4()),
                "turn_seq": 0,
                "latest_message": {
                    "id": str(uuid4()),
                    "text": "A valid listing message",
                },
            }
        )


def test_listing_turn_rejects_current_values_that_do_not_match_the_field_type() -> None:
    # when / then
    with pytest.raises(ValidationError, match="must match their field definitions"):
        ListingTurnRequest.model_validate(
            {
                "session_id": str(uuid4()),
                "turn_seq": 1,
                "latest_message": {
                    "id": str(uuid4()),
                    "text": "The listing has no price yet.",
                },
                "field_definitions": [
                    {
                        "key": "price_pkr",
                        "question": "What price would you like in PKR?",
                        "value_type": "positive_integer",
                        "required": True,
                    }
                ],
                "current_fields": [
                    {
                        "key": "price_pkr",
                        "value": 0,
                        "status": "proposed",
                    }
                ],
            }
        )
