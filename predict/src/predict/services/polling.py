"""Reusable async polling service with typed task registration."""

from __future__ import annotations

import asyncio
from collections.abc import Awaitable, Callable
from dataclasses import dataclass, field
from datetime import UTC, datetime
from logging import getLogger
from typing import Any, TypeVar

import msgspec
from croniter import croniter

from predict.integrations.postgres.client import AsyncPostgresClient
from predict.integrations.rabbitmq import RabbitMQProducer

T = TypeVar("T", bound=msgspec.Struct)

log = getLogger(__name__)


@dataclass
class _TaskDefinition:
    query: str
    return_type: type
    callback: Callable[[list[Any]], Awaitable[None]]
    name: str
    cadence_seconds: int | None = None
    cron: str | None = None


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
        *,
        cadence_seconds: int | None = None,
        cron: str | None = None,
        name: str | None = None,
    ) -> None:
        if cadence_seconds is None and cron is None:
            raise ValueError("Either cadence_seconds or cron must be provided")
        if cadence_seconds is not None and cron is not None:
            raise ValueError("Cannot provide both cadence_seconds and cron")
        if cadence_seconds is not None and cadence_seconds <= 0:
            raise ValueError("cadence_seconds must be positive")
        if cron is not None and not croniter.is_valid(cron):
            raise ValueError(f"Invalid cron expression: {cron}")

        task_name = name or f"poll-task-{len(self._registry)}"
        self._registry.append(
            _TaskDefinition(
                query=query,
                return_type=return_type,
                callback=callback,
                cadence_seconds=cadence_seconds,
                cron=cron,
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
        log.info("Starting polling loop: name=%s", defn.name)
        while True:
            sleep_seconds = self._compute_sleep(defn)
            await asyncio.sleep(sleep_seconds)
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

    @staticmethod
    def _compute_sleep(defn: _TaskDefinition) -> float:
        if defn.cadence_seconds is not None:
            return float(defn.cadence_seconds)
        assert defn.cron is not None
        now = datetime.now(tz=UTC)
        next_run = croniter(defn.cron, now).get_next(datetime)
        return max(0.0, (next_run - now).total_seconds())
