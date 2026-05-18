from collections.abc import Iterable, Mapping
from functools import cached_property
from types import MappingProxyType
from typing import Self

import numpy as np

from predict.schema import Team, TeamStats


class XGProvider:
    _registry: MappingProxyType[Team, TeamStats]

    def __init__(self, teams: Mapping[Team, TeamStats]) -> None:
        self._registry = MappingProxyType(teams)

    @classmethod
    def from_iterable(cls, teams: Iterable[TeamStats]) -> Self:
        return cls(teams={t.name: t for t in teams})

    @cached_property
    def teams(self) -> frozenset[Team]:
        return frozenset(self._registry.keys())

    @cached_property
    def mean_def_strength(self) -> np.float32:
        return np.mean(
            np.fromiter((s.defense for s in self._registry.values()), dtype=np.float32),
            dtype=np.float32,
        )

    def _calc_atk_xg(self, attack: Team, defence: Team) -> np.float32:
        return np.float32(self._registry[attack].attack) * (
            np.float32(self._registry[defence].defense) / self.mean_def_strength
        )

    def get_xgs(
        self, home: Team, away: Team
    ) -> np.ndarray[tuple[int, int], np.dtype[np.float32]]:
        home = home.lower()
        away = away.lower()

        for team in home, away:
            if team not in self._registry:
                msg = f"Team {team} not found in team registry."
                raise KeyError(msg)

        return np.array((self._calc_atk_xg(home, away), self._calc_atk_xg(away, home)))
