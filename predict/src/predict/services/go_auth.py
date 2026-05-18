from __future__ import annotations

from dataclasses import dataclass
from typing import Any

import httpx


@dataclass(frozen=True)
class AuthenticatedUser:
    """Normalized admin user payload returned by Go auth."""

    username: str
    is_admin: bool


class GoAuthError(RuntimeError):
    """Base error for delegated Go auth validation failures."""


class UnauthorizedError(GoAuthError):
    """Raised when the provided token is missing or not admin-authorized."""


class UpstreamAuthError(GoAuthError):
    """Raised when the Go auth endpoint is unavailable or invalid."""


class GoAuthClient:
    """Validates predict admin requests against Go /auth/display."""

    def __init__(
        self,
        *,
        base_url: str,
        timeout_seconds: float = 10.0,
        http_client: httpx.AsyncClient | None = None,
    ) -> None:
        normalized = base_url.strip().rstrip("/")
        if normalized == "":
            raise ValueError("GO_API_BASE_URL must be configured.")

        self._base_url = normalized
        self._owns_client = http_client is None
        self._http_client = http_client or httpx.AsyncClient(timeout=timeout_seconds)

    async def validate_admin_token(
        self,
        authorization_header: str | None,
    ) -> AuthenticatedUser:
        """Validates token by forwarding it to Go /auth/display."""

        token = (authorization_header or "").strip()
        if token == "":
            raise UnauthorizedError("Authorization header is required.")

        try:
            response = await self._http_client.get(
                f"{self._base_url}/auth/display",
                headers={"Authorization": token},
            )
        except httpx.HTTPError as exc:
            raise UpstreamAuthError("Failed to reach Go auth endpoint.") from exc

        if response.status_code in (401, 403):
            raise UnauthorizedError("Admin authorization is required.")

        if response.status_code >= 500:
            raise UpstreamAuthError(
                f"Go auth endpoint failed with status {response.status_code}."
            )

        if response.status_code != 200:
            raise UnauthorizedError("Invalid authorization token.")

        payload = self._parse_user_payload(response)
        if not payload.is_admin:
            raise UnauthorizedError("Admin authorization is required.")
        return payload

    async def close(self) -> None:
        """Closes internally owned HTTP resources."""

        if self._owns_client:
            await self._http_client.aclose()

    @staticmethod
    def _parse_user_payload(response: httpx.Response) -> AuthenticatedUser:
        try:
            payload: Any = response.json()
        except ValueError as exc:
            raise UpstreamAuthError("Go auth endpoint returned invalid JSON.") from exc

        if not isinstance(payload, dict):
            raise UpstreamAuthError("Go auth endpoint returned invalid payload shape.")

        username = payload.get("username")
        is_admin = payload.get("is_admin")
        if not isinstance(username, str) or username.strip() == "":
            raise UpstreamAuthError("Go auth payload is missing username.")
        if not isinstance(is_admin, bool):
            raise UpstreamAuthError("Go auth payload is missing is_admin.")

        return AuthenticatedUser(username=username, is_admin=is_admin)
