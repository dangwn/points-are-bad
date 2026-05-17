from __future__ import annotations

import json
from collections.abc import Mapping
from typing import Any
from urllib.error import HTTPError, URLError
from urllib.request import Request, urlopen


DEFAULT_TIMEOUT_SECONDS = 10


class APIClientError(Exception):
    pass


class AuthError(APIClientError):
    pass


class AuthorizationError(APIClientError):
    pass


def _normalize_base_url(base_url: str) -> str:
    normalized = base_url.strip().rstrip("/")
    if not normalized:
        raise APIClientError("API base URL is not configured.")
    return normalized


def _parse_json_response(response_body: bytes, context: str) -> Any:
    try:
        return json.loads(response_body.decode("utf-8"))
    except json.JSONDecodeError as exc:
        raise APIClientError(f"{context} returned invalid JSON.") from exc


def _build_request(
    *,
    method: str,
    url: str,
    payload: Mapping[str, object] | None = None,
    headers: Mapping[str, str] | None = None,
) -> Request:
    request_headers: dict[str, str] = {}
    if headers is not None:
        request_headers.update(headers)

    data: bytes | None = None
    if payload is not None:
        request_headers["Content-Type"] = "application/json"
        data = json.dumps(payload).encode("utf-8")

    return Request(url=url, method=method, data=data, headers=request_headers)


def login_admin(base_url: str, username: str, password: str) -> str:
    url = f"{_normalize_base_url(base_url)}/auth/login"
    request = _build_request(
        method="POST",
        url=url,
        payload={"username": username, "password": password},
    )

    try:
        with urlopen(request, timeout=DEFAULT_TIMEOUT_SECONDS) as response:
            payload = _parse_json_response(response.read(), "Login response")
    except HTTPError as exc:
        if exc.code in (400, 401):
            raise AuthError("Invalid admin credentials.") from exc
        raise APIClientError(f"Login request failed with status {exc.code}.") from exc
    except URLError as exc:
        raise APIClientError("Failed to reach API for login.") from exc

    if not isinstance(payload, dict):
        raise APIClientError("Login response payload must be an object.")

    token = payload.get("access_token")
    if not isinstance(token, str) or not token:
        raise APIClientError("Login response is missing access_token.")
    return token


def fetch_admin_teams(base_url: str, access_token: str) -> list[dict[str, object]]:
    token = access_token.strip()
    if token == "":
        raise AuthorizationError("Missing access token.")

    url = f"{_normalize_base_url(base_url)}/admin/teams"
    request = _build_request(
        method="GET",
        url=url,
        headers={"Authorization": token},
    )

    try:
        with urlopen(request, timeout=DEFAULT_TIMEOUT_SECONDS) as response:
            payload = _parse_json_response(response.read(), "Teams response")
    except HTTPError as exc:
        if exc.code in (401, 403):
            raise AuthorizationError("Admin authorization failed for /admin/teams.") from exc
        raise APIClientError(f"Fetching teams failed with status {exc.code}.") from exc
    except URLError as exc:
        raise APIClientError("Failed to reach API for team data.") from exc

    if not isinstance(payload, list):
        raise APIClientError("Teams response payload must be a list.")

    validated_rows: list[dict[str, object]] = []
    for row in payload:
        if not isinstance(row, dict):
            raise APIClientError("Each team row must be an object.")

        team_name = row.get("team_name")
        if not isinstance(team_name, str) or team_name.strip() == "":
            raise APIClientError("Team row is missing team_name.")

        atk_strength = row.get("atk_strength")
        def_strength = row.get("def_strength")
        if not isinstance(atk_strength, (int, float)):
            raise APIClientError("Team row has invalid atk_strength.")
        if not isinstance(def_strength, (int, float)):
            raise APIClientError("Team row has invalid def_strength.")

        validated_rows.append(
            {
                "team_name": team_name.strip(),
                "atk_strength": float(atk_strength),
                "def_strength": float(def_strength),
            }
        )

    return validated_rows
