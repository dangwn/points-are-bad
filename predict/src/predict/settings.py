from __future__ import annotations

from functools import lru_cache
from urllib.parse import quote_plus

from pydantic import Field, model_validator
from pydantic_settings import BaseSettings, SettingsConfigDict


class PredictSettings(BaseSettings):
    """Environment-driven runtime settings for the predict API service."""

    model_config = SettingsConfigDict(extra="ignore", populate_by_name=True)

    # -- Postgres --
    sql_username: str = Field(default="", alias="SQL_USERNAME")
    sql_password: str = Field(default="", alias="SQL_PASSWORD")
    sql_host: str = Field(default="", alias="SQL_HOST")
    sql_port: int = Field(default=0, alias="SQL_PORT")
    sql_db_name: str = Field(default="", alias="SQL_DB_NAME")

    # -- Go API --
    go_api_base_url: str = Field(
        default="http://localhost:8000",
        alias="GO_API_BASE_URL",
    )

    # -- RabbitMQ --
    rabbitmq_url: str = Field(
        default="amqp://guest:guest@localhost:5672/",
        alias="RABBITMQ_URL",
    )

    # -- Polling / CORS --
    predict_poll_interval_seconds: int = Field(
        default=300,
        alias="PREDICT_POLL_INTERVAL_SECONDS",
        ge=1,
    )
    predict_allowed_origins: str = Field(
        default="http://localhost:3000",
        alias="PREDICT_ALLOWED_ORIGINS",
    )

    @property
    def allowed_origins(self) -> list[str]:
        """Parse the comma-separated origins string into a list."""
        origins = [
            o.strip() for o in self.predict_allowed_origins.split(",") if o.strip()
        ]
        return origins or ["http://localhost:3000"]

    @model_validator(mode="after")
    def validate_required_sql_settings(self) -> PredictSettings:
        missing: list[str] = []
        if not self.sql_username.strip():
            missing.append("SQL_USERNAME")
        if not self.sql_password.strip():
            missing.append("SQL_PASSWORD")
        if not self.sql_host.strip():
            missing.append("SQL_HOST")
        if not self.sql_db_name.strip():
            missing.append("SQL_DB_NAME")
        if self.sql_port <= 0:
            missing.append("SQL_PORT")

        if missing:
            raise ValueError(
                f"Missing or invalid required SQL settings: {', '.join(missing)}"
            )
        return self

    @property
    def sqlalchemy_database_url(self) -> str:
        user = quote_plus(self.sql_username)
        pw = quote_plus(self.sql_password)
        host = self.sql_host.strip()
        db = quote_plus(self.sql_db_name)
        return f"postgresql+asyncpg://{user}:{pw}@{host}:{self.sql_port}/{db}"


@lru_cache(maxsize=1)
def get_settings() -> PredictSettings:
    return PredictSettings()
