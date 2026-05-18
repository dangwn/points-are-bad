"""Async Postgres client for polling the teams table and updating the predictor."""

from __future__ import annotations

import asyncio
import hashlib
import json
import logging
from collections.abc import Sequence
from contextlib import suppress
from typing import TYPE_CHECKING

from sqlalchemy import text
from sqlalchemy.ext.asyncio import AsyncEngine, async_sessionmaker, create_async_engine

from predict.model.data import TeamSchema
from predict.model.xg_provider import XGProvider

if TYPE_CHECKING:
    from predict.services.prediction import PredictionService

logger = logging.getLogger(__name__)


class PostgresClientError(Exception):
    """Raised when a database operation fails."""


class PostgresTeamPoller:
    """Polls the teams table on a fixed cadence, rebuilding the predictor
    only when the table contents have changed (checksum verification)."""

    def __init__(
        self,
        *,
        database_url: str,
        service: PredictionService,
        interval_seconds: int,
    ) -> None:
        self._engine: AsyncEngine = create_async_engine(
            database_url, pool_pre_ping=True
        )
        self._session_factory = async_sessionmaker(self._engine, expire_on_commit=False)
        self._service = service
        self._interval_seconds = interval_seconds
        self._content_hash: str | None = None
        self._task: asyncio.Task[None] | None = None

    # ------------------------------------------------------------------
    # Database queries
    # ------------------------------------------------------------------

    async def fetch_teams(self) -> list[TeamSchema]:
        """Fetches all team rows from the database, ordered by name."""
        query = text(
            "SELECT team_name, atk_strength, def_strength "
            "FROM teams ORDER BY team_name ASC"
        )
        try:
            async with self._session_factory() as session:
                result = await session.execute(query)
                rows = result.mappings().all()
        except Exception as exc:
            raise PostgresClientError("Failed to query teams table.") from exc

        try:
            return [TeamSchema.model_validate(dict(row)) for row in rows]
        except Exception as exc:
            raise PostgresClientError("Teams query returned invalid rows.") from exc

    # ------------------------------------------------------------------
    # Checksum
    # ------------------------------------------------------------------

    @staticmethod
    def compute_checksum(rows: Sequence[TeamSchema]) -> str:
        """Deterministic SHA-256 over sorted, serialised team rows."""
        serialised = [
            {
                "team_name": r.team_name,
                "atk_strength": float(r.atk_strength),
                "def_strength": float(r.def_strength),
            }
            for r in sorted(rows, key=lambda r: r.team_name.casefold())
        ]
        encoded = json.dumps(serialised, sort_keys=True, separators=(",", ":")).encode()
        return hashlib.sha256(encoded).hexdigest()

    # ------------------------------------------------------------------
    # Refresh logic
    # ------------------------------------------------------------------

    async def refresh(self, *, reason: str, force: bool = False) -> bool:
        """Fetch teams, check for changes, and update the prediction service.

        Returns True if the predictor was rebuilt, False if data was unchanged.
        """
        self._service.record_check()

        try:
            teams = await self.fetch_teams()
        except PostgresClientError as exc:
            self._service.record_error(str(exc))
            raise

        checksum = self.compute_checksum(teams)

        if not force and checksum == self._content_hash:
            return False

        team_names = tuple(sorted({t.team_name for t in teams}, key=str.casefold))

        if len(team_names) < 2:
            self._service.record_error(
                "At least two teams are required to make a prediction."
            )
            return False

        provider = XGProvider.from_rows(teams)
        await self._service.update(
            provider=provider,
            team_names=team_names,
            reason=reason,
        )
        self._content_hash = checksum
        return True

    # ------------------------------------------------------------------
    # Background polling lifecycle
    # ------------------------------------------------------------------

    async def start(self) -> None:
        """Perform an initial refresh then launch the background poll loop."""
        try:
            await self.refresh(reason="startup", force=True)
        except PostgresClientError:
            logger.exception("Initial team refresh failed at startup")

        if self._task is None or self._task.done():
            self._task = asyncio.create_task(
                self._poll_loop(), name="postgres-team-poller"
            )

    async def stop(self) -> None:
        """Cancel the background poll loop and wait for it to finish."""
        if self._task is None:
            return
        self._task.cancel()
        with suppress(asyncio.CancelledError):
            await self._task
        self._task = None

    async def close(self) -> None:
        """Dispose of the engine connection pool."""
        await self._engine.dispose()

    async def _poll_loop(self) -> None:
        while True:
            await asyncio.sleep(self._interval_seconds)
            try:
                await self.refresh(reason="poll")
            except asyncio.CancelledError:
                raise
            except Exception:
                logger.exception("Periodic team poll failed")
