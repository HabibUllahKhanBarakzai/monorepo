"""Build the conversational listing-intake LangGraph workflow."""

from langgraph.graph import END, START, StateGraph
from langgraph.graph.state import CompiledStateGraph

from preloved_ai.intake.checkpointing import CheckpointSaver
from preloved_ai.intake.extraction import ListingFieldExtractor, create_listing_extraction_node
from preloved_ai.intake.routing import classify_listing_input
from preloved_ai.intake.state import (
    ListingIntakeInput,
    ListingIntakeOutput,
    ListingIntakeState,
)
from preloved_ai.intake.workflow import (
    accept_safe_listing_patches,
    build_listing_turn_result,
    calculate_missing_listing_fields,
    select_next_listing_question,
)

ListingIntakeGraph = CompiledStateGraph[
    ListingIntakeState,
    None,
    ListingIntakeInput,
    ListingIntakeOutput,
]


def build_listing_intake_graph(
    extractor: ListingFieldExtractor,
    *,
    checkpointer: CheckpointSaver | None = None,
) -> ListingIntakeGraph:
    """Build the listing workflow with deterministic policy around extraction."""

    builder: StateGraph[
        ListingIntakeState,
        None,
        ListingIntakeInput,
        ListingIntakeOutput,
    ] = StateGraph(
        ListingIntakeState,
        input_schema=ListingIntakeInput,
        output_schema=ListingIntakeOutput,
    )
    builder.add_node("classify_listing_input", classify_listing_input)
    builder.add_node("extract_listing_fields", create_listing_extraction_node(extractor))
    builder.add_node("accept_safe_listing_patches", accept_safe_listing_patches)
    builder.add_node("calculate_missing_listing_fields", calculate_missing_listing_fields)
    builder.add_node("select_next_listing_question", select_next_listing_question)
    builder.add_node("build_listing_turn_result", build_listing_turn_result)

    builder.add_edge(START, "classify_listing_input")
    builder.add_edge("classify_listing_input", "extract_listing_fields")
    builder.add_edge("extract_listing_fields", "accept_safe_listing_patches")
    builder.add_edge("accept_safe_listing_patches", "calculate_missing_listing_fields")
    builder.add_edge("calculate_missing_listing_fields", "select_next_listing_question")
    builder.add_edge("select_next_listing_question", "build_listing_turn_result")
    builder.add_edge("build_listing_turn_result", END)
    return builder.compile(checkpointer=checkpointer)
