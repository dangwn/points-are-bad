from litestar.datastructures import State

from predict.integrations.postgres.teams_client import TeamsClient
from predict.services import PollingService
from predict.services.prediction import PredictionService


class AppState(State):
    teams_client: TeamsClient
    predictor: PredictionService
    polling_service: PollingService


def provide_teams_client(state: AppState) -> TeamsClient:
    return state.teams_client


def provide_prediction_service(state: AppState) -> PredictionService:
    return state.predictor
