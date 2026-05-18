from pathlib import Path
from types import MappingProxyType

import numpy as np
import pandas as pd
from pydantic import BaseModel, Field, field_validator

from predict.model.models import Strengths, Team


class TeamSchema(BaseModel):
    team_name: str
    atk_strength: float = Field(ge=0)
    def_strength: float = Field(ge=0)

    @field_validator("team_name")
    @classmethod
    def _validate_team_name(cls, value: str) -> str:
        normalized = value.strip()
        if normalized == "":
            raise ValueError("team_name must be non-empty")
        return normalized


def load_data(pth: Path) -> list[TeamSchema]:
    frame = pd.read_csv(pth)
    return [TeamSchema.model_validate(row) for row in frame.to_dict(orient="records")]


def create_registry(pth: Path) -> MappingProxyType[Team, Strengths]:
    data = load_data(pth)
    return MappingProxyType(
        {
            row.team_name: Strengths(
                attack=np.float32(row.atk_strength),
                defense=np.float32(row.def_strength),
            )
            for row in data
        }
    )
