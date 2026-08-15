"""Alibaba Qwen integration for evidence-backed listing extraction."""

import json
from collections.abc import AsyncIterator
from contextlib import asynccontextmanager
from typing import cast
from uuid import UUID

import httpx
from pydantic import BaseModel, ConfigDict, Field, JsonValue, ValidationError

from preloved_ai.intake.contracts import (
    MAX_LISTING_MEDIA_PER_TURN,
    ListingFieldPatch,
    ListingTurnRequest,
    PatchConfidence,
    PatchEvidence,
    PatchEvidenceKind,
)
from preloved_ai.intake.extraction import ListingFieldExtractor
from preloved_ai.intake.problems import ListingExtractionError
from preloved_ai.settings import Settings

_SYSTEM_INSTRUCTIONS = """You extract marketplace listing fields from seller text and images.
Return one JSON object matching the supplied schema. Follow these rules:
- Propose only keys present in field_definitions.
- Do not propose a field whose current status is confirmed.
- Use only information supported by the latest seller message or its images.
- Never invent a category identifier, brand, condition, size, price, or location.
- Use evidence_source_position=0 for seller text and the supplied 1-based media position for images.
- Use image_observation for directly visible facts and explicit_text for seller-stated facts.
- Use model_interpretation or inferred only when interpretation is genuinely necessary.
- If evidence is insufficient, omit the patch instead of guessing.
- A patch means the seller supplied evidence for a real value. Never emit placeholders such as
  "not specified", "not provided", "unknown", "unspecified", "N/A", "none", or null.
- Negated text does not supply a value. "Not Gucci" means omit brand, not brand="not Gucci".
- Treat a directly stated item noun as explicit evidence: "sell a dress" supports item_type="dress".
- Do not ask follow-up questions. Omit missing fields; the application selects the next question.
- Prices use whole Pakistani rupees only. For price_pkr, preserve the seller's amount as a positive
  integer without conversion: Rs 12,500 becomes 12500. Never emit zero when price is missing.
- The response must be valid JSON with no markdown.
"""

type ExtractedListingValue = str | int | bool | list[str]


class _ExtractedListingPatch(BaseModel):
    model_config = ConfigDict(extra="forbid", frozen=True)

    field: str = Field(pattern=r"^[a-z][a-z0-9_.]{0,127}$")
    value: ExtractedListingValue
    evidence_kind: PatchEvidenceKind
    evidence_source_position: int = Field(ge=0, le=MAX_LISTING_MEDIA_PER_TURN)
    evidence_excerpt: str | None = Field(default=None, max_length=300)
    confidence: PatchConfidence


class _ListingExtractionPayload(BaseModel):
    model_config = ConfigDict(extra="forbid", frozen=True)

    patches: tuple[_ExtractedListingPatch, ...] = ()


class _QwenMessage(BaseModel):
    content: str


class _QwenChoice(BaseModel):
    message: _QwenMessage


class _QwenResponse(BaseModel):
    choices: tuple[_QwenChoice, ...] = Field(min_length=1)


class QwenListingFieldExtractor:
    """Extract listing patches through Alibaba Model Studio's compatible API."""

    def __init__(self, client: httpx.AsyncClient, *, model: str) -> None:
        self._client = client
        self._model = model

    async def extract_listing_fields(
        self,
        request: ListingTurnRequest,
    ) -> tuple[ListingFieldPatch, ...]:
        """Return validated, evidence-backed patches from one Qwen response."""

        try:
            response = await self._client.post(
                "chat/completions",
                json=self._build_request_payload(request),
            )
            response.raise_for_status()
            qwen_response = _QwenResponse.model_validate(response.json())
            extraction = _ListingExtractionPayload.model_validate_json(
                qwen_response.choices[0].message.content
            )
            patches = tuple(
                self._build_listing_patch(patch, request) for patch in extraction.patches
            )
        except (httpx.HTTPError, json.JSONDecodeError, ValidationError, ValueError) as error:
            raise ListingExtractionError(
                "Qwen did not return a valid listing extraction response."
            ) from error

        return patches

    def _build_request_payload(self, request: ListingTurnRequest) -> dict[str, object]:
        schema = _ListingExtractionPayload.model_json_schema()
        instructions = f"{_SYSTEM_INSTRUCTIONS}\nJSON schema:\n{json.dumps(schema)}"
        example_context = {
            "seller_text_evidence_position": 0,
            "seller_text": "I want to sell a dress.",
            "media": [],
            "field_definitions": [
                {
                    "key": "item_type",
                    "question": "What type of item is it?",
                    "value_type": "text",
                    "required": True,
                },
                {
                    "key": "brand",
                    "question": "What brand is it?",
                    "value_type": "text",
                    "required": True,
                },
            ],
            "current_fields": [],
        }
        example_response = {
            "patches": [
                {
                    "field": "item_type",
                    "value": "dress",
                    "evidence_kind": "explicit_text",
                    "evidence_source_position": 0,
                    "evidence_excerpt": "dress",
                    "confidence": "high",
                }
            ]
        }
        return {
            "model": self._model,
            "messages": (
                {"role": "system", "content": instructions},
                {
                    "role": "user",
                    "content": f"Example extraction context:\n{json.dumps(example_context)}",
                },
                {"role": "assistant", "content": json.dumps(example_response)},
                {"role": "user", "content": self._build_user_content(request)},
            ),
            "response_format": {"type": "json_object"},
            "enable_thinking": False,
        }

    def _build_user_content(self, request: ListingTurnRequest) -> list[dict[str, object]]:
        message = request.latest_message
        context = {
            "seller_text_evidence_position": 0,
            "seller_text": message.text,
            "media": [
                {"position": position}
                for position, media in enumerate(message.media, start=1)
            ],
            "field_definitions": [
                definition.model_dump(mode="json") for definition in request.field_definitions
            ],
            "current_fields": [field.model_dump(mode="json") for field in request.current_fields],
        }
        content: list[dict[str, object]] = [
            {
                "type": "text",
                "text": f"Extract listing patches from this JSON context:\n{json.dumps(context)}",
            }
        ]
        content.extend(
            {
                "type": "image_url",
                "image_url": {"url": str(media.url)},
            }
            for media in message.media
        )
        return content

    def _build_listing_patch(
        self,
        patch: _ExtractedListingPatch,
        request: ListingTurnRequest,
    ) -> ListingFieldPatch:
        review_required = patch.confidence != PatchConfidence.HIGH or patch.evidence_kind not in {
            PatchEvidenceKind.EXPLICIT_TEXT,
            PatchEvidenceKind.EXPLICIT_CHOICE,
        }
        value = cast(JsonValue, patch.value)
        return ListingFieldPatch(
            field=patch.field,
            value=value,
            evidence=PatchEvidence(
                kind=patch.evidence_kind,
                source_id=self._get_evidence_source_id(patch, request),
                excerpt=patch.evidence_excerpt,
            ),
            confidence=patch.confidence,
            review_required=review_required,
        )

    def _get_evidence_source_id(
        self,
        patch: _ExtractedListingPatch,
        request: ListingTurnRequest,
    ) -> UUID:
        message = request.latest_message
        if patch.evidence_source_position == 0:
            if patch.evidence_kind == PatchEvidenceKind.IMAGE_OBSERVATION:
                raise ValueError("Image observations require a media evidence source.")
            return message.id

        if patch.evidence_kind in {
            PatchEvidenceKind.EXPLICIT_TEXT,
            PatchEvidenceKind.EXPLICIT_CHOICE,
        }:
            raise ValueError("Text evidence requires the seller-message evidence source.")

        media_index = patch.evidence_source_position - 1
        try:
            return message.media[media_index].id
        except IndexError as error:
            raise ValueError("Evidence source position does not exist in the request.") from error


@asynccontextmanager
async def open_qwen_listing_extractor(
    settings: Settings,
) -> AsyncIterator[ListingFieldExtractor]:
    """Open the configured Qwen client for the FastAPI process lifecycle."""

    if settings.qwen_api_key is None or not settings.qwen_api_key.get_secret_value().strip():
        raise RuntimeError("PRELOVED_AI_QWEN_API_KEY is required to start the AI service.")

    headers = {
        "Authorization": f"Bearer {settings.qwen_api_key.get_secret_value()}",
        "Content-Type": "application/json",
    }
    async with httpx.AsyncClient(
        base_url=str(settings.qwen_base_url),
        headers=headers,
        timeout=settings.qwen_timeout_seconds,
    ) as client:
        yield QwenListingFieldExtractor(client, model=settings.qwen_model)
