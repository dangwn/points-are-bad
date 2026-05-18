import unittest
from typing import cast

from predict.model.data import TeamSchema
from predict.model.predictor import Predictor
from predict.model.xg_provider import XGProvider
from predict.services.prediction import PredictionService, PredictorNotReadyError


def _two_teams() -> tuple[XGProvider, tuple[str, ...]]:
    rows = [
        TeamSchema(team_name="England", atk_strength=1.4, def_strength=0.8),
        TeamSchema(team_name="Brazil", atk_strength=1.6, def_strength=0.7),
    ]
    provider = XGProvider.from_rows(rows)
    names = tuple(sorted({r.team_name for r in rows}, key=str.casefold))
    return provider, names


class StubPredictor:
    """Deterministic predictor stub for verifying dispatch."""

    def __init__(self) -> None:
        self.make_prediction_calls: list[tuple[str, str, int]] = []
        self.best_ev_calls: list[tuple[str, str, int]] = []

    def make_prediction(
        self, home: str, away: str, *, n_samples: int = 100
    ) -> tuple[int, int]:
        self.make_prediction_calls.append((home, away, n_samples))
        return (2, 1)

    def get_best_ev_prediction(
        self, home: str, away: str, *, n_samples: int = 100
    ) -> tuple[int, int]:
        self.best_ev_calls.append((home, away, n_samples))
        return (1, 0)


class PredictionServiceTests(unittest.IsolatedAsyncioTestCase):
    async def test_update_marks_ready(self) -> None:
        svc = PredictionService()
        provider, names = _two_teams()

        await svc.update(provider=provider, team_names=names, reason="startup")

        status = svc.status()
        self.assertTrue(status.ready)
        self.assertEqual(status.team_count, 2)
        self.assertEqual(list(status.team_names), ["Brazil", "England"])
        self.assertEqual(status.last_refresh_reason, "startup")
        self.assertIsNone(status.last_error)

    async def test_predict_before_ready_raises_error(self) -> None:
        svc = PredictionService()

        with self.assertRaises(PredictorNotReadyError):
            await svc.predict(
                home_team="England",
                away_team="Brazil",
                n_sims=100,
                use_best_ev=False,
            )

    async def test_predict_dispatches_to_standard_and_best_ev(self) -> None:
        svc = PredictionService()
        provider, names = _two_teams()
        await svc.update(provider=provider, team_names=names, reason="startup")

        stub = StubPredictor()
        svc._predictor = cast(Predictor, stub)

        standard = await svc.predict(
            home_team="England", away_team="Brazil", n_sims=150, use_best_ev=False
        )
        best_ev = await svc.predict(
            home_team="England", away_team="Brazil", n_sims=150, use_best_ev=True
        )

        self.assertEqual(standard, (2, 1))
        self.assertEqual(best_ev, (1, 0))
        self.assertEqual(stub.make_prediction_calls, [("England", "Brazil", 150)])
        self.assertEqual(stub.best_ev_calls, [("England", "Brazil", 150)])

    async def test_record_check_updates_timestamp(self) -> None:
        svc = PredictionService()
        self.assertIsNone(svc.status().last_checked_at)

        svc.record_check()

        self.assertIsNotNone(svc.status().last_checked_at)

    async def test_record_error_sets_last_error(self) -> None:
        svc = PredictionService()

        svc.record_error("boom")

        self.assertEqual(svc.status().last_error, "boom")

    async def test_update_clears_previous_error(self) -> None:
        svc = PredictionService()
        svc.record_error("old error")

        provider, names = _two_teams()
        await svc.update(provider=provider, team_names=names, reason="poll")

        self.assertIsNone(svc.status().last_error)


if __name__ == "__main__":
    unittest.main()
