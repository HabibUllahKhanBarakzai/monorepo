"""Behavior tests for the LangGraph checkpoint lifecycle."""

from collections.abc import AsyncIterator
from contextlib import asynccontextmanager

from fastapi.testclient import TestClient
from langgraph.checkpoint.memory import InMemorySaver
from pydantic import SecretStr

from preloved_ai.app import create_app
from preloved_ai.intake.checkpointing import CheckpointSaver
from preloved_ai.settings import Settings


@asynccontextmanager
async def open_memory_checkpoint_store(_: SecretStr) -> AsyncIterator[CheckpointSaver]:
    yield InMemorySaver()


def test_application_owns_the_intake_checkpoint_lifecycle(test_settings: Settings) -> None:
    # given
    application = create_app(
        test_settings,
        checkpoint_store_factory=open_memory_checkpoint_store,
    )

    # when
    with TestClient(application) as client:
        response = client.get("/health/ready")

        # then
        assert response.status_code == 200
        assert isinstance(application.state.intake_checkpointer, InMemorySaver)
