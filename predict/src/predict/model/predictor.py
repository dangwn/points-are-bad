from dataclasses import dataclass

import numpy as np
import numpy.typing as npt
from lru import LRU

from predict.model.xg_provider import XGProvider
from predict.schema.team_stats import Team


@dataclass(eq=True)
class PredictorCacheKey:
    home: Team
    away: Team
    samples: int

    def __hash__(self) -> int:
        return hash((self.home, self.away, self.samples))


class Predictor:
    _provider: XGProvider
    _rng: np.random.Generator
    _grid_size: int

    _cache: LRU

    _mask: npt.NDArray[np.int32]

    def __init__(
        self,
        provider: XGProvider,
        *,
        seed: int = 444,
        grid_size: int = 10,
        cache_size: int = 5,
    ) -> None:
        self._provider = provider
        self._rng = np.random.default_rng(seed)
        self._grid_size = grid_size

        self._cache = LRU(cache_size)

        self.mask = np.fromfunction(
            function=lambda home, away, i, j: np.abs(home - i) + np.abs(away - j),
            shape=(grid_size, grid_size, grid_size, grid_size),
            dtype=np.int32,
        )

    @property
    def team_names(self) -> frozenset[str]:
        return self._provider.teams

    def _sample(self, home: Team, away: Team, n_samples: int) -> npt.NDArray[np.int32]:
        xgs = self._provider.get_xgs(home, away)
        return self._rng.poisson(lam=xgs, size=(n_samples, 2)).astype(np.int32)

    def _generate_probability_grid_from_samples(
        self, samples: npt.NDArray[np.int32]
    ) -> npt.NDArray[np.float32]:
        grid = np.zeros(shape=(self._grid_size, self._grid_size), dtype=np.int32)

        clipped_samples = samples[np.all(samples < self._grid_size, axis=1)]
        if clipped_samples.size == 0:
            return grid

        np.add.at(grid, (clipped_samples[:, 0], clipped_samples[:, 1]), 1)
        return grid / samples.shape[0]

    def _generate_probability_grid_from_teams(
        self, home: Team, away: Team, n_samples: int
    ) -> npt.NDArray[np.float32]:
        key = PredictorCacheKey(home, away, n_samples)

        if key in self._cache:
            return self._cache[key]

        samples = self._sample(home, away, n_samples)
        grid = self._generate_probability_grid_from_samples(samples)

        self._cache[key] = grid
        return grid

    def upsert_provider(self, provider: XGProvider) -> None:
        self._provider = provider
        self._cache.clear()

    def make_prediction(
        self,
        home: Team,
        away: Team,
        *,
        n_samples: int = 100,
    ) -> tuple[int, int]:
        grid = self._generate_probability_grid_from_teams(home, away, n_samples)
        indices = np.unravel_index(
            np.random.choice(grid.size, p=grid.flatten() / grid.sum()), grid.shape
        )
        return int(indices[0]), int(indices[1])

    def get_best_ev_prediction(
        self,
        home: Team,
        away: Team,
        *,
        n_samples: int = 100,
    ) -> tuple[int, int]:
        grid = self._generate_probability_grid_from_teams(home, away, n_samples)
        expected_points_grid = np.multiply(self.mask, grid).sum(
            axis=(2, 3), dtype=np.float64
        )

        indices = np.unravel_index(
            indices=np.argmin(a=expected_points_grid, axis=None),
            shape=expected_points_grid.shape,
        )
        return int(indices[0]), int(indices[1])
