"""Typed failures raised by listing-intake integrations."""


class ListingExtractionError(Exception):
    """Report that the configured model could not return valid listing patches."""
