from __future__ import annotations

import logging

from litestar import Litestar
from litestar.config.cors import CORSConfig

from predict.api.routes import ROUTE_HANDLERS
from predict.integrations.postgres import PostgresTeamPoller
from predict.integrations.rabbitmq import RabbitMQProducer
from predict.services.go_auth import GoAuthClient
from predict.services.prediction import PredictionService
from predict.settings import get_settings

logger = logging.getLogger(__name__)


def _build_cors_config(allowed_origins: list[str]) -> CORSConfig:
    return CORSConfig(
        allow_origins=allowed_origins,
        allow_credentials=True,
        allow_headers=["Authorization", "Content-Type"],
        allow_methods=["GET", "POST", "OPTIONS"],
    )


# ------------------------------------------------------------------
# Lifecycle hooks
# ------------------------------------------------------------------


async def startup(app: Litestar) -> None:
    settings = get_settings()

    service = PredictionService()
    auth_client = GoAuthClient(base_url=settings.go_api_base_url)
    rabbitmq = RabbitMQProducer(url=settings.rabbitmq_url)
    poller = PostgresTeamPoller(
        database_url=settings.sqlalchemy_database_url,
        service=service,
        interval_seconds=settings.predict_poll_interval_seconds,
    )

    app.state.prediction_service = service
    app.state.auth_client = auth_client
    app.state.rabbitmq = rabbitmq
    app.state.team_poller = poller

    await poller.start()


async def shutdown(app: Litestar) -> None:
    poller: PostgresTeamPoller | None = getattr(app.state, "team_poller", None)
    if poller is not None:
        await poller.stop()
        await poller.close()

    rabbitmq: RabbitMQProducer | None = getattr(app.state, "rabbitmq", None)
    if rabbitmq is not None:
        await rabbitmq.close()

    auth_client: GoAuthClient | None = getattr(app.state, "auth_client", None)
    if auth_client is not None:
        await auth_client.close()


# ------------------------------------------------------------------
# Application factory
# ------------------------------------------------------------------


def create_app() -> Litestar:
    settings = get_settings()
    return Litestar(
        route_handlers=ROUTE_HANDLERS,
        cors_config=_build_cors_config(settings.allowed_origins),
        on_startup=[startup],
        on_shutdown=[shutdown],
    )


def create_test_app(
    *,
    service: object,
    auth_client: object,
    poller: object | None = None,
) -> Litestar:
    """Minimal app for unit tests with stubbed dependencies."""
    app = Litestar(
        route_handlers=ROUTE_HANDLERS,
        cors_config=_build_cors_config(["http://localhost:3000"]),
    )
    app.state.prediction_service = service
    app.state.auth_client = auth_client
    if poller is not None:
        app.state.team_poller = poller
    return app
