"""Outgoing message contracts for the predict service."""

from __future__ import annotations

import msgspec


class PredictionRefreshEvent(msgspec.Struct, frozen=True):
    """Published when the predictor is refreshed with new team data.

    TODO: Fill in the actual fields for the outgoing message contract.
    """

    reason: str
    team_count: int
    content_hash: str
    refreshed_at: str
