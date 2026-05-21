from collections.abc import AsyncGenerator
from contextlib import asynccontextmanager
from datetime import UTC, datetime
from logging import getLogger
from typing import cast
from zoneinfo import ZoneInfo

from litestar import Litestar

from predict.api.state import AppState
from predict.integrations.postgres.teams_client import (
    GET_TEAMS_QUERY,
    NEW_TEAMS_REASON,
    TeamsClient,
)
from predict.integrations.rabbitmq import RabbitMQProducer
from predict.schema import OutgoingMessage, TeamStats, UpcomingMatch
from predict.services import PollingService
from predict.services.prediction import PredictionService
from predict.settings import get_settings

log = getLogger(__name__)

GET_UPCOMING_MATCHES_QUERY = (
    "SELECT match_id, match_datetime_utc, home, away "
    "FROM matches "
    "WHERE match_datetime_utc >= NOW() "
    "AND match_datetime_utc < NOW() + interval '24 hours' "
    "ORDER BY match_datetime_utc ASC"
)

_LONDON_TZ = ZoneInfo("Europe/London")


def format_match_notification(matches: list[UpcomingMatch]) -> str:
    lines = ["Upcoming matches in the next 24 hours:", ""]
    for match in matches:
        local_time = match.match_datetime_utc.astimezone(_LONDON_TZ)
        time_str = local_time.strftime("%-d %b, %H:%M")
        lines.append(f"⚽ {match.home} vs {match.away} — {time_str}")
    return "\n".join(lines)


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
        if not rows:
            log.debug("No upcoming matches found")
            return

        if not settings.NOTIFICATION_PHONE_NUMBER:
            log.debug("No notification phone number configured, skipping")
            return

        text = format_match_notification(rows)
        message = OutgoingMessage(
            text=text,
            created_at=int(datetime.now(tz=UTC).timestamp() * 1000),
            number=settings.NOTIFICATION_PHONE_NUMBER,
        )
        await rabbitmq_producer.publish(
            exchange_name=settings.RABBITMQ_EXCHANGE,
            routing_key=settings.RABBITMQ_OUTGOING_ROUTING_KEY,
            body=message,
        )
        log.info("Sent match notification with %d match(es)", len(rows))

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
        cron=settings.MATCH_NOTIFICATION_CRON,
        name="upcoming-matches-notification",
    )

    await polling_service.start()

    try:
        yield
    finally:
        await polling_service.stop()
        await teams_client.close()
