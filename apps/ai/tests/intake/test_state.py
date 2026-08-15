"""Behavior tests for listing-intake graph state."""

from uuid import uuid4

from langchain_core.runnables import RunnableConfig
from langgraph.checkpoint.memory import InMemorySaver
from langgraph.graph import END, START, StateGraph

from preloved_ai.intake.contracts import ListingMessage, ListingTurnRequest
from preloved_ai.intake.state import ListingIntakeState


def test_langgraph_checkpoints_a_validated_listing_turn() -> None:
    # given
    session_id = uuid4()
    request = ListingTurnRequest(
        session_id=session_id,
        turn_seq=1,
        latest_message=ListingMessage(
            id=uuid4(),
            text="Maria B three-piece suit",
        ),
    )
    checkpointer = InMemorySaver()
    builder = StateGraph(ListingIntakeState)
    builder.add_edge(START, END)
    graph = builder.compile(checkpointer=checkpointer)
    config: RunnableConfig = {"configurable": {"thread_id": str(session_id)}}

    # when
    result = graph.invoke({"request": request}, config)
    checkpoint = graph.get_state(config)

    # then
    assert result["request"] == request
    assert checkpoint.values["request"] == request
