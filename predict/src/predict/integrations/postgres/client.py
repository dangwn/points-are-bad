from typing import Any, TypeVar

import asyncpg
import msgspec
from sqlalchemy import TextClause

T = TypeVar("T", bound=msgspec.Struct)


class AsyncPostgresClient:
    def __init__(
        self,
        dsn: str,
        *,
        pool_min_size: int = 1,
        pool_max_size: int = 10,
        pool_timeout: int | None = None,
    ) -> None:
        self._dsn = dsn
        self._pool: asyncpg.Pool | None = None
        self._pool_min_size = pool_min_size
        self._pool_max_size = pool_max_size
        self._pool_timeout = pool_timeout

    @property
    def pool(self) -> asyncpg.Pool:
        if self._pool is None:
            raise RuntimeError("AsyncPostgresClient pool has not been opened")
        return self._pool

    async def open(self) -> None:
        if self._pool is not None:
            return

        self._pool = await asyncpg.create_pool(
            dsn=self._dsn,
            min_size=self._pool_min_size,
            max_size=self._pool_max_size,
            command_timeout=self._pool_timeout,
        )

    async def close(self) -> None:
        if self._pool is None:
            return
        await self._pool.close()
        self._pool = None

    async def fetch_one(
        self,
        query: TextClause | str,
        *args: Any,
        return_type: type[T],
    ) -> T | None:
        if (row := await self.pool.fetchrow(query, *args)) is None:
            return None
        return msgspec.convert(dict(row), type=return_type)

    async def fetch_many(  # type:ignore[valid-type]
        self,
        query: TextClause | str,
        *args: Any,
        return_type: type[T],
    ) -> list[T]:
        records = await self.pool.fetch(query, *args)
        return msgspec.convert(records, return_type=list[return_type])  # type:ignore[valid-type]
