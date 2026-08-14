"""HTTP contracts for service health."""

from enum import StrEnum

from pydantic import BaseModel, ConfigDict


class HealthStatus(StrEnum):
    """Represent the operational state exposed to infrastructure."""

    OK = "ok"


class HealthResponse(BaseModel):
    """Describe the health of this service instance."""

    model_config = ConfigDict(frozen=True)

    status: HealthStatus
    service: str
    version: str
    environment: str
