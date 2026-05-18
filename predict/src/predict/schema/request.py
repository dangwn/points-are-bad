from typing import Annotated

import msgspec

from predict.schema.team_stats import Team


class PredictRequest(msgspec.Struct):
    home_team: Team
    away_team: Team
    n_sims: Annotated[int, msgspec.Meta(ge=1)] = 100
    use_best_ev: bool = False

    def __post_init__(self) -> None:
        self.home_team = self.home_team.casefold()
        self.away_team = self.away_team.casefold()
