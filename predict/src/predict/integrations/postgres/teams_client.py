import asyncio
import hashlib
from collections.abc import Sequence
from logging import getLogger

import msgspec

from predict.integrations.postgres.client import AsyncPostgresClient
from predict.schema import TeamStats
from predict.services.prediction import PredictionService

NEW_TEAMS_REASON: str = "New teams found in DB."

GET_TEAMS_QUERY = "SELECT team_name AS name, atk_strength AS attack, def_strength AS defense FROM teams"

log = getLogger(__name__)


def compute_teams_checksum(teams: Sequence[TeamStats]) -> str:
    """Generate an efficient, deterministic checksum of the teams."""
    casefolded_names = [team.name.casefold() for team in teams]
    if len(set(casefolded_names)) < len(teams):
        raise ValueError("Cannot compute checksum as multiple teams have same name")
    ordered_teams = sorted(teams, key=lambda r: r.name.casefold())
    serialized = msgspec.msgpack.encode(ordered_teams, order="deterministic")
    return hashlib.sha256(serialized).hexdigest()


class TeamsClient(AsyncPostgresClient):
    def __init__(
        self,
        dsn: str,
        *,
        pool_min_size: int = 1,
        pool_max_size: int = 10,
        pool_timeout: int | None = None,
    ) -> None:
        super().__init__(
            dsn,
            pool_min_size=pool_min_size,
            pool_max_size=pool_max_size,
            pool_timeout=pool_timeout,
        )
        self._current_checksum: str = ""
        self._teams_cache: list[TeamStats] = []

    @property
    def teams(self) -> list[TeamStats]:
        return self._teams_cache

    async def get_teams(self) -> list[TeamStats]:
        teams = await self.fetch_many(GET_TEAMS_QUERY, return_type=TeamStats)
        self._teams_cache = teams
        return teams

    async def should_update_teams(self) -> bool:
        teams = await self.get_teams()
        teams_checksum = compute_teams_checksum(teams)

        if self._current_checksum == teams_checksum:
            return False

        self._current_checksum = teams_checksum
        return True

    async def update_predictor_task(self, predictor: PredictionService) -> None:
        while True:
            try:
                if await self.should_update_teams():
                    await predictor.update(self.teams, NEW_TEAMS_REASON)

                await asyncio.sleep(1800)
            except asyncio.CancelledError:
                raise
            except Exception:
                log.exception("Failed to run update predictor task loop.")
