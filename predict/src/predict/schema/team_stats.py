from typing import Annotated

import msgspec

Team = Annotated[str, msgspec.Meta(min_length=1)]


class TeamStats(msgspec.Struct):
    name: Team
    attack: float
    defense: float

    def __post_init__(self) -> None:
        self.name = self.name.casefold()
        self.attack = max(0.0, self.attack)
        self.defense = max(0.0, self.defense)
