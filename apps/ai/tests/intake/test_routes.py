"""HTTP behavior tests for conversational listing intake."""

from collections.abc import AsyncIterator
from contextlib import asynccontextmanager
from dataclasses import dataclass
from uuid import uuid4

from fastapi.testclient import TestClient
from langgraph.checkpoint.memory import InMemorySaver
from pydantic import SecretStr

from preloved_ai.app import create_app
from preloved_ai.intake.checkpointing import CheckpointSaver
from preloved_ai.intake.contracts import (
    ListingFieldPatch,
    ListingTurnRequest,
)
from preloved_ai.intake.extraction import ListingFieldExtractor
from preloved_ai.intake.problems import ListingExtractionError
from preloved_ai.settings import Settings


@dataclass(frozen=True)
class FixedListingFieldExtractor:
    patches: tuple[ListingFieldPatch, ...] = ()

    async def extract_listing_fields(
        self,
        request: ListingTurnRequest,
    ) -> tuple[ListingFieldPatch, ...]:
        del request
        return self.patches


@asynccontextmanager
async def open_memory_checkpoint_store(_: SecretStr) -> AsyncIterator[CheckpointSaver]:
    yield InMemorySaver()


@asynccontextmanager
async def open_fixed_extractor(_: Settings) -> AsyncIterator[ListingFieldExtractor]:
    yield FixedListingFieldExtractor()


class FailingListingFieldExtractor:
    async def extract_listing_fields(
        self,
        request: ListingTurnRequest,
    ) -> tuple[ListingFieldPatch, ...]:
        del request
        raise ListingExtractionError("Provider details must not reach the API response.")


@asynccontextmanager
async def open_failing_extractor(_: Settings) -> AsyncIterator[ListingFieldExtractor]:
    yield FailingListingFieldExtractor()


def test_listing_turn_runs_through_fastapi_and_langgraph(test_settings: Settings) -> None:
    # given
    application = create_app(
        test_settings,
        checkpoint_store_factory=open_memory_checkpoint_store,
        listing_extractor_factory=open_fixed_extractor,
    )
    session_id = uuid4()
    payload = {
        "session_id": str(session_id),
        "turn_seq": 1,
        "latest_message": {
            "id": str(uuid4()),
            "text": "A red formal suit",
        },
        "field_definitions": [
            {
                "key": "condition",
                "question": "What condition is the item in?",
                "value_type": "text",
                "required": True,
            }
        ],
    }

    # when
    with TestClient(application) as client:
        response = client.post("/v1/listing-intake/turns", json=payload)

    # then
    assert response.status_code == 200
    assert response.json() == {
        "patches": [],
        "next_question": {
            "field": "condition",
            "text": "What condition is the item in?",
        },
        "ready_for_review": False,
    }


def test_listing_turn_rejects_invalid_input_before_running_graph(
    test_settings: Settings,
) -> None:
    # given
    application = create_app(
        test_settings,
        checkpoint_store_factory=open_memory_checkpoint_store,
        listing_extractor_factory=open_fixed_extractor,
    )

    # when
    with TestClient(application) as client:
        response = client.post(
            "/v1/listing-intake/turns",
            json={
                "session_id": str(uuid4()),
                "turn_seq": 0,
                "latest_message": {"id": str(uuid4()), "text": ""},
            },
        )

    # then
    assert response.status_code == 422


def test_listing_turn_converts_model_failure_to_stable_api_error(
    test_settings: Settings,
) -> None:
    # given
    application = create_app(
        test_settings,
        checkpoint_store_factory=open_memory_checkpoint_store,
        listing_extractor_factory=open_failing_extractor,
    )

    # when
    with TestClient(application) as client:
        response = client.post(
            "/v1/listing-intake/turns",
            json={
                "session_id": str(uuid4()),
                "turn_seq": 1,
                "latest_message": {"id": str(uuid4()), "text": "A red suit"},
            },
        )

    # then
    assert response.status_code == 502
    assert response.json() == {
        "detail": {
            "code": "listing_extraction_failed",
            "message": "The listing model could not process this turn.",
        }
    }
