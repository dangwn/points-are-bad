from __future__ import annotations

from typing import cast

from litestar import Request, get, post
from litestar.exceptions import HTTPException

from predict.api.schemas import (
    HealthResponse,
    PredictRequest,
    PredictResponse,
    PredictStatusResponse,
    status_to_response,
)
from predict.integrations.postgres import PostgresClientError, PostgresTeamPoller
from predict.services.go_auth import GoAuthClient, UnauthorizedError, UpstreamAuthError
from predict.services.prediction import PredictionService, PredictorNotReadyError

# ------------------------------------------------------------------
# Dependency helpers
# ------------------------------------------------------------------


def _get_service(request: Request) -> PredictionService:
    svc = getattr(request.app.state, "prediction_service", None)
    if svc is None:
        raise HTTPException(status_code=503, detail="Prediction service unavailable.")
    return cast(PredictionService, svc)


def _get_auth_client(request: Request) -> GoAuthClient:
    client = getattr(request.app.state, "auth_client", None)
    if client is None:
        raise HTTPException(status_code=503, detail="Auth client unavailable.")
    return cast(GoAuthClient, client)


def _get_poller(request: Request) -> PostgresTeamPoller:
    poller = getattr(request.app.state, "team_poller", None)
    if poller is None:
        raise HTTPException(status_code=503, detail="Team poller unavailable.")
    return cast(PostgresTeamPoller, poller)


async def _require_admin(request: Request) -> None:
    auth_client = _get_auth_client(request)
    token = request.headers.get("Authorization")
    try:
        await auth_client.validate_admin_token(token)
    except UnauthorizedError as exc:
        raise HTTPException(status_code=401, detail=str(exc)) from exc
    except UpstreamAuthError as exc:
        raise HTTPException(status_code=502, detail=str(exc)) from exc


# ------------------------------------------------------------------
# Route handlers
# ------------------------------------------------------------------


@get("/healthz")
async def healthz(request: Request) -> HealthResponse:
    service = _get_service(request)
    return HealthResponse(status="ok", ready=service.ready)


@get("/predict/status")
async def predict_status(request: Request) -> PredictStatusResponse:
    await _require_admin(request)
    service = _get_service(request)
    return status_to_response(service.status())


@post("/predict/refresh", status_code=200)
async def refresh_predictor(request: Request) -> PredictStatusResponse:
    await _require_admin(request)
    poller = _get_poller(request)
    service = _get_service(request)

    try:
        await poller.refresh(reason="manual", force=True)
    except PostgresClientError as exc:
        raise HTTPException(status_code=503, detail=str(exc)) from exc

    return status_to_response(service.status())


@post("/predict", status_code=200)
async def predict(request: Request, data: PredictRequest) -> PredictResponse:
    await _require_admin(request)

    if data.home_team.casefold() == data.away_team.casefold():
        raise HTTPException(
            status_code=400,
            detail="Home and away teams must be different.",
        )

    service = _get_service(request)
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
