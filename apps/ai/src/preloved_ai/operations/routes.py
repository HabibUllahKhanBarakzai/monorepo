"""FastAPI boundary for operational health checks."""

from fastapi import APIRouter, Request, status

from preloved_ai.operations.contracts import HealthResponse, HealthStatus
from preloved_ai.settings import Settings

router = APIRouter(prefix="/ai", tags=["operations"])


def _build_health_response(request: Request) -> HealthResponse:
    settings: Settings = request.app.state.settings
    return HealthResponse(
        status=HealthStatus.OK,
        service=settings.service_name,
        version=request.app.version,
        environment=settings.environment,
    )


@router.get("/live", response_model=HealthResponse, status_code=status.HTTP_200_OK)
def check_liveness(request: Request) -> HealthResponse:
    """Confirm that the service process can handle HTTP requests."""

    return _build_health_response(request)


@router.get("/ready", response_model=HealthResponse, status_code=status.HTTP_200_OK)
def check_readiness(request: Request) -> HealthResponse:
    """Confirm that the service can accept queued AI work."""

    # FastAPI runs this route only after lifespan startup has opened the model client
    # and validated the checkpoint store.
    return _build_health_response(request)
