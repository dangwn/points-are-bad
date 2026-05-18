from __future__ import annotations

from datetime import datetime

from pydantic import BaseModel, Field, field_validator

from predict.services.prediction import PredictionStatus


class HealthResponse(BaseModel):
    """Service health response payload."""

    status: str
    ready: bool


class PredictStatusResponse(BaseModel):
    """Runtime status payload for admin predictor operations."""

    ready: bool
    team_count: int
    team_names: list[str]
    last_checked_at: datetime | None
    last_refreshed_at: datetime | None
    last_refresh_reason: str | None
    last_error: str | None


class PredictRequest(BaseModel):
    """Prediction request payload."""

    home_team: str
    away_team: str
    n_sims: int = Field(default=100, ge=1)
    use_best_ev: bool = False

    @field_validator("home_team", "away_team")
    @classmethod
    def _validate_team_name(cls, value: str) -> str:
        stripped = value.strip()
        if not stripped:
            raise ValueError("Team name must be non-empty.")
        return stripped


class PredictResponse(BaseModel):
    """Prediction response payload."""

    home_team: str
    away_team: str
    home_score: int
    away_score: int


def status_to_response(status: PredictionStatus) -> PredictStatusResponse:
    """Map internal prediction status to API response model."""
    return PredictStatusResponse(
        ready=status.ready,
        team_count=status.team_count,
        team_names=list(status.team_names),
        last_checked_at=status.last_checked_at,
        last_refreshed_at=status.last_refreshed_at,
        last_refresh_reason=status.last_refresh_reason,
        last_error=status.last_error,
    )
