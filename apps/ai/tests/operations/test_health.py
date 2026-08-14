"""Behavior tests for service health endpoints."""

from fastapi.testclient import TestClient

from preloved_ai.app import create_app
from preloved_ai.settings import Settings


def test_liveness_identifies_the_running_service(test_settings: Settings) -> None:
    # given
    application = create_app(test_settings)

    # when
    response = TestClient(application).get("/health/live")

    # then
    assert response.status_code == 200
    assert response.json() == {
        "status": "ok",
        "service": "preloved-ai",
        "version": "0.1.0",
        "environment": "test",
    }


def test_readiness_accepts_queued_work_before_integrations_are_configured(
    test_settings: Settings,
) -> None:
    # given
    application = create_app(test_settings)

    # when
    response = TestClient(application).get("/health/ready")

    # then
    assert response.status_code == 200
    assert response.json()["status"] == "ok"


def test_api_documentation_can_be_disabled(test_settings: Settings) -> None:
    # given
    application = create_app(
        test_settings.model_copy(update={"environment": "production", "docs_enabled": False})
    )

    # when
    docs_response = TestClient(application).get("/docs")
    schema_response = TestClient(application).get("/openapi.json")

    # then
    assert docs_response.status_code == 404
    assert schema_response.status_code == 404
