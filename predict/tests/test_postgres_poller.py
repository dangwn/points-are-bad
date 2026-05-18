import unittest

from predict.integrations.postgres import PostgresTeamPoller
from predict.model.data import TeamSchema
from predict.services.prediction import PredictionService


class PostgresPollerChecksumTests(unittest.TestCase):
    """Tests for deterministic checksum computation."""

    def test_same_rows_produce_same_checksum(self) -> None:
        rows = [
            TeamSchema(team_name="Brazil", atk_strength=1.6, def_strength=0.7),
            TeamSchema(team_name="England", atk_strength=1.4, def_strength=0.8),
        ]
        h1 = PostgresTeamPoller.compute_checksum(rows)
        h2 = PostgresTeamPoller.compute_checksum(rows)
        self.assertEqual(h1, h2)

    def test_order_independent_checksum(self) -> None:
        a = [
            TeamSchema(team_name="Brazil", atk_strength=1.6, def_strength=0.7),
            TeamSchema(team_name="England", atk_strength=1.4, def_strength=0.8),
        ]
        b = list(reversed(a))
        self.assertEqual(
            PostgresTeamPoller.compute_checksum(a),
            PostgresTeamPoller.compute_checksum(b),
        )

    def test_different_data_produces_different_checksum(self) -> None:
        rows_a = [
            TeamSchema(team_name="Brazil", atk_strength=1.6, def_strength=0.7),
            TeamSchema(team_name="England", atk_strength=1.4, def_strength=0.8),
        ]
        rows_b = [
            TeamSchema(team_name="Brazil", atk_strength=1.6, def_strength=0.7),
            TeamSchema(team_name="England", atk_strength=1.5, def_strength=0.8),
        ]
        self.assertNotEqual(
            PostgresTeamPoller.compute_checksum(rows_a),
            PostgresTeamPoller.compute_checksum(rows_b),
        )


class PostgresPollerRefreshTests(unittest.IsolatedAsyncioTestCase):
    """Tests for the refresh logic using a subclass that stubs DB access."""

    def _make_poller(
        self, teams: list[TeamSchema]
    ) -> tuple["StubPoller", PredictionService]:
        svc = PredictionService()
        poller = StubPoller(service=svc, teams=teams)
        return poller, svc

    async def test_refresh_force_updates_service(self) -> None:
        teams = [
            TeamSchema(team_name="England", atk_strength=1.4, def_strength=0.8),
            TeamSchema(team_name="Brazil", atk_strength=1.6, def_strength=0.7),
        ]
        poller, svc = self._make_poller(teams)

        changed = await poller.refresh(reason="startup", force=True)

        self.assertTrue(changed)
        self.assertTrue(svc.ready)
        self.assertEqual(svc.status().team_count, 2)

    async def test_poll_with_unchanged_data_skips_update(self) -> None:
        teams = [
            TeamSchema(team_name="England", atk_strength=1.4, def_strength=0.8),
            TeamSchema(team_name="Brazil", atk_strength=1.6, def_strength=0.7),
        ]
        poller, svc = self._make_poller(teams)

        await poller.refresh(reason="startup", force=True)
        first_refreshed = svc.status().last_refreshed_at

        changed = await poller.refresh(reason="poll", force=False)

        self.assertFalse(changed)
        self.assertEqual(svc.status().last_refreshed_at, first_refreshed)

    async def test_force_refresh_rebuilds_even_with_unchanged_data(self) -> None:
        teams = [
            TeamSchema(team_name="England", atk_strength=1.4, def_strength=0.8),
            TeamSchema(team_name="Brazil", atk_strength=1.6, def_strength=0.7),
        ]
        poller, svc = self._make_poller(teams)

        await poller.refresh(reason="startup", force=True)
        first_refreshed = svc.status().last_refreshed_at

        changed = await poller.refresh(reason="manual", force=True)

        self.assertTrue(changed)
        self.assertNotEqual(svc.status().last_refreshed_at, first_refreshed)

    async def test_fewer_than_two_teams_records_error(self) -> None:
        teams = [TeamSchema(team_name="Solo", atk_strength=1.0, def_strength=1.0)]
        poller, svc = self._make_poller(teams)

        changed = await poller.refresh(reason="startup", force=True)

        self.assertFalse(changed)
        self.assertFalse(svc.ready)
        self.assertIsNotNone(svc.status().last_error)


class StubPoller(PostgresTeamPoller):
    """Postgres poller with stubbed DB access for unit tests."""

    def __init__(
        self,
        *,
        service: PredictionService,
        teams: list[TeamSchema],
    ) -> None:
        self._service = service
        self._content_hash: str | None = None
        self._teams = teams

    async def fetch_teams(self) -> list[TeamSchema]:
        return self._teams


if __name__ == "__main__":
    unittest.main()
