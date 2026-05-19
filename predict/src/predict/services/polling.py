"""Reusable async polling service with typed task registration."""

from __future__ import annotations

import asyncio
from collections.abc import Awaitable, Callable
from dataclasses import dataclass, field
from logging import getLogger
from typing import Any, TypeVar

import msgspec

from predict.integrations.postgres.client import AsyncPostgresClient
from predict.integrations.rabbitmq import RabbitMQProducer

T = TypeVar("T", bound=msgspec.Struct)

log = getLogger(__name__)


@dataclass
class _TaskDefinition:
    query: str
    return_type: type
    callback: Callable[[list[Any]], Awaitable[None]]
    cadence_seconds: int
    name: str


@dataclass
class PollingService:
    postgres_client: AsyncPostgresClient
    rabbitmq_producer: RabbitMQProducer
    _registry: list[_TaskDefinition] = field(default_factory=list, init=False)
    _running_tasks: list[asyncio.Task[None]] = field(default_factory=list, init=False)

    def add_task(
        self,
        query: str,
        return_type: type[T],
        callback: Callable[[list[T]], Awaitable[None]],
        cadence_seconds: int,
        *,
        name: str | None = None,
    ) -> None:
        if cadence_seconds <= 0:
            raise ValueError("cadence_seconds must be positive")

        task_name = name or f"poll-task-{len(self._registry)}"
        self._registry.append(
            _TaskDefinition(
                query=query,
                return_type=return_type,
                callback=callback,
                cadence_seconds=cadence_seconds,
                name=task_name,
            )
        )

    async def start(self) -> None:
        for defn in self._registry:
            task = asyncio.create_task(
                self._run_loop(defn),
                name=defn.name,
            )
            self._running_tasks.append(task)
        log.info("Polling service started %d task(s)", len(self._running_tasks))

    async def stop(self) -> None:
        for task in self._running_tasks:
            task.cancel()
        results = await asyncio.gather(*self._running_tasks, return_exceptions=True)
        for result in results:
            if isinstance(result, BaseException) and not isinstance(
                result, asyncio.CancelledError
            ):
                log.error("Task error during shutdown: %s", result)
        self._running_tasks.clear()
        log.info("Polling service stopped")

    async def _run_loop(self, defn: _TaskDefinition) -> None:
        log.info(
            "Starting polling loop: name=%s cadence=%ds",
            defn.name,
            defn.cadence_seconds,
        )
        while True:
            try:
                rows = await self.postgres_client.fetch_many(
                    defn.query,
                    return_type=defn.return_type,  # ty: ignore[invalid-argument-type]
                )
                await defn.callback(rows)
            except asyncio.CancelledError:
                raise
            except Exception:
                log.exception("Error in polling task %s", defn.name)
            await asyncio.sleep(defn.cadence_seconds)
