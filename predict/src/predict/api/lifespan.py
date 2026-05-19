from collections.abc import AsyncGenerator
from contextlib import asynccontextmanager
from logging import getLogger
from typing import cast

from litestar import Litestar

from predict.api.state import AppState
from predict.integrations.postgres.teams_client import (
    GET_TEAMS_QUERY,
    NEW_TEAMS_REASON,
    TeamsClient,
)
from predict.integrations.rabbitmq import RabbitMQProducer
from predict.schema import TeamStats, UpcomingMatch
from predict.services import PollingService
from predict.services.prediction import PredictionService
from predict.settings import get_settings

log = getLogger(__name__)

GET_UPCOMING_MATCHES_QUERY = (
    "SELECT match_id, match_datetime_utc, home, away "
    "FROM matches "
    "WHERE match_datetime_utc >= NOW() "
    "ORDER BY match_datetime_utc ASC"
)


@asynccontextmanager
async def app_lifespan(app: Litestar) -> AsyncGenerator[None, None]:
    state = cast(AppState, app.state)
    settings = get_settings()

    teams_client = TeamsClient(settings.SQL_DSN)
    rabbitmq_producer = RabbitMQProducer(url=settings.RABBITMQ_URL)
    predictor = PredictionService()
    polling_service = PollingService(
        postgres_client=teams_client,
        rabbitmq_producer=rabbitmq_producer,
    )

    state.teams_client = teams_client
    state.predictor = predictor
    state.polling_service = polling_service

    await teams_client.open()

    async def teams_callback(rows: list[TeamStats]) -> None:
        if teams_client.should_update_teams_from_rows(rows):
            await predictor.update(rows, NEW_TEAMS_REASON)

    async def upcoming_matches_callback(rows: list[UpcomingMatch]) -> None:
        log.debug("Polled %d upcoming match(es)", len(rows))

    polling_service.add_task(
        query=GET_TEAMS_QUERY,
        return_type=TeamStats,
        callback=teams_callback,
        cadence_seconds=settings.DB_POLL_INTERVAL_SECONDS,
        name="teams-polling",
    )
    polling_service.add_task(
        query=GET_UPCOMING_MATCHES_QUERY,
        return_type=UpcomingMatch,
        callback=upcoming_matches_callback,
        cadence_seconds=settings.DB_POLL_INTERVAL_SECONDS,
        name="upcoming-matches-polling",
    )

    await polling_service.start()

    try:
        yield
    finally:
        await polling_service.stop()
        await teams_client.close()
