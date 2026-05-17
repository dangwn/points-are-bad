import unittest
from unittest.mock import patch

from predict.streamlit_app import (
    InsufficientTeamDataError,
    format_prediction,
    prediction_blocker_message,
    predict_score,
    refresh_predictor_data,
    team_names_from_rows,
    validate_team_selection,
)


class StubPredictor:
    def __init__(self) -> None:
        self.last_call: tuple[str, str, str, int] | None = None

    def make_prediction(self, home: str, away: str, *, n_samples: int) -> tuple[int, int]:
        self.last_call = ("make", home, away, n_samples)
        return (2, 1)

    def get_best_ev_prediction(
        self, home: str, away: str, *, n_samples: int
    ) -> tuple[int, int]:
        self.last_call = ("best_ev", home, away, n_samples)
        return (1, 0)


class StreamlitAppTests(unittest.TestCase):
    def test_team_names_from_rows_dedupes_and_sorts(self) -> None:
        rows = [
            {"team_name": "Brazil", "atk_strength": 1.0, "def_strength": 1.0},
            {"team_name": " england ", "atk_strength": 1.0, "def_strength": 1.0},
            {"team_name": "Brazil", "atk_strength": 1.1, "def_strength": 0.9},
        ]

        names = team_names_from_rows(rows)

        self.assertEqual(names, ["Brazil", "england"])

    def test_prediction_blocker_message_requires_auth(self) -> None:
        blocker = prediction_blocker_message(access_token="", team_names=["A", "B"], predictor=object())
        self.assertEqual(blocker, "Log in as an admin to use predictions.")

    def test_prediction_blocker_message_requires_two_teams(self) -> None:
        blocker = prediction_blocker_message(access_token="token", team_names=["A"], predictor=object())
        self.assertEqual(
            blocker,
            "At least two teams are required to make a prediction. Refresh team data after teams are loaded.",
        )

    @patch("predict.streamlit_app.fetch_admin_teams")
    def test_refresh_predictor_data_returns_predictor_and_teams(self, fetch_admin_teams_mock) -> None:
        fetch_admin_teams_mock.return_value = [
            {"team_name": "England", "atk_strength": 1.4, "def_strength": 0.8},
            {"team_name": "Brazil", "atk_strength": 1.5, "def_strength": 0.7},
        ]

        predictor, names = refresh_predictor_data(base_url="http://localhost:8000", access_token="token")

        self.assertEqual(names, ["Brazil", "England"])
        self.assertIn("england", predictor._provider.teams)
        self.assertIn("brazil", predictor._provider.teams)

    @patch("predict.streamlit_app.fetch_admin_teams")
    def test_refresh_predictor_data_requires_at_least_two_teams(self, fetch_admin_teams_mock) -> None:
        fetch_admin_teams_mock.return_value = [
            {"team_name": "England", "atk_strength": 1.4, "def_strength": 0.8}
        ]

        with self.assertRaises(InsufficientTeamDataError):
            refresh_predictor_data(base_url="http://localhost:8000", access_token="token")

    def test_validate_team_selection_with_different_teams_is_valid(self) -> None:
        error = validate_team_selection("England", "Brazil")
        self.assertIsNone(error)

    def test_validate_team_selection_with_same_team_is_invalid(self) -> None:
        error = validate_team_selection("England", "england")
        self.assertEqual(error, "Home and away teams must be different.")

    def test_predict_score_uses_standard_prediction_when_best_ev_false(self) -> None:
        predictor = StubPredictor()

        score = predict_score(
            predictor=predictor, home="England", away="Brazil", n_sims=250, use_best_ev=False
        )

        self.assertEqual(score, (2, 1))
        self.assertEqual(predictor.last_call, ("make", "England", "Brazil", 250))

    def test_predict_score_uses_best_ev_prediction_when_best_ev_true(self) -> None:
        predictor = StubPredictor()

        score = predict_score(
            predictor=predictor, home="England", away="Brazil", n_sims=250, use_best_ev=True
        )

        self.assertEqual(score, (1, 0))
        self.assertEqual(predictor.last_call, ("best_ev", "England", "Brazil", 250))

    def test_predict_score_casts_samples_to_int(self) -> None:
        predictor = StubPredictor()

        predict_score(
            predictor=predictor,
            home="England",
            away="Brazil",
            n_sims=25.0,
            use_best_ev=False,
        )

        self.assertEqual(predictor.last_call, ("make", "England", "Brazil", 25))

    def test_format_prediction_message(self) -> None:
        result = format_prediction("England", "Brazil", (0, 0))
        self.assertEqual(result, "Predicted score: England 0 - 0 Brazil")


if __name__ == "__main__":
    unittest.main()
