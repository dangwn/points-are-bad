import asyncio
from collections.abc import AsyncGenerator
from contextlib import asynccontextmanager
from typing import cast

from litestar import Litestar

from predict.api.state import AppState
from predict.integrations.postgres.teams_client import TeamsClient
from predict.services.prediction import PredictionService
from predict.settings import get_settings


@asynccontextmanager
async def app_lifespan(app: Litestar) -> AsyncGenerator[None, None]:
    state = cast(AppState, app.state)
    settings = get_settings()
    teams_client = TeamsClient(settings.SQL_DSN)
    predictor = PredictionService()

    state.teams_client = teams_client
    state.predictor = predictor

    await state.teams_client.open()

    polling_task = asyncio.create_task(
        state.teams_client.update_predictor_task(state.predictor),
        name="teams-polling-task",
    )
    state.polling_task = polling_task

    try:
        yield
    finally:
        try:
            polling_task.cancel()
            await polling_task
        except asyncio.CancelledError:
            pass

        await state.teams_client.close()
