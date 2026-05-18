from __future__ import annotations

from litestar import Request, get, post
from litestar.exceptions import HTTPException

from predict.integrations.postgres.teams_client import TeamsClient
from predict.schema.request import PredictRequest
from predict.schema.response import HealthResponse, PredictResponse
from predict.schema.status import PredictionStatus
from predict.services.prediction import PredictionService, PredictorNotReadyError

MANUAL_TEAMS_UPDATE = "Teams updated due to manual request."


@get("/healthz")
async def healthz(service: PredictionService) -> HealthResponse:
    return HealthResponse(status="ok", ready=service.ready)


@get("/predict/status")
async def predict_status(service: PredictionService) -> PredictionStatus:
    return service.status


@post("/predict/refresh", status_code=200)
async def refresh_predictor(
    teams_client: TeamsClient, service: PredictionService
) -> PredictionStatus:
    try:
        teams = await teams_client.get_teams()
        await service.update(teams, MANUAL_TEAMS_UPDATE)
    except Exception as exc:
        raise HTTPException(status_code=503, detail=str(exc)) from exc

    return service.status


@post("/predict", status_code=200)
async def predict(data: PredictRequest, service: PredictionService) -> PredictResponse:
    if data.home_team == data.away_team:
        raise HTTPException(
            status_code=400,
            detail="Home and away teams must be different.",
        )

    try:
        home_score, away_score = await service.predict(
            home_team=data.home_team,
            away_team=data.away_team,
            n_sims=data.n_sims,
            use_best_ev=data.use_best_ev,
        )
    except PredictorNotReadyError as exc:
        raise HTTPException(status_code=409, detail=str(exc)) from exc
    except KeyError as exc:
        raise HTTPException(status_code=400, detail="Unknown team selected.") from exc

    return PredictResponse(
        home_team=data.home_team,
        away_team=data.away_team,
        home_score=home_score,
        away_score=away_score,
    )


ROUTE_HANDLERS = [healthz, predict_status, refresh_predictor, predict]
