"""Prediction service: owns predictor state, locking, and status."""

from __future__ import annotations

import asyncio
from dataclasses import dataclass
from datetime import UTC, datetime

from predict.model.predictor import Predictor
from predict.model.xg_provider import XGProvider


class PredictorNotReadyError(RuntimeError):
    """Raised when prediction is requested before the predictor is loaded."""


@dataclass(frozen=True)
class PredictionStatus:
    """Immutable snapshot of predictor readiness and refresh metadata."""

    ready: bool
    team_count: int
    team_names: tuple[str, ...]
    last_checked_at: datetime | None
    last_refreshed_at: datetime | None
    last_refresh_reason: str | None
    last_error: str | None


class PredictionService:
    """Holds the current predictor behind a lock and exposes prediction and
    status queries.

    The postgres poller calls :meth:`update` when new team data is
    available.  Route handlers call :meth:`predict` to run simulations.
    The lock prevents concurrent reads while an update is in flight.
    """

    def __init__(self) -> None:
        self._predictor: Predictor | None = None
        self._provider: XGProvider | None = None
        self._team_names: tuple[str, ...] = ()

        self._last_checked_at: datetime | None = None
        self._last_refreshed_at: datetime | None = None
        self._last_refresh_reason: str | None = None
        self._last_error: str | None = None

        self._lock = asyncio.Lock()

    # ------------------------------------------------------------------
    # Status
    # ------------------------------------------------------------------

    @property
    def ready(self) -> bool:
        return self._predictor is not None

    def status(self) -> PredictionStatus:
        return PredictionStatus(
            ready=self.ready,
            team_count=len(self._team_names),
            team_names=self._team_names,
            last_checked_at=self._last_checked_at,
            last_refreshed_at=self._last_refreshed_at,
            last_refresh_reason=self._last_refresh_reason,
            last_error=self._last_error,
        )

    # ------------------------------------------------------------------
    # Mutations (called by the postgres poller)
    # ------------------------------------------------------------------

    def record_check(self) -> None:
        """Record that a poll check occurred (even if no data changed)."""
        self._last_checked_at = datetime.now(tz=UTC)

    def record_error(self, error: str) -> None:
        """Record a poll or refresh error."""
        self._last_error = error

    async def update(
        self,
        *,
        provider: XGProvider,
        team_names: tuple[str, ...],
        reason: str,
    ) -> None:
        """Atomically swap the provider and rebuild the predictor."""
        async with self._lock:
            self._provider = provider
            self._predictor = Predictor(provider=provider)
            self._team_names = team_names

            now = datetime.now(tz=UTC)
            self._last_refreshed_at = now
            self._last_refresh_reason = reason
            self._last_error = None

    # ------------------------------------------------------------------
    # Prediction
    # ------------------------------------------------------------------

    async def predict(
        self,
        *,
        home_team: str,
        away_team: str,
        n_sims: int,
        use_best_ev: bool,
    ) -> tuple[int, int]:
        """Run a score prediction, acquiring the lock to ensure a
        consistent provider snapshot."""
        async with self._lock:
            if self._predictor is None:
                raise PredictorNotReadyError("Predictor is not ready.")

            if use_best_ev:
                return self._predictor.get_best_ev_prediction(
                    home_team, away_team, n_samples=n_sims
                )
            return self._predictor.make_prediction(
                home_team, away_team, n_samples=n_sims
            )
