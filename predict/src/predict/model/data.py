from pathlib import Path
from types import MappingProxyType

import numpy as np
import pandas as pd
import pandera.pandas as pa
from pandera.typing import DataFrame

from predict.model.models import Strengths, Team


class TeamSchema(pa.DataFrameModel):
    team_name: str
    atk_strength: np.float32 = pa.Field(ge=0, coerce=True)
    def_strength: np.float32 = pa.Field(ge=0, coerce=True)


@pa.check_types
def load_data(pth: Path) -> DataFrame[TeamSchema]:
    return pd.read_csv(pth)  # type: ignore


def create_registry(pth: Path) -> MappingProxyType[Team, Strengths]:
    data = load_data(pth)
    return MappingProxyType(
        {
            row["team_name"]: Strengths(row["atk_strength"], row["def_strength"])
            for _, row in data.iterrows()
        }
    )
