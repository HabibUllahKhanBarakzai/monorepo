"""Behavior tests for the complete model-free listing graph."""

import asyncio
from dataclasses import dataclass
from uuid import UUID, uuid4

from langchain_core.runnables import RunnableConfig
from langgraph.checkpoint.memory import InMemorySaver

from preloved_ai.intake.contracts import (
    ListingFieldDefinition,
    ListingFieldPatch,
    ListingFieldState,
    ListingFieldStatus,
    ListingFieldValueType,
    ListingMessage,
    ListingTurnRequest,
    PatchConfidence,
    PatchEvidence,
    PatchEvidenceKind,
)
from preloved_ai.intake.graph import build_listing_intake_graph
from preloved_ai.intake.state import ListingInputMode


@dataclass(frozen=True)
class FixedListingFieldExtractor:
    patches: tuple[ListingFieldPatch, ...]

    async def extract_listing_fields(
        self,
        request: ListingTurnRequest,
    ) -> tuple[ListingFieldPatch, ...]:
        del request
        return self.patches


def test_graph_protects_confirmed_fields_and_prepares_a_complete_result() -> None:
    # given
    session_id = uuid4()
    message_id = uuid4()
    extractor = FixedListingFieldExtractor(
        patches=(
            _patch("category_id", "invented-category", message_id),
            _patch("price_pkr", 12_500, message_id, review_required=False),
            _patch("unknown_field", "ignored", message_id),
        )
    )
    graph = build_listing_intake_graph(extractor, checkpointer=InMemorySaver())
    request = ListingTurnRequest(
        session_id=session_id,
        turn_seq=1,
        latest_message=ListingMessage(id=message_id, text="Maria B suit for 12,500"),
        field_definitions=(
            ListingFieldDefinition(
                key="category_id",
                question="Which category best fits your item?",
                value_type=ListingFieldValueType.TEXT,
                required=True,
            ),
            ListingFieldDefinition(
                key="price_pkr",
                question="What price would you like?",
                value_type=ListingFieldValueType.POSITIVE_INTEGER,
                required=True,
            ),
        ),
        current_fields=(
            ListingFieldState(
                key="category_id",
                value="formal-wear-id",
                status=ListingFieldStatus.CONFIRMED,
            ),
        ),
    )
    config: RunnableConfig = {"configurable": {"thread_id": str(session_id)}}

    # when
    output = asyncio.run(graph.ainvoke({"request": request}, config))
    checkpoint = asyncio.run(graph.aget_state(config))

    # then
    result = output["result"]
    assert tuple(output) == ("result",)
    assert checkpoint.values["input_mode"] == ListingInputMode.TEXT
    assert tuple(patch.field for patch in result.patches) == ("price_pkr",)
    assert result.patches[0].review_required is True
    assert result.next_question is None
    assert result.ready_for_review is True


def test_graph_asks_one_question_for_the_first_missing_required_field() -> None:
    # given
    extractor = FixedListingFieldExtractor(patches=())
    graph = build_listing_intake_graph(extractor)
    request = ListingTurnRequest(
        session_id=uuid4(),
        turn_seq=1,
        latest_message=ListingMessage(id=uuid4(), text="A red suit"),
        field_definitions=(
            ListingFieldDefinition(
                key="condition",
                question="What condition is the item in?",
                value_type=ListingFieldValueType.TEXT,
                required=True,
            ),
            ListingFieldDefinition(
                key="city",
                question="Which city will you ship from?",
                value_type=ListingFieldValueType.TEXT,
                required=True,
            ),
        ),
    )

    # when
    output = asyncio.run(graph.ainvoke({"request": request}))

    # then
    result = output["result"]
    assert tuple(output) == ("result",)
    assert result.patches == ()
    assert result.next_question is not None
    assert result.next_question.field == "condition"
    assert result.next_question.text == "What condition is the item in?"
    assert result.ready_for_review is False


def test_graph_rejects_model_placeholders_and_asks_for_the_missing_field() -> None:
    # given
    message_id = uuid4()
    extractor = FixedListingFieldExtractor(
        patches=(
            _patch("color", "red", message_id),
            _patch("brand", "not specified", message_id),
            _patch("city", 0, message_id),
        )
    )
    graph = build_listing_intake_graph(extractor)
    request = ListingTurnRequest(
        session_id=uuid4(),
        turn_seq=1,
        latest_message=ListingMessage(
            id=message_id,
            text="I want to sell my red suit.",
        ),
        field_definitions=(
            ListingFieldDefinition(
                key="color",
                question="What color is it?",
                value_type=ListingFieldValueType.TEXT,
                required=True,
            ),
            ListingFieldDefinition(
                key="brand",
                question="What brand is the suit?",
                value_type=ListingFieldValueType.TEXT,
                required=True,
            ),
            ListingFieldDefinition(
                key="city",
                question="Which city will you ship from?",
                value_type=ListingFieldValueType.TEXT,
                required=True,
            ),
        ),
    )

    # when
    output = asyncio.run(graph.ainvoke({"request": request}))

    # then
    result = output["result"]
    assert tuple(patch.field for patch in result.patches) == ("color",)
    assert result.next_question is not None
    assert result.next_question.field == "brand"
    assert result.next_question.text == "What brand is the suit?"
    assert result.ready_for_review is False


def test_graph_rejects_non_positive_pkr_price_and_negated_values() -> None:
    # given
    message_id = uuid4()
    extractor = FixedListingFieldExtractor(
        patches=(
            _patch("item_type", "handbag", message_id),
            _patch("brand", "not Gucci", message_id),
            _patch("price_pkr", 0, message_id),
        )
    )
    graph = build_listing_intake_graph(extractor)
    request = ListingTurnRequest(
        session_id=uuid4(),
        turn_seq=1,
        latest_message=ListingMessage(
            id=message_id,
            text="The brand is not Gucci. It is a handbag without a stated price.",
        ),
        field_definitions=(
            ListingFieldDefinition(
                key="item_type",
                question="What type of item is it?",
                value_type=ListingFieldValueType.TEXT,
                required=True,
            ),
            ListingFieldDefinition(
                key="brand",
                question="What brand is it?",
                value_type=ListingFieldValueType.TEXT,
                required=True,
            ),
            ListingFieldDefinition(
                key="price_pkr",
                question="What price would you like in PKR?",
                value_type=ListingFieldValueType.POSITIVE_INTEGER,
                required=True,
            ),
        ),
    )

    # when
    output = asyncio.run(graph.ainvoke({"request": request}))

    # then
    result = output["result"]
    assert tuple(patch.field for patch in result.patches) == ("item_type",)
    assert result.next_question is not None
    assert result.next_question.field == "brand"
    assert result.next_question.text == "What brand is it?"
    assert result.ready_for_review is False


def _patch(
    field: str,
    value: str | int,
    source_id: UUID,
    *,
    review_required: bool = True,
) -> ListingFieldPatch:
    return ListingFieldPatch(
        field=field,
        value=value,
        evidence=PatchEvidence(
            kind=PatchEvidenceKind.EXPLICIT_TEXT,
            source_id=source_id,
        ),
        confidence=PatchConfidence.HIGH,
        review_required=review_required,
    )
