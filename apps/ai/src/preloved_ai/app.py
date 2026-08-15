"""Assemble the FastAPI application and its capability boundaries."""

from collections.abc import AsyncIterator, Callable
from contextlib import AbstractAsyncContextManager, asynccontextmanager
from importlib.metadata import version

from fastapi import FastAPI
from pydantic import SecretStr

from preloved_ai.intake.checkpointing import (
    CheckpointSaver,
    open_intake_checkpoint_store,
    validate_intake_checkpoint_store,
)
from preloved_ai.intake.extraction import ListingFieldExtractor
from preloved_ai.intake.graph import build_listing_intake_graph
from preloved_ai.intake.qwen import open_qwen_listing_extractor
from preloved_ai.intake.routes import router as intake_router
from preloved_ai.operations.routes import router as operations_router
from preloved_ai.settings import Settings, get_settings

CheckpointStoreFactory = Callable[[SecretStr], AbstractAsyncContextManager[CheckpointSaver]]
ListingExtractorFactory = Callable[
    [Settings],
    AbstractAsyncContextManager[ListingFieldExtractor],
]


def create_lifespan(
    settings: Settings,
    checkpoint_store_factory: CheckpointStoreFactory,
    listing_extractor_factory: ListingExtractorFactory,
) -> Callable[[FastAPI], AbstractAsyncContextManager[None]]:
    """Create the service lifecycle that owns external AI resources."""

    @asynccontextmanager
    async def lifespan(application: FastAPI) -> AsyncIterator[None]:
        async with checkpoint_store_factory(
            settings.checkpoint_database_url
        ) as intake_checkpointer:
            await validate_intake_checkpoint_store(intake_checkpointer)
            async with listing_extractor_factory(settings) as extractor:
                application.state.intake_checkpointer = intake_checkpointer
                application.state.listing_intake_graph = build_listing_intake_graph(
                    extractor,
                    checkpointer=intake_checkpointer,
                )
                yield

    return lifespan


def create_app(
    settings: Settings | None = None,
    *,
    checkpoint_store_factory: CheckpointStoreFactory = open_intake_checkpoint_store,
    listing_extractor_factory: ListingExtractorFactory = open_qwen_listing_extractor,
) -> FastAPI:
    """Create a FastAPI application with explicit process configuration."""

    active_settings = settings or get_settings()
    docs_url = "/docs" if active_settings.docs_enabled else None
    openapi_url = "/openapi.json" if active_settings.docs_enabled else None

    application = FastAPI(
        title="Preloved AI",
        description="Structured AI workflows for listing intake and search intent.",
        version=version("preloved-ai"),
        docs_url=docs_url,
        redoc_url=None,
        openapi_url=openapi_url,
        lifespan=create_lifespan(
            active_settings,
            checkpoint_store_factory,
            listing_extractor_factory,
        ),
    )
    application.state.settings = active_settings
    application.include_router(operations_router)
    application.include_router(intake_router)
    return application


app = create_app()
