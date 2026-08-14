"""Shared fixtures for AI service behavior tests."""

import pytest
from pydantic import SecretStr

from preloved_ai.settings import Settings


@pytest.fixture
def test_settings() -> Settings:
    """Build explicit process configuration for isolated service tests."""

    return Settings(
        environment="test",
        docs_enabled=True,
        service_name="preloved-ai",
        checkpoint_database_url=SecretStr("postgresql://unused:test@postgres/checkpoints"),
    )
