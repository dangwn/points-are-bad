"""Async RabbitMQ producer for outgoing messages."""

from __future__ import annotations

import logging

import msgspec
from aio_pika import DeliveryMode, Message, connect_robust
from aio_pika.abc import AbstractChannel, AbstractRobustConnection

logger = logging.getLogger(__name__)


class RabbitMQProducerError(Exception):
    """Raised when a publish operation fails."""


class RabbitMQProducer:
    """Produce-only async RabbitMQ client.

    Connects lazily on first publish or explicitly via :meth:`connect`.
    All messages are serialised with ``msgspec`` and published as
    persistent JSON payloads.
    """

    def __init__(self, *, url: str) -> None:
        self._url = url
        self._connection: AbstractRobustConnection | None = None
        self._channel: AbstractChannel | None = None

    async def connect(self) -> None:
        """Open a robust connection and channel."""
        if self._connection is not None and not self._connection.is_closed:
            return
        self._connection = await connect_robust(self._url)
        self._channel = await self._connection.channel()

    async def publish(
        self,
        *,
        exchange_name: str,
        routing_key: str,
        body: msgspec.Struct,
    ) -> None:
        """Serialise a msgspec Struct and publish it to the given exchange.

        If the connection has not been established yet, :meth:`connect`
        is called automatically.
        """
        if self._channel is None or self._channel.is_closed:
            await self.connect()

        assert self._channel is not None  # narrowing for type checker

        exchange = await self._channel.get_exchange(exchange_name, ensure=False)

        message = Message(
            body=msgspec.json.encode(body),
            content_type="application/json",
            delivery_mode=DeliveryMode.PERSISTENT,
        )

        try:
            await exchange.publish(message, routing_key=routing_key)
        except Exception as exc:
            raise RabbitMQProducerError(
                f"Failed to publish to {exchange_name}/{routing_key}"
            ) from exc

    async def close(self) -> None:
        """Close the channel and connection."""
        if self._channel is not None and not self._channel.is_closed:
            await self._channel.close()
        if self._connection is not None and not self._connection.is_closed:
            await self._connection.close()
        self._channel = None
        self._connection = None
