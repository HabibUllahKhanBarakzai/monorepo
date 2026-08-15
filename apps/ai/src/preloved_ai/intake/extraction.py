"""Field-extraction boundary for listing-intake workflows."""

from typing import Protocol

from langchain_core.runnables import Runnable, RunnableLambda

from preloved_ai.intake.contracts import ListingFieldPatch, ListingTurnRequest
from preloved_ai.intake.state import ListingIntakeState, ListingIntakeUpdate


class ListingFieldExtractor(Protocol):
    """Extract proposed field patches without owning listing state."""

    async def extract_listing_fields(
        self,
        request: ListingTurnRequest,
    ) -> tuple[ListingFieldPatch, ...]:
        """Return evidence-backed patches for one seller turn."""

        ...


def create_listing_extraction_node(
    extractor: ListingFieldExtractor,
) -> Runnable[ListingIntakeState, ListingIntakeUpdate]:
    """Bind a field extractor to a LangGraph-compatible async node."""

    async def extract_listing_fields(state: ListingIntakeState) -> ListingIntakeUpdate:
        patches = await extractor.extract_listing_fields(state["request"])
        return {"candidate_patches": patches}

    return RunnableLambda(extract_listing_fields)
