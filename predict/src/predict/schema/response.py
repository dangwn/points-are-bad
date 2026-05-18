import msgspec


class HealthResponse(msgspec.Struct):
    status: str
    ready: bool


class PredictResponse(msgspec.Struct):
    home_team: str
    away_team: str
    home_score: int
    away_score: int
