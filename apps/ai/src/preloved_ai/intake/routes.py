"""FastAPI boundary for conversational listing-intake turns."""

from typing import Annotated, cast

from fastapi import APIRouter, Depends, HTTPException, Request, status
from langchain_core.runnables import RunnableConfig

from preloved_ai.intake.contracts import ListingTurnRequest, ListingTurnResult
from preloved_ai.intake.graph import ListingIntakeGraph
from preloved_ai.intake.problems import ListingExtractionError
from preloved_ai.intake.state import ListingIntakeOutput

router = APIRouter(prefix="/v1/listing-intake", tags=["listing-intake"])


def get_listing_intake_graph(request: Request) -> ListingIntakeGraph:
    """Return the process-owned listing graph for request handling."""

    return cast(ListingIntakeGraph, request.app.state.listing_intake_graph)


@router.post(
    "/turns",
    response_model=ListingTurnResult,
    status_code=status.HTTP_200_OK,
)
async def create_listing_turn(
    request: ListingTurnRequest,
    graph: Annotated[ListingIntakeGraph, Depends(get_listing_intake_graph)],
) -> ListingTurnResult:
    """Run one ordered seller turn through the persistent listing graph."""

    config: RunnableConfig = {
        "configurable": {
            "thread_id": str(request.session_id),
        }
    }
    try:
        output = cast(
            ListingIntakeOutput,
            await graph.ainvoke({"request": request}, config),
        )
    except ListingExtractionError as error:
        raise HTTPException(
            status_code=status.HTTP_502_BAD_GATEWAY,
            detail={
                "code": "listing_extraction_failed",
                "message": "The listing model could not process this turn.",
            },
        ) from error
    return output["result"]
