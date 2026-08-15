"""Typed contracts for conversational listing turns."""

from enum import StrEnum
from typing import Self
from uuid import UUID

from pydantic import (
    AnyHttpUrl,
    BaseModel,
    ConfigDict,
    Field,
    JsonValue,
    field_validator,
    model_validator,
)

MAX_LISTING_MESSAGE_LENGTH = 4_000
MAX_LISTING_MEDIA_PER_TURN = 8


class ListingFieldStatus(StrEnum):
    """Identify whether a seller has locked a listing field."""

    PROPOSED = "proposed"
    CONFIRMED = "confirmed"


class ListingFieldValueType(StrEnum):
    """Describe the value shape accepted for one listing field."""

    TEXT = "text"
    POSITIVE_INTEGER = "positive_integer"
    BOOLEAN = "boolean"
    TEXT_LIST = "text_list"


class PatchConfidence(StrEnum):
    """Describe the extraction confidence shown during review."""

    HIGH = "high"
    MEDIUM = "medium"
    LOW = "low"


class PatchEvidenceKind(StrEnum):
    """Describe where an extracted field value originated."""

    EXPLICIT_TEXT = "explicit_text"
    EXPLICIT_CHOICE = "explicit_choice"
    IMAGE_OBSERVATION = "image_observation"
    MODEL_INTERPRETATION = "model_interpretation"
    INFERRED = "inferred"


class ListingFieldDefinition(BaseModel):
    """Define an allowed listing field and the question used when it is missing."""

    model_config = ConfigDict(extra="forbid", frozen=True)

    key: str = Field(pattern=r"^[a-z][a-z0-9_.]{0,127}$")
    question: str = Field(min_length=1, max_length=300)
    value_type: ListingFieldValueType
    required: bool = False


class ListingFieldState(BaseModel):
    """Represent the API-owned value and confirmation state of one field."""

    model_config = ConfigDict(extra="forbid", frozen=True)

    key: str = Field(pattern=r"^[a-z][a-z0-9_.]{0,127}$")
    value: JsonValue
    status: ListingFieldStatus


class PatchEvidence(BaseModel):
    """Identify the seller evidence supporting an extracted value."""

    model_config = ConfigDict(extra="forbid", frozen=True)

    kind: PatchEvidenceKind
    source_id: UUID
    excerpt: str | None = Field(default=None, max_length=300)


class ListingFieldPatch(BaseModel):
    """Propose one evidence-backed change to a listing field."""

    model_config = ConfigDict(extra="forbid", frozen=True)

    field: str = Field(pattern=r"^[a-z][a-z0-9_.]{0,127}$")
    value: JsonValue
    evidence: PatchEvidence
    confidence: PatchConfidence
    review_required: bool


class ListingQuestion(BaseModel):
    """Ask the seller for the next required listing field."""

    model_config = ConfigDict(extra="forbid", frozen=True)

    field: str
    text: str


class ListingTurnResult(BaseModel):
    """Return accepted patches and at most one next question."""

    model_config = ConfigDict(extra="forbid", frozen=True)

    patches: tuple[ListingFieldPatch, ...]
    next_question: ListingQuestion | None
    ready_for_review: bool


class ListingMedia(BaseModel):
    """Provide one API-owned image that the extraction model can access."""

    model_config = ConfigDict(extra="forbid", frozen=True)

    id: UUID
    url: AnyHttpUrl


class ListingMessage(BaseModel):
    """Represent the seller content supplied in one listing turn."""

    model_config = ConfigDict(extra="forbid", frozen=True)

    id: UUID
    text: str | None = Field(default=None, max_length=MAX_LISTING_MESSAGE_LENGTH)
    media: tuple[ListingMedia, ...] = Field(
        default_factory=tuple,
        max_length=MAX_LISTING_MEDIA_PER_TURN,
    )

    @field_validator("text", mode="before")
    @classmethod
    def normalize_text(cls, value: object) -> object:
        """Trim seller text and normalize blank content to missing content."""

        if not isinstance(value, str):
            return value

        normalized = value.strip()
        return normalized or None

    @model_validator(mode="after")
    def validate_content_exists(self) -> Self:
        """Require text, media, or both for every seller message."""

        if self.text is None and not self.media:
            raise ValueError("A listing message requires text or media.")
        media_ids = [media.id for media in self.media]
        if len(media_ids) != len(set(media_ids)):
            raise ValueError("Listing message media must be unique.")
        return self


class ListingTurnRequest(BaseModel):
    """Represent one ordered seller turn submitted to the listing graph."""

    model_config = ConfigDict(extra="forbid", frozen=True)

    session_id: UUID
    turn_seq: int = Field(ge=1)
    latest_message: ListingMessage
    field_definitions: tuple[ListingFieldDefinition, ...] = ()
    current_fields: tuple[ListingFieldState, ...] = ()

    @model_validator(mode="after")
    def validate_field_context(self) -> Self:
        """Require unique definitions and API field states from the supplied schema."""

        definition_keys = [definition.key for definition in self.field_definitions]
        current_keys = [field.key for field in self.current_fields]
        if len(definition_keys) != len(set(definition_keys)):
            raise ValueError("Listing field definitions must be unique.")
        if len(current_keys) != len(set(current_keys)):
            raise ValueError("Current listing fields must be unique.")

        unknown_current_keys = set(current_keys) - set(definition_keys)
        if unknown_current_keys:
            raise ValueError("Current listing fields must exist in field definitions.")

        definitions_by_key = {
            definition.key: definition for definition in self.field_definitions
        }
        invalid_current_keys = [
            field.key
            for field in self.current_fields
            if not listing_value_matches_definition(definitions_by_key[field.key], field.value)
        ]
        if invalid_current_keys:
            raise ValueError("Current listing field values must match their field definitions.")
        return self


def listing_value_matches_definition(
    definition: ListingFieldDefinition,
    value: object,
) -> bool:
    """Return whether a listing value matches its API-owned field definition."""

    if definition.value_type == ListingFieldValueType.TEXT:
        return isinstance(value, str)
    if definition.value_type == ListingFieldValueType.POSITIVE_INTEGER:
        return isinstance(value, int) and not isinstance(value, bool) and value > 0
    if definition.value_type == ListingFieldValueType.BOOLEAN:
        return isinstance(value, bool)
    if definition.value_type == ListingFieldValueType.TEXT_LIST:
        return isinstance(value, list) and all(isinstance(item, str) for item in value)
    return False
