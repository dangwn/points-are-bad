import numpy as np
import pytest
from predict.model.xg_provider import XGProvider
from predict.schema.team_stats import TeamStats


def test_from_iterable_registers_teams(
    provider: XGProvider, teams: list[TeamStats]
) -> None:
    assert provider.teams == frozenset(t.name for t in teams)


def test_get_xgs_returns_two_values(provider: XGProvider) -> None:
    xgs = provider.get_xgs("team a", "team b")
    assert xgs.shape == (2,)
    assert np.all(xgs > 0)


def test_get_xgs_unknown_team_raises(provider: XGProvider) -> None:
    with pytest.raises(KeyError):
        provider.get_xgs("team a", "nonexistent")


def test_get_xgs_is_case_insensitive(provider: XGProvider) -> None:
    xgs_lower = provider.get_xgs("team a", "team b")
    xgs_upper = provider.get_xgs("Team A", "Team B")
    np.testing.assert_array_equal(xgs_lower, xgs_upper)


def test_mean_def_strength(provider: XGProvider, teams: list[TeamStats]) -> None:
    expected = np.mean([t.defense for t in teams], dtype=np.float32)
    assert provider.mean_def_strength == pytest.approx(expected)


def test_empty_provider_has_no_teams() -> None:
    provider = XGProvider({})
    assert provider.teams == frozenset()
