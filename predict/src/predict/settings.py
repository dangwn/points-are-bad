from functools import cached_property

from litestar.config.cors import CORSConfig
from msgspec_ext import BaseSettings, PositiveInt, SecretStr, SettingsConfigDict


class _PredictSettings(BaseSettings):
    SQL_USERNAME: str = "test"
    SQL_PASSWORD: SecretStr = SecretStr("password")
    SQL_HOST: str = "postgres"
    SQL_PORT: int = 5432
    SQL_DB_NAME: str = "db"

    DB_POLL_INTERVAL_SECONDS: PositiveInt = 300

    RABBITMQ_URL: str = "amqp://guest:guest@localhost:5672/"
    RABBITMQ_EXCHANGE: str = "whatsapp-io"
    RABBITMQ_OUTGOING_ROUTING_KEY: str = "outgoing-messages"

    NOTIFICATION_PHONE_NUMBER: str = ""
    MATCH_NOTIFICATION_CRON: str = "0 12 * * *"

    CORS_ALLOWED_ORIGINS: frozenset[str] = frozenset({"http://localhost:8000"})

    model_config: SettingsConfigDict = SettingsConfigDict(case_sensitive=True)


class PredictSettings:
    def __init__(self) -> None:
        self._settings = _PredictSettings()

    def __getattr__(self, name: str):
        return getattr(self._settings, name)

    @cached_property
    def SQL_DSN(self) -> str:
        return f"postgresql://{self._settings.SQL_USERNAME}:{self._settings.SQL_PASSWORD.get_secret_value()}@{self._settings.SQL_HOST}:{self._settings.SQL_PORT}/{self._settings.SQL_DB_NAME}"

    @cached_property
    def CORS_CONFIG(self) -> CORSConfig:
        return CORSConfig(
            allow_origins=list(self._settings.CORS_ALLOWED_ORIGINS),
            allow_credentials=False,
            allow_headers=["Content-Type"],
            allow_methods=["GET", "POST", "OPTIONS"],
        )


__settings = PredictSettings()


def get_settings() -> PredictSettings:
    return __settings
