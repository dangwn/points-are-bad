import pytest
from predict.integrations.postgres.teams_client import (
    TeamsClient,
    compute_teams_checksum,
)
from predict.schema.team_stats import TeamStats


@pytest.fixture
def checksum_teams() -> list[TeamStats]:
    return [
        TeamStats(name="alpha", attack=1.0, defense=1.0),
        TeamStats(name="beta", attack=2.0, defense=0.5),
    ]


@pytest.fixture
def teams_client() -> TeamsClient:
    return TeamsClient("postgresql://fake:fake@localhost/fake")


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


def test_should_update_from_rows_true_on_first_seen_checksum(
    teams_client: TeamsClient, checksum_teams: list[TeamStats]
) -> None:
    assert teams_client.should_update_teams_from_rows(checksum_teams) is True


def test_should_update_from_rows_false_for_identical_payload(
    teams_client: TeamsClient, checksum_teams: list[TeamStats]
) -> None:
    teams_client.should_update_teams_from_rows(checksum_teams)
    assert teams_client.should_update_teams_from_rows(checksum_teams) is False


def test_should_update_from_rows_true_when_team_data_changes(
    teams_client: TeamsClient, checksum_teams: list[TeamStats]
) -> None:
    teams_client.should_update_teams_from_rows(checksum_teams)
    modified = [
        TeamStats(name="alpha", attack=1.0, defense=1.0),
        TeamStats(name="beta", attack=2.0, defense=0.6),
    ]
    assert teams_client.should_update_teams_from_rows(modified) is True


def test_should_update_from_rows_updates_cache(
    teams_client: TeamsClient, checksum_teams: list[TeamStats]
) -> None:
    teams_client.should_update_teams_from_rows(checksum_teams)
    assert teams_client.teams == checksum_teams
