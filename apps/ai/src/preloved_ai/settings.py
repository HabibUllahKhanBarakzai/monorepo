"""Load and validate process configuration for the Preloved AI service."""

from functools import lru_cache
from pathlib import Path
from typing import Literal

from dynaconf import Dynaconf
from pydantic import AnyHttpUrl, BaseModel, ConfigDict, Field, SecretStr

Environment = Literal["development", "test", "staging", "production"]

_DEFAULT_SETTINGS_FILE = Path(__file__).with_name("settings.toml")


class Settings(BaseModel):
    """Represent immutable, validated process configuration."""

    model_config = ConfigDict(frozen=True)

    environment: Environment
    docs_enabled: bool
    service_name: str = Field(min_length=1)
    checkpoint_database_url: SecretStr
    qwen_api_key: SecretStr | None = None
    qwen_base_url: AnyHttpUrl
    qwen_model: str = Field(min_length=1)
    qwen_timeout_seconds: float = Field(gt=0)


def load_settings(*, settings_file: Path = _DEFAULT_SETTINGS_FILE) -> Settings:
    """Load configuration with environment variables taking precedence over files."""

    source = Dynaconf(
        envvar_prefix="PRELOVED_AI",
        environments=False,
        load_dotenv=True,
        settings_files=[str(settings_file)],
    )
    return Settings.model_validate(
        {
            "environment": source.get("ENVIRONMENT"),
            "docs_enabled": source.get("DOCS_ENABLED"),
            "service_name": source.get("SERVICE_NAME"),
            "checkpoint_database_url": source.get("CHECKPOINT_DATABASE_URL"),
            "qwen_api_key": source.get("QWEN_API_KEY"),
            "qwen_base_url": source.get("QWEN_BASE_URL"),
            "qwen_model": source.get("QWEN_MODEL"),
            "qwen_timeout_seconds": source.get("QWEN_TIMEOUT_SECONDS"),
        }
    )


@lru_cache
def get_settings() -> Settings:
    """Return the process-wide validated service settings."""

    return load_settings()
