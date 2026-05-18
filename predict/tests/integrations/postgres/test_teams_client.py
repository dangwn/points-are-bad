import pytest
from predict.integrations.postgres.teams_client import compute_teams_checksum
from predict.schema.team_stats import TeamStats


@pytest.fixture
def checksum_teams() -> list[TeamStats]:
    return [
        TeamStats(name="alpha", attack=1.0, defense=1.0),
        TeamStats(name="beta", attack=2.0, defense=0.5),
    ]


def test_checksum_deterministic(checksum_teams: list[TeamStats]) -> None:
    c1 = compute_teams_checksum(checksum_teams)
    c2 = compute_teams_checksum(checksum_teams)
    assert c1 == c2


def test_checksum_order_independent(checksum_teams: list[TeamStats]) -> None:
    c1 = compute_teams_checksum(checksum_teams)
    c2 = compute_teams_checksum(list(reversed(checksum_teams)))
    assert c1 == c2


def test_checksum_changes_on_different_data(checksum_teams: list[TeamStats]) -> None:
    c1 = compute_teams_checksum(checksum_teams)
    modified = [
        TeamStats(name="alpha", attack=1.0, defense=1.0),
        TeamStats(name="beta", attack=2.0, defense=0.6),
    ]
    c2 = compute_teams_checksum(modified)
    assert c1 != c2


def test_checksum_duplicate_names_raises() -> None:
    teams = [
        TeamStats(name="same", attack=1.0, defense=1.0),
        TeamStats(name="same", attack=2.0, defense=2.0),
    ]
    with pytest.raises(ValueError):
        compute_teams_checksum(teams)
