"""Behavior tests for the Alibaba Qwen listing extractor."""

import asyncio
import json
from uuid import uuid4

import httpx
import pytest

from preloved_ai.intake.contracts import (
    ListingFieldDefinition,
    ListingFieldValueType,
    ListingMedia,
    ListingMessage,
    ListingTurnRequest,
    PatchEvidenceKind,
)
from preloved_ai.intake.problems import ListingExtractionError
from preloved_ai.intake.qwen import QwenListingFieldExtractor


def test_qwen_extracts_evidence_backed_fields_from_text_and_images() -> None:
    # given
    message_id = uuid4()
    media_id = uuid4()
    captured_request: dict[str, object] = {}

    def respond(request: httpx.Request) -> httpx.Response:
        captured_request.update(json.loads(request.content))
        model_output = {
            "patches": [
                {
                    "field": "color",
                    "value": "red",
                    "evidence_kind": "image_observation",
                    "evidence_source_position": 1,
                    "evidence_excerpt": None,
                    "confidence": "high",
                },
                {
                    "field": "price_pkr",
                    "value": 12500,
                    "evidence_kind": "explicit_text",
                    "evidence_source_position": 0,
                    "evidence_excerpt": "12,500",
                    "confidence": "high",
                },
            ]
        }
        return httpx.Response(
            200,
            json={
                "choices": [
                    {
                        "message": {
                            "content": json.dumps(model_output),
                        }
                    }
                ]
            },
        )

    request = ListingTurnRequest(
        session_id=uuid4(),
        turn_seq=1,
        latest_message=ListingMessage(
            id=message_id,
            text="Red suit for 12,500",
            media=(
                ListingMedia(
                    id=media_id,
                    url="https://media.example/listing.jpg",
                ),
            ),
        ),
        field_definitions=(
            ListingFieldDefinition(
                key="color",
                question="What color is it?",
                value_type=ListingFieldValueType.TEXT,
            ),
            ListingFieldDefinition(
                key="price_pkr",
                question="What is the price in PKR?",
                value_type=ListingFieldValueType.POSITIVE_INTEGER,
            ),
        ),
    )

    async def extract() -> tuple[object, ...]:
        async with httpx.AsyncClient(
            base_url="https://qwen.test/v1/",
            transport=httpx.MockTransport(respond),
        ) as client:
            extractor = QwenListingFieldExtractor(client, model="qwen-test")
            return await extractor.extract_listing_fields(request)

    # when
    patches = asyncio.run(extract())

    # then
    assert tuple(patch.field for patch in patches) == ("color", "price_pkr")
    assert patches[0].evidence.kind == PatchEvidenceKind.IMAGE_OBSERVATION
    assert patches[0].evidence.source_id == media_id
    assert patches[0].review_required is True
    assert patches[1].evidence.source_id == message_id
    assert patches[1].review_required is False
    assert captured_request["model"] == "qwen-test"
    assert captured_request["enable_thinking"] is False
    assert captured_request["response_format"] == {"type": "json_object"}


def test_qwen_rejects_an_evidence_position_missing_from_the_request() -> None:
    # given
    def respond(_: httpx.Request) -> httpx.Response:
        return httpx.Response(
            200,
            json={
                "choices": [
                    {
                        "message": {
                            "content": json.dumps(
                                {
                                    "patches": [
                                        {
                                            "field": "color",
                                            "value": "red",
                                            "evidence_kind": "image_observation",
                                            "evidence_source_position": 1,
                                            "evidence_excerpt": None,
                                            "confidence": "high",
                                        }
                                    ]
                                }
                            )
                        }
                    }
                ]
            },
        )

    request = ListingTurnRequest(
        session_id=uuid4(),
        turn_seq=1,
        latest_message=ListingMessage(id=uuid4(), text="A red suit"),
        field_definitions=(
            ListingFieldDefinition(
                key="color",
                question="What color is it?",
                value_type=ListingFieldValueType.TEXT,
            ),
        ),
    )

    async def extract() -> None:
        async with httpx.AsyncClient(
            base_url="https://qwen.test/v1/",
            transport=httpx.MockTransport(respond),
        ) as client:
            extractor = QwenListingFieldExtractor(client, model="qwen-test")
            await extractor.extract_listing_fields(request)

    # when / then
    with pytest.raises(ListingExtractionError):
        asyncio.run(extract())


def test_qwen_reports_invalid_model_output_as_an_extraction_failure() -> None:
    # given
    def respond(_: httpx.Request) -> httpx.Response:
        return httpx.Response(
            200,
            json={"choices": [{"message": {"content": "not-json"}}]},
        )

    request = ListingTurnRequest(
        session_id=uuid4(),
        turn_seq=1,
        latest_message=ListingMessage(id=uuid4(), text="A red suit"),
    )

    async def extract() -> None:
        async with httpx.AsyncClient(
            base_url="https://qwen.test/v1/",
            transport=httpx.MockTransport(respond),
        ) as client:
            extractor = QwenListingFieldExtractor(client, model="qwen-test")
            await extractor.extract_listing_fields(request)

    # when / then
    with pytest.raises(ListingExtractionError):
        asyncio.run(extract())
