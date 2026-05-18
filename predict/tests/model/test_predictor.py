import pytest
from predict.model.predictor import Predictor
from predict.model.xg_provider import XGProvider
from predict.schema.team_stats import TeamStats


def test_team_names_from_provider(predictor: Predictor, teams: list[TeamStats]) -> None:
    assert predictor.team_names == frozenset(t.name for t in teams)


def test_make_prediction_returns_non_negative_ints(predictor: Predictor) -> None:
    home, away = predictor.make_prediction("team a", "team b", n_samples=1000)
    assert isinstance(home, int)
    assert isinstance(away, int)
    assert home >= 0
    assert away >= 0


def test_get_best_ev_prediction_returns_non_negative_ints(
    predictor: Predictor,
) -> None:
    home, away = predictor.get_best_ev_prediction("team a", "team b", n_samples=1000)
    assert isinstance(home, int)
    assert isinstance(away, int)
    assert home >= 0
    assert away >= 0


def test_make_prediction_unknown_team_raises(predictor: Predictor) -> None:
    with pytest.raises(KeyError):
        predictor.make_prediction("team a", "unknown", n_samples=100)


def test_upsert_provider_changes_teams(predictor: Predictor) -> None:
    new_teams = [
        TeamStats(name="x", attack=1.0, defense=1.0),
        TeamStats(name="y", attack=1.0, defense=1.0),
    ]
    new_provider = XGProvider.from_iterable(new_teams)
    predictor.upsert_provider(new_provider)
    assert predictor.team_names == frozenset({"x", "y"})


def test_upsert_provider_clears_cache(predictor: Predictor) -> None:
    predictor.make_prediction("team a", "team b", n_samples=100)
    assert len(predictor._cache) > 0

    new_provider = XGProvider.from_iterable(
        [
            TeamStats(name="team a", attack=2.0, defense=2.0),
            TeamStats(name="team b", attack=2.0, defense=2.0),
        ]
    )
    predictor.upsert_provider(new_provider)
    assert len(predictor._cache) == 0


def test_predictions_within_grid_size() -> None:
    teams = [
        TeamStats(name="a", attack=3.0, defense=1.0),
        TeamStats(name="b", attack=3.0, defense=1.0),
    ]
    provider = XGProvider.from_iterable(teams)
    predictor = Predictor(provider, seed=99, grid_size=10)

    for _ in range(50):
        home, away = predictor.make_prediction("a", "b", n_samples=500)
        assert 0 <= home < 10
        assert 0 <= away < 10
