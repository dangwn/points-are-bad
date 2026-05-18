import pytest
from predict.model.predictor import Predictor
from predict.model.xg_provider import XGProvider
from predict.schema.team_stats import TeamStats


@pytest.fixture
def team_a() -> TeamStats:
    return TeamStats(name="Team A", attack=1.5, defense=1.2)


@pytest.fixture
def team_b() -> TeamStats:
    return TeamStats(name="Team B", attack=1.0, defense=0.8)


@pytest.fixture
def team_c() -> TeamStats:
    return TeamStats(name="Team C", attack=0.7, defense=1.5)


@pytest.fixture
def teams(team_a: TeamStats, team_b: TeamStats, team_c: TeamStats) -> list[TeamStats]:
    return [team_a, team_b, team_c]


@pytest.fixture
def provider(teams: list[TeamStats]) -> XGProvider:
    return XGProvider.from_iterable(teams)


@pytest.fixture
def predictor(provider: XGProvider) -> Predictor:
    return Predictor(provider, seed=42)
