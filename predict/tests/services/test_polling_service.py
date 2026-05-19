import asyncio
from datetime import UTC, datetime, timedelta
from unittest.mock import AsyncMock, MagicMock, patch

import pytest
from predict.services.polling import PollingService


@pytest.fixture
def postgres_client() -> MagicMock:
    client = MagicMock()
    client.fetch_many = AsyncMock(return_value=[])
    return client


@pytest.fixture
def rabbitmq_producer() -> MagicMock:
    return MagicMock()


@pytest.fixture
def service(postgres_client: MagicMock, rabbitmq_producer: MagicMock) -> PollingService:
    return PollingService(
        postgres_client=postgres_client,
        rabbitmq_producer=rabbitmq_producer,
    )


def test_add_task_rejects_non_positive_cadence(service: PollingService) -> None:
    with pytest.raises(ValueError, match="positive"):
        service.add_task(
            query="SELECT 1",
            return_type=MagicMock,
            callback=AsyncMock(),
            cadence_seconds=0,
        )

    with pytest.raises(ValueError, match="positive"):
        service.add_task(
            query="SELECT 1",
            return_type=MagicMock,
            callback=AsyncMock(),
            cadence_seconds=-5,
        )


def test_add_task_rejects_no_schedule(service: PollingService) -> None:
    with pytest.raises(ValueError, match="Either"):
        service.add_task(
            query="SELECT 1",
            return_type=MagicMock,
            callback=AsyncMock(),
        )


def test_add_task_rejects_both_schedules(service: PollingService) -> None:
    with pytest.raises(ValueError, match="Cannot provide both"):
        service.add_task(
            query="SELECT 1",
            return_type=MagicMock,
            callback=AsyncMock(),
            cadence_seconds=60,
            cron="* * * * *",
        )


def test_add_task_rejects_invalid_cron(service: PollingService) -> None:
    with pytest.raises(ValueError, match="Invalid cron"):
        service.add_task(
            query="SELECT 1",
            return_type=MagicMock,
            callback=AsyncMock(),
            cron="not a cron",
        )


def test_add_task_accepts_valid_cron(service: PollingService) -> None:
    service.add_task(
        query="SELECT 1",
        return_type=MagicMock,
        callback=AsyncMock(),
        cron="0 12 * * *",
        name="daily-noon",
    )
    assert len(service._registry) == 1
    assert service._registry[0].cron == "0 12 * * *"


@pytest.mark.anyio
async def test_polling_loop_fetches_and_calls_async_callback(
    service: PollingService, postgres_client: MagicMock
) -> None:
    sentinel = [MagicMock(), MagicMock()]
    postgres_client.fetch_many.return_value = sentinel
    callback = AsyncMock()

    service.add_task(
        query="SELECT * FROM t",
        return_type=MagicMock,
        callback=callback,
        cadence_seconds=1,
        name="test-task",
    )
    # Override cadence to 0 so the sleep-first loop executes immediately
    service._registry[-1].cadence_seconds = 0

    await service.start()
    await asyncio.sleep(0.05)
    await service.stop()

    postgres_client.fetch_many.assert_called()
    callback.assert_awaited_with(sentinel)


@pytest.mark.anyio
async def test_polling_loop_continues_after_callback_exception(
    service: PollingService, postgres_client: MagicMock
) -> None:
    call_count = 0
    reached_second = asyncio.Event()

    async def flaky_callback(rows: list) -> None:
        nonlocal call_count
        call_count += 1
        if call_count == 1:
            raise RuntimeError("transient failure")
        reached_second.set()

    postgres_client.fetch_many.return_value = []
    service.add_task(
        query="SELECT 1",
        return_type=MagicMock,
        callback=flaky_callback,
        cadence_seconds=1,
        name="flaky-task",
    )
    service._registry[-1].cadence_seconds = 0

    await service.start()
    await asyncio.wait_for(reached_second.wait(), timeout=2.0)
    await service.stop()

    assert call_count >= 2


@pytest.mark.anyio
async def test_stop_cancels_running_tasks_gracefully(
    service: PollingService, postgres_client: MagicMock
) -> None:
    callback = AsyncMock()
    postgres_client.fetch_many.return_value = []

    service.add_task(
        query="SELECT 1",
        return_type=MagicMock,
        callback=callback,
        cadence_seconds=3600,
        name="long-cadence-task",
    )
    await service.start()
    assert len(service._running_tasks) == 1

    await service.stop()
    assert len(service._running_tasks) == 0


@pytest.mark.anyio
async def test_multiple_registered_tasks_start_independently(
    service: PollingService, postgres_client: MagicMock
) -> None:
    postgres_client.fetch_many.return_value = []
    callback_a = AsyncMock()
    callback_b = AsyncMock()

    service.add_task(
        query="SELECT 1",
        return_type=MagicMock,
        callback=callback_a,
        cadence_seconds=1,
        name="task-a",
    )
    service.add_task(
        query="SELECT 2",
        return_type=MagicMock,
        callback=callback_b,
        cadence_seconds=1,
        name="task-b",
    )
    service._registry[0].cadence_seconds = 0
    service._registry[1].cadence_seconds = 0

    await service.start()
    await asyncio.sleep(0.05)
    await service.stop()

    callback_a.assert_awaited()
    callback_b.assert_awaited()


def test_cron_task_computes_correct_sleep_duration(
    service: PollingService,
) -> None:
    from predict.services.polling import PollingService, _TaskDefinition

    defn = _TaskDefinition(
        query="SELECT 1",
        return_type=MagicMock,
        callback=AsyncMock(),
        name="cron-test",
        cron="* * * * *",
    )

    now = datetime.now(tz=UTC)
    next_minute = (now + timedelta(minutes=1)).replace(second=0, microsecond=0)
    expected_max = (next_minute - now).total_seconds()

    sleep_seconds = PollingService._compute_sleep(defn)
    assert 0 < sleep_seconds <= expected_max + 1
