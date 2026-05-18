"""Prediction service: owns predictor state, locking, and status."""

from __future__ import annotations

import asyncio
from collections.abc import Iterable
from datetime import UTC, datetime

from predict.model.predictor import Predictor
from predict.model.xg_provider import XGProvider
from predict.schema import TeamStats
from predict.schema.status import PredictionStatus


class PredictorNotReadyError(RuntimeError):
    """Raised when prediction is requested before the predictor is loaded."""


class PredictionService:
    """Holds the current predictor behind a lock and exposes prediction and
    status queries.

    The postgres poller calls :meth:`update` when new team data is
    available.  Route handlers call :meth:`predict` to run simulations.
    The lock prevents concurrent reads while an update is in flight.
    """

    def __init__(self) -> None:
        provider = XGProvider({})
        self._predictor = Predictor(provider)

        self._last_checked_at: datetime | None = None
        self._last_refreshed_at: datetime | None = None
        self._last_refresh_reason: str | None = None
        self._last_error: str | None = None

        self._lock = asyncio.Lock()

    @property
    def _team_names(self) -> frozenset[str]:
        return self._predictor.team_names

    @property
    def ready(self) -> bool:
        return len(self._team_names) > 0

    @property
    def status(self) -> PredictionStatus:
        return PredictionStatus(
            ready=self.ready,
            team_count=len(self._team_names),
            team_names=sorted(self._team_names),
            last_checked_at=self._last_checked_at,
            last_refreshed_at=self._last_refreshed_at,
            last_refresh_reason=self._last_refresh_reason,
            last_error=self._last_error,
        )

    def record_check(self) -> None:
        """Record that a poll check occurred (even if no data changed)."""
        self._last_checked_at = datetime.now(tz=UTC)

    def record_error(self, error: str) -> None:
        """Record a poll or refresh error."""
        self._last_error = error

    async def update(
        self,
        teams: Iterable[TeamStats],
        reason: str,
    ) -> None:
        """Atomically swap the provider and rebuild the predictor."""
        provider = XGProvider.from_iterable(teams)

        async with self._lock:
            self._predictor.upsert_provider(provider)
            self._last_refreshed_at = datetime.now(tz=UTC)
            self._last_refresh_reason = reason
            self._last_error = None

    async def predict(
        self,
        home_team: str,
        away_team: str,
        n_sims: int,
        use_best_ev: bool,
    ) -> tuple[int, int]:
        """Run a score prediction, acquiring the lock to ensure a
        consistent provider snapshot."""
        async with self._lock:
            if use_best_ev:
                return self._predictor.get_best_ev_prediction(
                    home_team, away_team, n_samples=n_sims
                )
            return self._predictor.make_prediction(
                home_team, away_team, n_samples=n_sims
            )
