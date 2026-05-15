from __future__ import annotations

from dataclasses import dataclass

import numpy as np

Team = str


@dataclass
class Strengths:
    attack: np.float32
    defense: np.float32
