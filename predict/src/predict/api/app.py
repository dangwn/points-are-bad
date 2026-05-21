from __future__ import annotations

import logging

from litestar import Litestar
from litestar.di import Provide

from predict.api.lifespan import app_lifespan
from predict.api.routes import ROUTE_HANDLERS
from predict.api.state import provide_prediction_service, provide_teams_client
from predict.settings import get_settings

logger = logging.getLogger(__name__)


def create_app() -> Litestar:
    settings = get_settings()
    return Litestar(
        route_handlers=ROUTE_HANDLERS,
        cors_config=settings.CORS_CONFIG,
        lifespan=[app_lifespan],
        dependencies={
            "teams_client": Provide(provide_teams_client),
            "service": Provide(provide_prediction_service),
        },
    )
