from datetime import datetime

import msgspec


class PredictionStatus(msgspec.Struct, frozen=True):
    """Immutable snapshot of predictor readiness and refresh metadata."""

    ready: bool
    team_count: int
    team_names: frozenset[str]
    last_checked_at: datetime | None
    last_refreshed_at: datetime | None
    last_refresh_reason: str | None
    last_error: str | None
