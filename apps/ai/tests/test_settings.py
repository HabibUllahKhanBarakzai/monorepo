"""Behavior tests for process configuration."""

from pathlib import Path

import pytest
from pydantic import ValidationError

from preloved_ai.settings import load_settings


def test_environment_variables_override_file_configuration(
    monkeypatch: pytest.MonkeyPatch,
    tmp_path: Path,
) -> None:
    # given
    settings_file = tmp_path / "settings.toml"
    settings_file.write_text(
        "\n".join(
            (
                'environment = "development"',
                "docs_enabled = true",
                'service_name = "preloved-ai"',
                'checkpoint_database_url = "postgresql://file:secret@postgres/checkpoints"',
                'qwen_base_url = "https://qwen.example/v1/"',
                'qwen_model = "qwen-test"',
                "qwen_timeout_seconds = 10",
            )
        ),
        encoding="utf-8",
    )
    monkeypatch.setenv("PRELOVED_AI_ENVIRONMENT", "staging")
    monkeypatch.setenv("PRELOVED_AI_DOCS_ENABLED", "false")
    monkeypatch.setenv(
        "PRELOVED_AI_CHECKPOINT_DATABASE_URL",
        "postgresql://example:secret@postgres/checkpoints",
    )
    monkeypatch.setenv("PRELOVED_AI_QWEN_API_KEY", "secret-qwen-key")

    # when
    settings = load_settings(settings_file=settings_file)

    # then
    assert settings.environment == "staging"
    assert settings.docs_enabled is False
    assert (
        settings.checkpoint_database_url.get_secret_value()
        == "postgresql://example:secret@postgres/checkpoints"
    )
    assert settings.qwen_api_key is not None
    assert settings.qwen_api_key.get_secret_value() == "secret-qwen-key"


def test_invalid_environment_fails_during_configuration_loading(
    monkeypatch: pytest.MonkeyPatch,
) -> None:
    # given
    monkeypatch.setenv("PRELOVED_AI_ENVIRONMENT", "somewhere")

    # when / then
    with pytest.raises(ValidationError):
        load_settings()
