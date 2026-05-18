from collections.abc import Iterable, Mapping
from functools import cached_property
from pathlib import Path
from types import MappingProxyType
from typing import Self

import numpy as np

from predict.model.data import TeamSchema, create_registry
from predict.model.models import Strengths, Team


class XGProvider:
    _registry: MappingProxyType[Team, Strengths]

    def __init__(self, teams: Mapping[Team, Strengths]) -> None:
        self._registry = MappingProxyType(
            {name.lower(): strength for name, strength in teams.items()}
        )

    @classmethod
    def from_file(cls, pth: Path) -> Self:
        teams = create_registry(pth)
        return cls(teams=teams)

    @classmethod
    def from_rows(cls, rows: Iterable[TeamSchema]) -> Self:
        teams: dict[Team, Strengths] = {}

        for row in rows:
            attack = np.float32(row.atk_strength)
            defense = np.float32(row.def_strength)

            if attack < 0:
                raise ValueError("atk_strength must be >= 0.")
            if defense < 0:
                raise ValueError("def_strength must be >= 0.")

            teams[row.team_name] = Strengths(attack=attack, defense=defense)

        return cls(teams=teams)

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
        return self._registry[attack].attack * (
            self._registry[defence].defense / self.mean_def_strength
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
