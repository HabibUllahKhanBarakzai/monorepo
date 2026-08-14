"""Manage durable LangGraph checkpoints for listing intake workflows."""

import asyncio
from collections.abc import AsyncIterator
from contextlib import asynccontextmanager

from langchain_core.runnables import RunnableConfig
from langgraph.checkpoint.base import BaseCheckpointSaver
from langgraph.checkpoint.postgres.aio import AsyncPostgresSaver
from pydantic import SecretStr

from preloved_ai.settings import get_settings

CheckpointSaver = BaseCheckpointSaver[str]

_READINESS_CONFIG: RunnableConfig = {"configurable": {"thread_id": "__readiness__"}}


@asynccontextmanager
async def open_intake_checkpoint_store(
    database_url: SecretStr,
) -> AsyncIterator[CheckpointSaver]:
    """Open the Postgres checkpoint store without changing its schema."""

    connection_string = database_url.get_secret_value()
    async with AsyncPostgresSaver.from_conn_string(connection_string) as checkpointer:
        yield checkpointer


async def validate_intake_checkpoint_store(checkpointer: CheckpointSaver) -> None:
    """Confirm that the checkpoint schema is installed and readable."""

    await checkpointer.aget_tuple(_READINESS_CONFIG)


async def setup_intake_checkpoint_store(database_url: SecretStr) -> None:
    """Install or upgrade the LangGraph checkpoint schema."""

    connection_string = database_url.get_secret_value()
    async with AsyncPostgresSaver.from_conn_string(connection_string) as checkpointer:
        await checkpointer.setup()


if __name__ == "__main__":
    asyncio.run(setup_intake_checkpoint_store(get_settings().checkpoint_database_url))
