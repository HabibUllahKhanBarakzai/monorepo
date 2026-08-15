"""Behavior tests for listing-intake routing."""

from uuid import uuid4

import pytest
from langgraph.graph import END, START, StateGraph

from preloved_ai.intake.contracts import ListingMedia, ListingMessage, ListingTurnRequest
from preloved_ai.intake.routing import classify_listing_input
from preloved_ai.intake.state import ListingInputMode, ListingIntakeState


@pytest.mark.parametrize(
    ("text", "media", "expected_mode"),
    (
        ("Maria B three-piece suit", (), ListingInputMode.TEXT),
        (
            None,
            (ListingMedia(id=uuid4(), url="https://media.example/item.jpg"),),
            ListingInputMode.MEDIA,
        ),
        (
            "Maria B three-piece suit",
            (ListingMedia(id=uuid4(), url="https://media.example/item.jpg"),),
            ListingInputMode.TEXT_AND_MEDIA,
        ),
    ),
)
def test_listing_input_is_classified_by_available_content(
    text: str | None,
    media: tuple[ListingMedia, ...],
    expected_mode: ListingInputMode,
) -> None:
    # given
    state: ListingIntakeState = {
        "request": ListingTurnRequest(
            session_id=uuid4(),
            turn_seq=1,
            latest_message=ListingMessage(
                id=uuid4(),
                text=text,
                media=media,
            ),
        )
    }

    # when
    update = classify_listing_input(state)

    # then
    assert update == {"input_mode": expected_mode}


def test_langgraph_applies_the_listing_input_classification() -> None:
    # given
    request = ListingTurnRequest(
        session_id=uuid4(),
        turn_seq=1,
        latest_message=ListingMessage(
            id=uuid4(),
            text="Maria B three-piece suit",
        ),
    )
    builder = StateGraph(ListingIntakeState)
    builder.add_node("classify_listing_input", classify_listing_input)
    builder.add_edge(START, "classify_listing_input")
    builder.add_edge("classify_listing_input", END)
    graph = builder.compile()

    # when
    result = graph.invoke({"request": request})

    # then
    assert result["input_mode"] == ListingInputMode.TEXT
