import unittest
from datetime import UTC, datetime

from litestar.testing import TestClient
from predict.api.app import create_test_app
from predict.services.go_auth import (
    AuthenticatedUser,
    UnauthorizedError,
    UpstreamAuthError,
)
from predict.services.prediction import PredictionStatus, PredictorNotReadyError


class StubAuthClient:
    def __init__(self, *, upstream_error: bool = False) -> None:
        self._upstream_error = upstream_error

    async def validate_admin_token(
        self,
        authorization_header: str | None,
    ) -> AuthenticatedUser:
        if self._upstream_error:
            raise UpstreamAuthError("Go auth unavailable")
        if authorization_header != "admin-token":
            raise UnauthorizedError("Admin authorization is required.")
        return AuthenticatedUser(username="admin", is_admin=True)


class StubService:
    """Mimics PredictionService for route-level tests."""

    def __init__(self) -> None:
        now = datetime.now(tz=UTC)
        self._ready = True
        self._team_names: tuple[str, ...] = ("Brazil", "England")
        self._last_checked_at = now
        self._last_refreshed_at = now
        self._last_refresh_reason: str | None = "startup"
        self._last_error: str | None = None
        self.predict_calls: list[tuple[str, str, int, bool]] = []
        self.raise_not_ready = False

    @property
    def ready(self) -> bool:
        return self._ready

    def status(self) -> PredictionStatus:
        return PredictionStatus(
            ready=self._ready,
            team_count=len(self._team_names),
            team_names=self._team_names,
            last_checked_at=self._last_checked_at,
            last_refreshed_at=self._last_refreshed_at,
            last_refresh_reason=self._last_refresh_reason,
            last_error=self._last_error,
        )

    async def predict(
        self,
        *,
        home_team: str,
        away_team: str,
        n_sims: int,
        use_best_ev: bool,
    ) -> tuple[int, int]:
        if self.raise_not_ready:
            raise PredictorNotReadyError("Predictor is not ready.")
        self.predict_calls.append((home_team, away_team, n_sims, use_best_ev))
        return (2, 1)


class StubPoller:
    """Mimics PostgresTeamPoller for route-level tests."""

    def __init__(self, *, service: StubService) -> None:
        self._service = service
        self.refresh_calls: list[tuple[str, bool]] = []

    async def refresh(self, *, reason: str, force: bool = False) -> bool:
        self.refresh_calls.append((reason, force))
        now = datetime.now(tz=UTC)
        self._service._last_refreshed_at = now
        self._service._last_checked_at = now
        self._service._last_refresh_reason = reason
        return True


class PredictRoutesTests(unittest.TestCase):
    def _build_client(
        self,
        *,
        service: StubService | None = None,
        auth_client: StubAuthClient | None = None,
    ) -> tuple[TestClient, StubService, StubPoller]:
        svc = service or StubService()
        poller = StubPoller(service=svc)
        app = create_test_app(
            service=svc,
            auth_client=auth_client or StubAuthClient(),
            poller=poller,
        )
        return TestClient(app=app), svc, poller

    def test_healthz_responds_healthy(self) -> None:
        client, _, _ = self._build_client()
        with client:
            response = client.get("/healthz")
        self.assertEqual(response.status_code, 200)
        self.assertEqual(response.json()["status"], "ok")
        self.assertTrue(response.json()["ready"])

    def test_predict_status_returns_metadata_for_admin(self) -> None:
        client, _, _ = self._build_client()
        with client:
            response = client.get(
                "/predict/status",
                headers={"Authorization": "admin-token"},
            )
        self.assertEqual(response.status_code, 200)
        payload = response.json()
        self.assertTrue(payload["ready"])
        self.assertEqual(payload["team_count"], 2)
        self.assertEqual(payload["team_names"], ["Brazil", "England"])

    def test_refresh_triggers_manual_force_refresh(self) -> None:
        client, _, poller = self._build_client()
        with client:
            response = client.post(
                "/predict/refresh",
                headers={"Authorization": "admin-token"},
            )
        self.assertEqual(response.status_code, 200)
        self.assertEqual(poller.refresh_calls, [("manual", True)])
        self.assertEqual(response.json()["last_refresh_reason"], "manual")

    def test_predict_returns_score_payload(self) -> None:
        client, svc, _ = self._build_client()
        with client:
            response = client.post(
                "/predict",
                headers={"Authorization": "admin-token"},
                json={
                    "home_team": "England",
                    "away_team": "Brazil",
                    "n_sims": 250,
                    "use_best_ev": False,
                },
            )
        self.assertEqual(response.status_code, 200)
        self.assertEqual(svc.predict_calls, [("England", "Brazil", 250, False)])
        self.assertEqual(response.json()["home_score"], 2)
        self.assertEqual(response.json()["away_score"], 1)

    def test_predict_rejects_same_team_payload(self) -> None:
        client, _, _ = self._build_client()
        with client:
            response = client.post(
                "/predict",
                headers={"Authorization": "admin-token"},
                json={
                    "home_team": "England",
                    "away_team": "england",
                    "n_sims": 100,
                    "use_best_ev": False,
                },
            )
        self.assertEqual(response.status_code, 400)

    def test_predict_rejects_invalid_n_sims(self) -> None:
        client, _, _ = self._build_client()
        with client:
            response = client.post(
                "/predict",
                headers={"Authorization": "admin-token"},
                json={
                    "home_team": "England",
                    "away_team": "Brazil",
                    "n_sims": 0,
                    "use_best_ev": False,
                },
            )
        self.assertEqual(response.status_code, 400)

    def test_admin_routes_require_authorization(self) -> None:
        client, _, _ = self._build_client()
        with client:
            status_response = client.get("/predict/status")
            refresh_response = client.post("/predict/refresh")
        self.assertEqual(status_response.status_code, 401)
        self.assertEqual(refresh_response.status_code, 401)

    def test_predict_returns_conflict_when_not_ready(self) -> None:
        svc = StubService()
        svc.raise_not_ready = True
        client, _, _ = self._build_client(service=svc)
        with client:
            response = client.post(
                "/predict",
                headers={"Authorization": "admin-token"},
                json={
                    "home_team": "England",
                    "away_team": "Brazil",
                    "n_sims": 100,
                    "use_best_ev": False,
                },
            )
        self.assertEqual(response.status_code, 409)


if __name__ == "__main__":
    unittest.main()
