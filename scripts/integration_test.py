from __future__ import annotations

import os
import re
import sys
import time
import uuid
from collections.abc import Callable
from dataclasses import dataclass
from datetime import datetime, timedelta, timezone
from typing import Any

import requests
from requests import Response, Session


class TestFailure(Exception):
    pass


@dataclass
class TestContext:
    base_url: str
    admin_username: str
    admin_phone_number: str
    admin_password: str
    original_admin_password: str
    refresh_cookie_name: str
    timeout_seconds: float
    session: Session
    access_token: str | None = None
    created_match_id: str | None = None
    created_match_day_id: str | None = None
    created_match_day: int | None = None
    created_team_id: str | None = None


TestFn = Callable[[TestContext], None]


def auth_headers(ctx: TestContext) -> dict[str, str]:
    if not ctx.access_token:
        raise TestFailure("access token not initialized")
    return {"Authorization": ctx.access_token}


def expect_status(response: Response, expected: int, label: str) -> None:
    if response.status_code != expected:
        raise TestFailure(
            f"{label}: expected {expected}, got {response.status_code}, body={response.text!r}"
        )


def expect_json_object(response: Response, label: str) -> dict[str, Any]:
    try:
        payload = response.json()
    except ValueError as exc:
        raise TestFailure(
            f"{label}: response body is not valid JSON: {response.text!r}"
        ) from exc

    if not isinstance(payload, dict):
        raise TestFailure(
            f"{label}: expected JSON object, got {type(payload).__name__}"
        )
    return payload


def extract_access_token(response: Response, label: str) -> str:
    body = expect_json_object(response, label)
    access_token = body.get("access_token")
    if not isinstance(access_token, str) or not access_token:
        raise TestFailure(f"{label}: missing access_token")
    return access_token


def parse_utc_datetime(value: Any, label: str) -> datetime:
    if not isinstance(value, str) or not value:
        raise TestFailure(f"{label}: expected non-empty datetime string")
    try:
        parsed = datetime.fromisoformat(value.replace("Z", "+00:00"))
    except ValueError as exc:
        raise TestFailure(f"{label}: invalid datetime format {value!r}") from exc
    return parsed.astimezone(timezone.utc)


def wait_for_api_ready(ctx: TestContext) -> None:
    deadline = time.time() + 30
    url = f"{ctx.base_url}/healthz"

    while time.time() < deadline:
        try:
            response = requests.get(url, timeout=ctx.timeout_seconds)
            if response.status_code == 200:
                return
        except requests.RequestException:
            pass

        time.sleep(1)

    raise TestFailure("API did not become ready within 30 seconds")


def test_auth_login(ctx: TestContext) -> None:
    url = f"{ctx.base_url}/auth/login"

    malformed = ctx.session.post(
        url,
        data="{",
        headers={"Content-Type": "application/json"},
        timeout=ctx.timeout_seconds,
    )
    expect_status(malformed, 400, "POST /auth/login malformed JSON")

    invalid_credentials = ctx.session.post(
        url,
        json={"username": ctx.admin_username, "password": "definitely-wrong"},
        timeout=ctx.timeout_seconds,
    )
    expect_status(invalid_credentials, 401, "POST /auth/login wrong credentials")

    valid = ctx.session.post(
        url,
        json={"username": ctx.admin_username, "password": ctx.admin_password},
        timeout=ctx.timeout_seconds,
    )
    expect_status(valid, 202, "POST /auth/login valid credentials")

    body = expect_json_object(valid, "POST /auth/login valid credentials")
    access_token = body.get("access_token")
    if not isinstance(access_token, str) or not access_token:
        raise TestFailure("POST /auth/login valid credentials: missing access_token")
    ctx.access_token = access_token

    refresh_cookie = ctx.session.cookies.get(ctx.refresh_cookie_name)
    if not refresh_cookie:
        raise TestFailure(
            f"POST /auth/login valid credentials: missing {ctx.refresh_cookie_name} cookie"
        )


def test_auth_refresh(ctx: TestContext) -> None:
    url = f"{ctx.base_url}/auth/refresh"

    missing_cookie = requests.post(url, timeout=ctx.timeout_seconds)
    expect_status(missing_cookie, 400, "POST /auth/refresh missing cookie")

    invalid_session = requests.Session()
    invalid_session.cookies.set(ctx.refresh_cookie_name, "invalid-refresh-token")
    invalid_cookie = invalid_session.post(url, timeout=ctx.timeout_seconds)
    expect_status(invalid_cookie, 401, "POST /auth/refresh invalid cookie")

    valid_cookie = ctx.session.post(url, timeout=ctx.timeout_seconds)
    expect_status(valid_cookie, 202, "POST /auth/refresh valid cookie")

    body = expect_json_object(valid_cookie, "POST /auth/refresh valid cookie")
    access_token = body.get("access_token")
    if not isinstance(access_token, str) or not access_token:
        raise TestFailure("POST /auth/refresh valid cookie: missing access_token")
    ctx.access_token = access_token


def test_auth_display(ctx: TestContext) -> None:
    url = f"{ctx.base_url}/auth/display"

    unauthorized = requests.get(url, timeout=ctx.timeout_seconds)
    expect_status(unauthorized, 401, "GET /auth/display no auth")

    authorized = ctx.session.get(
        url, headers=auth_headers(ctx), timeout=ctx.timeout_seconds
    )
    expect_status(authorized, 200, "GET /auth/display valid auth")

    body = expect_json_object(authorized, "GET /auth/display valid auth")
    if "username" not in body or "is_admin" not in body:
        raise TestFailure("GET /auth/display valid auth: missing username/is_admin")


def test_auth_update_username(ctx: TestContext) -> None:
    url = f"{ctx.base_url}/auth/update/username"
    original_username = ctx.admin_username
    temporary_username = f"admin-{uuid.uuid4().hex[:8]}"

    unauthorized = requests.put(
        url, json={"username": temporary_username}, timeout=ctx.timeout_seconds
    )
    expect_status(unauthorized, 401, "PUT /auth/update/username no auth")

    malformed = ctx.session.put(
        url,
        data="{",
        headers={"Content-Type": "application/json", **auth_headers(ctx)},
        timeout=ctx.timeout_seconds,
    )
    expect_status(malformed, 400, "PUT /auth/update/username malformed JSON")

    updated = ctx.session.put(
        url,
        json={"username": temporary_username},
        headers=auth_headers(ctx),
        timeout=ctx.timeout_seconds,
    )
    expect_status(updated, 202, "PUT /auth/update/username valid update")

    refreshed_after_update = ctx.session.post(
        f"{ctx.base_url}/auth/refresh",
        timeout=ctx.timeout_seconds,
    )
    expect_status(
        refreshed_after_update, 202, "POST /auth/refresh after username update"
    )
    ctx.access_token = extract_access_token(
        refreshed_after_update,
        "POST /auth/refresh after username update",
    )
    ctx.admin_username = temporary_username

    reverted = ctx.session.put(
        url,
        json={"username": original_username},
        headers=auth_headers(ctx),
        timeout=ctx.timeout_seconds,
    )
    expect_status(reverted, 202, "PUT /auth/update/username revert update")

    refreshed_after_revert = ctx.session.post(
        f"{ctx.base_url}/auth/refresh",
        timeout=ctx.timeout_seconds,
    )
    expect_status(
        refreshed_after_revert, 202, "POST /auth/refresh after username revert"
    )
    ctx.access_token = extract_access_token(
        refreshed_after_revert,
        "POST /auth/refresh after username revert",
    )
    ctx.admin_username = original_username


def test_auth_update_password(ctx: TestContext) -> None:
    url = f"{ctx.base_url}/auth/update/password"
    temporary_password = f"password-{uuid.uuid4().hex[:8]}"

    unauthorized = requests.put(
        url,
        json={"old_password": ctx.admin_password, "new_password": temporary_password},
        timeout=ctx.timeout_seconds,
    )
    expect_status(unauthorized, 401, "PUT /auth/update/password no auth")

    malformed = ctx.session.put(
        url,
        data="{",
        headers={"Content-Type": "application/json", **auth_headers(ctx)},
        timeout=ctx.timeout_seconds,
    )
    expect_status(malformed, 400, "PUT /auth/update/password malformed JSON")

    changed = ctx.session.put(
        url,
        json={"old_password": ctx.admin_password, "new_password": temporary_password},
        headers=auth_headers(ctx),
        timeout=ctx.timeout_seconds,
    )
    expect_status(changed, 202, "PUT /auth/update/password valid update")
    ctx.admin_password = temporary_password

    login_with_new = ctx.session.post(
        f"{ctx.base_url}/auth/login",
        json={"username": ctx.admin_username, "password": temporary_password},
        timeout=ctx.timeout_seconds,
    )
    expect_status(login_with_new, 202, "POST /auth/login with updated password")

    login_body = expect_json_object(
        login_with_new, "POST /auth/login with updated password"
    )
    access_token = login_body.get("access_token")
    if not isinstance(access_token, str) or not access_token:
        raise TestFailure(
            "POST /auth/login with updated password: missing access_token"
        )
    ctx.access_token = access_token

    reverted = ctx.session.put(
        url,
        json={
            "old_password": temporary_password,
            "new_password": ctx.original_admin_password,
        },
        headers=auth_headers(ctx),
        timeout=ctx.timeout_seconds,
    )
    expect_status(reverted, 202, "PUT /auth/update/password revert update")
    ctx.admin_password = ctx.original_admin_password


def test_auth_delete(ctx: TestContext) -> None:
    url = f"{ctx.base_url}/auth/delete"

    unauthorized = requests.delete(url, timeout=ctx.timeout_seconds)
    expect_status(unauthorized, 401, "DELETE /auth/delete no auth")

    forbidden = ctx.session.delete(
        url, headers=auth_headers(ctx), timeout=ctx.timeout_seconds
    )
    expect_status(forbidden, 403, "DELETE /auth/delete only-admin deletion blocked")


def test_auth_verify_check(ctx: TestContext) -> None:
    url = f"{ctx.base_url}/auth/verify/check"

    missing_token = requests.get(url, timeout=ctx.timeout_seconds)
    expect_status(missing_token, 400, "GET /auth/verify/check missing token")

    invalid_token = requests.get(
        url, params={"token": "nonexistent-token"}, timeout=ctx.timeout_seconds
    )
    expect_status(invalid_token, 401, "GET /auth/verify/check invalid token")


def test_admin_users(ctx: TestContext) -> None:
    url = f"{ctx.base_url}/admin/users"

    unauthorized = requests.get(url, timeout=ctx.timeout_seconds)
    expect_status(unauthorized, 401, "GET /admin/users no auth")

    valid = ctx.session.get(
        url,
        params={"limit": 5, "offset": 0},
        headers=auth_headers(ctx),
        timeout=ctx.timeout_seconds,
    )
    expect_status(valid, 200, "GET /admin/users valid query")

    try:
        users = valid.json()
    except ValueError as exc:
        raise TestFailure(
            f"GET /admin/users valid query: response body is not valid JSON: {valid.text!r}"
        ) from exc

    if not isinstance(users, list):
        raise TestFailure("GET /admin/users valid query: expected JSON array")
    if len(users) > 5:
        raise TestFailure(
            "GET /admin/users valid query: returned more than requested limit"
        )

    for user in users:
        if not isinstance(user, dict):
            raise TestFailure("GET /admin/users valid query: user row is not an object")
        if "username" not in user or "phone_number" not in user or "points" not in user:
            raise TestFailure(
                "GET /admin/users valid query: missing username/phone_number/points fields"
            )

    regex_query = re.escape(ctx.admin_phone_number)
    filtered = ctx.session.get(
        url,
        params={"limit": 5, "offset": 0, "search": regex_query},
        headers=auth_headers(ctx),
        timeout=ctx.timeout_seconds,
    )
    expect_status(filtered, 200, "GET /admin/users regex filter")
    filtered_users = filtered.json()
    if not isinstance(filtered_users, list):
        raise TestFailure("GET /admin/users regex filter: expected JSON array")
    if not any(
        isinstance(user, dict) and user.get("phone_number") == ctx.admin_phone_number
        for user in filtered_users
    ):
        raise TestFailure(
            "GET /admin/users regex filter: expected admin user in results"
        )

    invalid_regex = ctx.session.get(
        url,
        params={"search": "("},
        headers=auth_headers(ctx),
        timeout=ctx.timeout_seconds,
    )
    expect_status(invalid_regex, 400, "GET /admin/users invalid regex")

    paged = ctx.session.get(
        url,
        params={"limit": 1, "offset": 1},
        headers=auth_headers(ctx),
        timeout=ctx.timeout_seconds,
    )
    expect_status(paged, 200, "GET /admin/users pagination query")


def test_admin_update_user_password(ctx: TestContext) -> None:
    url = f"{ctx.base_url}/admin/users/password"
    temporary_password = f"password-{uuid.uuid4().hex[:8]}"

    unauthorized = requests.put(
        url,
        json={
            "phone_number": ctx.admin_phone_number,
            "new_password": temporary_password,
        },
        timeout=ctx.timeout_seconds,
    )
    expect_status(unauthorized, 401, "PUT /admin/users/password no auth")

    malformed = ctx.session.put(
        url,
        data="{",
        headers={"Content-Type": "application/json", **auth_headers(ctx)},
        timeout=ctx.timeout_seconds,
    )
    expect_status(malformed, 400, "PUT /admin/users/password malformed JSON")

    changed = ctx.session.put(
        url,
        json={
            "phone_number": ctx.admin_phone_number,
            "new_password": temporary_password,
        },
        headers=auth_headers(ctx),
        timeout=ctx.timeout_seconds,
    )
    expect_status(changed, 202, "PUT /admin/users/password valid update")

    login_with_new = requests.post(
        f"{ctx.base_url}/auth/login",
        json={"username": ctx.admin_username, "password": temporary_password},
        timeout=ctx.timeout_seconds,
    )
    expect_status(login_with_new, 202, "POST /auth/login with admin-reset password")

    reverted = ctx.session.put(
        url,
        json={
            "phone_number": ctx.admin_phone_number,
            "new_password": ctx.original_admin_password,
        },
        headers=auth_headers(ctx),
        timeout=ctx.timeout_seconds,
    )
    expect_status(reverted, 202, "PUT /admin/users/password revert update")

    login_with_original = requests.post(
        f"{ctx.base_url}/auth/login",
        json={"username": ctx.admin_username, "password": ctx.original_admin_password},
        timeout=ctx.timeout_seconds,
    )
    expect_status(login_with_original, 202, "POST /auth/login with reverted password")


def test_admin_create_user(ctx: TestContext) -> None:
    url = f"{ctx.base_url}/admin/users"
    username = f"admin-created-{uuid.uuid4().hex[:8]}"
    phone_number = f"447700{uuid.uuid4().int % 10**6:06d}"
    password = f"password-{uuid.uuid4().hex[:8]}"

    unauthorized = requests.post(
        url,
        json={
            "username": username,
            "phone_number": phone_number,
            "password": password,
            "is_admin": False,
        },
        timeout=ctx.timeout_seconds,
    )
    expect_status(unauthorized, 401, "POST /admin/users no auth")

    malformed = ctx.session.post(
        url,
        data="{",
        headers={"Content-Type": "application/json", **auth_headers(ctx)},
        timeout=ctx.timeout_seconds,
    )
    expect_status(malformed, 400, "POST /admin/users malformed JSON")

    created = ctx.session.post(
        url,
        json={
            "username": username,
            "phone_number": phone_number,
            "password": password,
            "is_admin": False,
        },
        headers=auth_headers(ctx),
        timeout=ctx.timeout_seconds,
    )
    expect_status(created, 201, "POST /admin/users valid create")

    created_body = expect_json_object(created, "POST /admin/users valid create")
    if (
        created_body.get("username") != username
        or created_body.get("phone_number") != phone_number
    ):
        raise TestFailure(
            "POST /admin/users valid create: expected username/phone_number in response"
        )

    login_created = requests.post(
        f"{ctx.base_url}/auth/login",
        json={"username": username, "password": password},
        timeout=ctx.timeout_seconds,
    )
    expect_status(login_created, 202, "POST /auth/login with admin-created user")

    duplicate = ctx.session.post(
        url,
        json={
            "username": username,
            "phone_number": phone_number,
            "password": password,
            "is_admin": False,
        },
        headers=auth_headers(ctx),
        timeout=ctx.timeout_seconds,
    )
    expect_status(duplicate, 403, "POST /admin/users duplicate user")

    created_access_token = extract_access_token(
        login_created, "admin-created user login"
    )
    cleanup_session = requests.Session()
    cleanup = cleanup_session.delete(
        f"{ctx.base_url}/auth/delete",
        headers={"Authorization": created_access_token},
        timeout=ctx.timeout_seconds,
    )
    expect_status(cleanup, 204, "DELETE /auth/delete admin-created user cleanup")


def test_match_get(ctx: TestContext) -> None:
    url = f"{ctx.base_url}/match"

    valid = requests.get(url, timeout=ctx.timeout_seconds)
    expect_status(valid, 200, "GET /match valid request")

    invalid_date = requests.get(
        url, params={"start_date": "bad-date"}, timeout=ctx.timeout_seconds
    )
    expect_status(invalid_date, 400, "GET /match invalid date")

    filtered = requests.get(
        url, params={"match_day": 99999}, timeout=ctx.timeout_seconds
    )
    expect_status(filtered, 200, "GET /match with match_day filter")


def test_match_create(ctx: TestContext) -> None:
    url = f"{ctx.base_url}/match"
    match_datetime_utc = (
        (
            datetime.now(timezone.utc).replace(second=0, microsecond=0)
            + timedelta(hours=2)
        )
        .isoformat()
        .replace("+00:00", "Z")
    )

    unauthorized = requests.post(
        url,
        json={
            "match_datetime_utc": match_datetime_utc,
            "home": "Alpha",
            "away": "Beta",
        },
        timeout=ctx.timeout_seconds,
    )
    expect_status(unauthorized, 401, "POST /match no auth")

    malformed = ctx.session.post(
        url,
        data="{",
        headers={"Content-Type": "application/json", **auth_headers(ctx)},
        timeout=ctx.timeout_seconds,
    )
    expect_status(malformed, 400, "POST /match malformed JSON")

    created = ctx.session.post(
        url,
        json={
            "match_datetime_utc": match_datetime_utc,
            "home": "Alpha",
            "away": "Beta",
        },
        headers=auth_headers(ctx),
        timeout=ctx.timeout_seconds,
    )
    expect_status(created, 201, "POST /match valid create")

    body = expect_json_object(created, "POST /match valid create")
    match_id = body.get("match_id")
    if not isinstance(match_id, str) or not match_id:
        raise TestFailure("POST /match valid create: missing match_id")
    response_match_datetime = parse_utc_datetime(
        body.get("match_datetime_utc"),
        "POST /match valid create: expected match_datetime_utc in response",
    )
    expected_match_datetime = parse_utc_datetime(
        match_datetime_utc,
        "POST /match valid create: expected request match_datetime_utc",
    )
    if response_match_datetime != expected_match_datetime:
        raise TestFailure(
            "POST /match valid create: expected match_datetime_utc to round-trip"
        )
    if body.get("match_day") != -1:
        raise TestFailure("POST /match valid create: expected default match_day -1")
    ctx.created_match_id = match_id


def test_match_update(ctx: TestContext) -> None:
    if not ctx.created_match_id:
        raise TestFailure("PUT /match: created match_id missing")

    url = f"{ctx.base_url}/match"
    match_datetime_utc = (
        (
            datetime.now(timezone.utc).replace(second=0, microsecond=0)
            + timedelta(hours=3)
        )
        .isoformat()
        .replace("+00:00", "Z")
    )

    unauthorized = requests.put(
        url,
        json={
            "match_id": ctx.created_match_id,
            "match_datetime_utc": match_datetime_utc,
            "home": "Alpha",
            "away": "Beta",
            "home_goals": 2,
            "away_goals": 1,
        },
        timeout=ctx.timeout_seconds,
    )
    expect_status(unauthorized, 401, "PUT /match no auth")

    malformed = ctx.session.put(
        url,
        data="{",
        headers={"Content-Type": "application/json", **auth_headers(ctx)},
        timeout=ctx.timeout_seconds,
    )
    expect_status(malformed, 400, "PUT /match malformed JSON")

    updated = ctx.session.put(
        url,
        json={
            "match_id": ctx.created_match_id,
            "match_datetime_utc": match_datetime_utc,
            "home": "Alpha",
            "away": "Beta",
            "home_goals": 2,
            "away_goals": 1,
        },
        headers=auth_headers(ctx),
        timeout=ctx.timeout_seconds,
    )
    expect_status(updated, 202, "PUT /match valid update")

    updated_body = expect_json_object(updated, "PUT /match valid update")
    response_match_datetime = parse_utc_datetime(
        updated_body.get("match_datetime_utc"),
        "PUT /match valid update: expected match_datetime_utc in response",
    )
    expected_match_datetime = parse_utc_datetime(
        match_datetime_utc,
        "PUT /match valid update: expected request match_datetime_utc",
    )
    if response_match_datetime != expected_match_datetime:
        raise TestFailure(
            "PUT /match valid update: expected match_datetime_utc to round-trip"
        )
    if updated_body.get("match_day") != -1:
        raise TestFailure("PUT /match valid update: expected preserved match_day -1")


def test_match_create_with_match_day(ctx: TestContext) -> None:
    url = f"{ctx.base_url}/match"
    match_day = 1
    match_datetime_utc = (
        (
            datetime.now(timezone.utc).replace(second=0, microsecond=0)
            + timedelta(hours=4)
        )
        .isoformat()
        .replace("+00:00", "Z")
    )

    created = ctx.session.post(
        url,
        json={
            "match_datetime_utc": match_datetime_utc,
            "home": "Gamma",
            "away": "Delta",
            "match_day": match_day,
        },
        headers=auth_headers(ctx),
        timeout=ctx.timeout_seconds,
    )
    expect_status(created, 201, "POST /match create with match_day")

    body = expect_json_object(created, "POST /match create with match_day")
    match_id = body.get("match_id")
    if not isinstance(match_id, str) or not match_id:
        raise TestFailure("POST /match create with match_day: missing match_id")
    if body.get("match_day") != match_day:
        raise TestFailure(
            "POST /match create with match_day: expected requested match_day"
        )

    ctx.created_match_day_id = match_id
    ctx.created_match_day = match_day


def test_match_day_all(ctx: TestContext) -> None:
    url = f"{ctx.base_url}/match/day/all"
    response = requests.get(url, timeout=ctx.timeout_seconds)
    expect_status(response, 200, "GET /match/day/all")

    body = expect_json_object(response, "GET /match/day/all")
    complete = body.get("complete_matchdays")
    upcoming = body.get("upcoming_matchdays")
    if not isinstance(complete, list) or not isinstance(upcoming, list):
        raise TestFailure(
            "GET /match/day/all: expected complete_matchdays/upcoming_matchdays lists"
        )

    if not all(isinstance(day, int) for day in complete + upcoming):
        raise TestFailure("GET /match/day/all: expected integer match day values")

    if (
        ctx.created_match_day is not None
        and ctx.created_match_day not in complete + upcoming
    ):
        raise TestFailure("GET /match/day/all: expected created match day in response")


def test_match_day_get(ctx: TestContext) -> None:
    if ctx.created_match_day is None:
        raise TestFailure("GET /match/day: created match day missing")

    url = f"{ctx.base_url}/match/day"

    missing_query = requests.get(url, timeout=ctx.timeout_seconds)
    expect_status(missing_query, 400, "GET /match/day missing query")

    valid = requests.get(
        url,
        params={"match_day": ctx.created_match_day},
        timeout=ctx.timeout_seconds,
    )
    expect_status(valid, 200, "GET /match/day valid query")

    body = expect_json_object(valid, "GET /match/day valid query")
    completed = body.get("completed_matches")
    upcoming = body.get("upcoming_matches")
    if not isinstance(completed, list) or not isinstance(upcoming, list):
        raise TestFailure(
            "GET /match/day valid query: expected completed_matches/upcoming_matches"
        )

    if not any(
        isinstance(match, dict)
        and match.get("home") == "Gamma"
        and match.get("away") == "Delta"
        for match in completed + upcoming
    ):
        raise TestFailure(
            "GET /match/day valid query: expected created match in response"
        )


def test_match_full_day(ctx: TestContext) -> None:
    if ctx.created_match_day is None:
        raise TestFailure("GET /match/full/day: created match day missing")

    url = f"{ctx.base_url}/match/full/day"

    unauthorized = requests.get(
        url,
        params={"match_day": ctx.created_match_day},
        timeout=ctx.timeout_seconds,
    )
    expect_status(unauthorized, 401, "GET /match/full/day no auth")

    missing_query = ctx.session.get(
        url, headers=auth_headers(ctx), timeout=ctx.timeout_seconds
    )
    expect_status(missing_query, 400, "GET /match/full/day missing query")

    valid = ctx.session.get(
        url,
        params={"match_day": ctx.created_match_day},
        headers=auth_headers(ctx),
        timeout=ctx.timeout_seconds,
    )
    expect_status(valid, 200, "GET /match/full/day valid query")

    try:
        payload = valid.json()
    except ValueError as exc:
        raise TestFailure(
            f"GET /match/full/day valid query: response body is not valid JSON: {valid.text!r}"
        ) from exc

    if not isinstance(payload, list):
        raise TestFailure("GET /match/full/day valid query: expected JSON array")


def test_prediction_day_get(ctx: TestContext) -> None:
    if ctx.created_match_day is None:
        raise TestFailure("GET /prediction/day: created match day missing")

    url = f"{ctx.base_url}/prediction/day"

    unauthorized = requests.get(
        url,
        params={"match_day": ctx.created_match_day},
        timeout=ctx.timeout_seconds,
    )
    expect_status(unauthorized, 401, "GET /prediction/day no auth")

    missing_query = ctx.session.get(
        url, headers=auth_headers(ctx), timeout=ctx.timeout_seconds
    )
    expect_status(missing_query, 400, "GET /prediction/day missing query")

    valid = ctx.session.get(
        url,
        params={"match_day": ctx.created_match_day},
        headers=auth_headers(ctx),
        timeout=ctx.timeout_seconds,
    )
    expect_status(valid, 200, "GET /prediction/day valid query")

    body = expect_json_object(valid, "GET /prediction/day valid query")
    completed = body.get("completed_predictions")
    upcoming = body.get("upcoming_predictions")
    if not isinstance(completed, list) or not isinstance(upcoming, list):
        raise TestFailure(
            "GET /prediction/day valid query: expected completed_predictions/upcoming_predictions"
        )

    for prediction in completed + upcoming:
        if not isinstance(prediction, dict):
            raise TestFailure(
                "GET /prediction/day valid query: prediction row is not an object"
            )
        match = prediction.get("match")
        if (
            not isinstance(match, dict)
            or match.get("match_day") != ctx.created_match_day
        ):
            raise TestFailure(
                "GET /prediction/day valid query: expected response filtered by match day"
            )


def test_prediction_config_get(ctx: TestContext) -> None:
    url = f"{ctx.base_url}/prediction/config"

    valid = requests.get(url, timeout=ctx.timeout_seconds)
    expect_status(valid, 200, "GET /prediction/config")

    body = expect_json_object(valid, "GET /prediction/config")
    cutoff = body.get("prediction_cutoff_hours_before")
    if not isinstance(cutoff, int) or cutoff < 0:
        raise TestFailure(
            "GET /prediction/config: expected prediction_cutoff_hours_before as non-negative int"
        )


def test_admin_matches_cutoff_update(ctx: TestContext) -> None:
    read_url = f"{ctx.base_url}/prediction/config"
    update_url = f"{ctx.base_url}/admin/matches/cutoff"

    original_response = requests.get(read_url, timeout=ctx.timeout_seconds)
    expect_status(original_response, 200, "GET /prediction/config before cutoff update")
    original_cutoff = expect_json_object(
        original_response, "GET /prediction/config before cutoff update"
    ).get("prediction_cutoff_hours_before")
    if not isinstance(original_cutoff, int):
        raise TestFailure("GET /prediction/config before cutoff update: missing cutoff")

    unauthorized = requests.put(
        update_url,
        json={"prediction_cutoff_hours_before": 6},
        timeout=ctx.timeout_seconds,
    )
    expect_status(unauthorized, 401, "PUT /admin/matches/cutoff no auth")

    malformed = ctx.session.put(
        update_url,
        data="{",
        headers={"Content-Type": "application/json", **auth_headers(ctx)},
        timeout=ctx.timeout_seconds,
    )
    expect_status(malformed, 400, "PUT /admin/matches/cutoff malformed JSON")

    invalid = ctx.session.put(
        update_url,
        json={"prediction_cutoff_hours_before": -1},
        headers=auth_headers(ctx),
        timeout=ctx.timeout_seconds,
    )
    expect_status(invalid, 400, "PUT /admin/matches/cutoff invalid value")

    target_cutoff = 6
    updated = ctx.session.put(
        update_url,
        json={"prediction_cutoff_hours_before": target_cutoff},
        headers=auth_headers(ctx),
        timeout=ctx.timeout_seconds,
    )
    expect_status(updated, 202, "PUT /admin/matches/cutoff valid update")

    updated_body = expect_json_object(updated, "PUT /admin/matches/cutoff valid update")
    if updated_body.get("prediction_cutoff_hours_before") != target_cutoff:
        raise TestFailure(
            "PUT /admin/matches/cutoff valid update: expected updated cutoff in response"
        )

    read_after = requests.get(read_url, timeout=ctx.timeout_seconds)
    expect_status(read_after, 200, "GET /prediction/config after cutoff update")
    read_after_body = expect_json_object(
        read_after, "GET /prediction/config after cutoff update"
    )
    if read_after_body.get("prediction_cutoff_hours_before") != target_cutoff:
        raise TestFailure(
            "GET /prediction/config after cutoff update: expected persisted in-memory cutoff"
        )

    restore = ctx.session.put(
        update_url,
        json={"prediction_cutoff_hours_before": original_cutoff},
        headers=auth_headers(ctx),
        timeout=ctx.timeout_seconds,
    )
    expect_status(restore, 202, "PUT /admin/matches/cutoff restore original")


def test_match_full(ctx: TestContext) -> None:
    url = f"{ctx.base_url}/match/full"

    unauthorized = requests.get(url, timeout=ctx.timeout_seconds)
    expect_status(unauthorized, 401, "GET /match/full no auth")

    invalid_date = ctx.session.get(
        url,
        params={"start_date": "bad-date"},
        headers=auth_headers(ctx),
        timeout=ctx.timeout_seconds,
    )
    expect_status(invalid_date, 400, "GET /match/full invalid date")

    valid = ctx.session.get(url, headers=auth_headers(ctx), timeout=ctx.timeout_seconds)
    expect_status(valid, 200, "GET /match/full valid request")


def test_match_day_current_next(ctx: TestContext) -> None:
    url = f"{ctx.base_url}/match/day/current-next"

    valid = requests.get(url, timeout=ctx.timeout_seconds)
    expect_status(valid, 200, "GET /match/day/current-next")

    body = expect_json_object(valid, "GET /match/day/current-next")
    required_keys = {"current_match_day", "next_match_day", "selected_match_day"}
    if set(body.keys()) != required_keys:
        raise TestFailure(
            "GET /match/day/current-next: expected current_match_day/next_match_day/selected_match_day"
        )

    if body.get("selected_match_day") is not None and not isinstance(
        body.get("selected_match_day"), int
    ):
        raise TestFailure(
            "GET /match/day/current-next: selected_match_day must be int or null"
        )


def test_points_get(ctx: TestContext) -> None:
    url = f"{ctx.base_url}/points"

    unauthorized = requests.get(url, timeout=ctx.timeout_seconds)
    expect_status(unauthorized, 401, "GET /points no auth")

    valid = ctx.session.get(url, headers=auth_headers(ctx), timeout=ctx.timeout_seconds)
    expect_status(valid, 200, "GET /points valid auth")


def test_points_leaderboard(ctx: TestContext) -> None:
    url = f"{ctx.base_url}/points/leaderboard"

    valid = requests.get(
        url, params={"limit": 5, "offset": 0}, timeout=ctx.timeout_seconds
    )
    expect_status(valid, 200, "GET /points/leaderboard valid query")

    invalid = requests.get(url, params={"limit": "abc"}, timeout=ctx.timeout_seconds)
    expect_status(invalid, 400, "GET /points/leaderboard invalid query")


def test_points_calculate(ctx: TestContext) -> None:
    url = f"{ctx.base_url}/points/calculate"

    unauthorized = requests.post(url, timeout=ctx.timeout_seconds)
    expect_status(unauthorized, 401, "POST /points/calculate no auth")

    valid = ctx.session.post(
        url, headers=auth_headers(ctx), timeout=ctx.timeout_seconds
    )
    expect_status(valid, 202, "POST /points/calculate admin auth")


def test_prediction_get(ctx: TestContext) -> None:
    url = f"{ctx.base_url}/prediction"

    unauthorized = requests.get(url, timeout=ctx.timeout_seconds)
    expect_status(unauthorized, 401, "GET /prediction no auth")

    valid = ctx.session.get(url, headers=auth_headers(ctx), timeout=ctx.timeout_seconds)
    expect_status(valid, 200, "GET /prediction valid auth")


def test_prediction_update(ctx: TestContext) -> None:
    url = f"{ctx.base_url}/prediction"

    unauthorized = requests.put(url, json=[], timeout=ctx.timeout_seconds)
    expect_status(unauthorized, 401, "PUT /prediction no auth")

    malformed = ctx.session.put(
        url,
        data="{",
        headers={"Content-Type": "application/json", **auth_headers(ctx)},
        timeout=ctx.timeout_seconds,
    )
    expect_status(malformed, 400, "PUT /prediction malformed JSON")

    valid = ctx.session.put(
        url, json=[], headers=auth_headers(ctx), timeout=ctx.timeout_seconds
    )
    expect_status(valid, 202, "PUT /prediction valid payload")


def find_locked_match_id_for_matrix(ctx: TestContext) -> str:
    if ctx.created_match_day is None:
        raise TestFailure("GET /prediction/matrix: created match day missing")

    day_response = ctx.session.get(
        f"{ctx.base_url}/prediction/day",
        params={"match_day": ctx.created_match_day},
        headers=auth_headers(ctx),
        timeout=ctx.timeout_seconds,
    )
    expect_status(day_response, 200, "GET /prediction/day for matrix lookup")
    payload = expect_json_object(day_response, "GET /prediction/day for matrix lookup")

    completed_predictions = payload.get("completed_predictions")
    if not isinstance(completed_predictions, list):
        raise TestFailure(
            "GET /prediction/day for matrix lookup: completed_predictions must be a list"
        )

    for prediction in completed_predictions:
        if not isinstance(prediction, dict):
            continue
        match = prediction.get("match")
        if not isinstance(match, dict):
            continue
        match_id = match.get("match_id")
        if isinstance(match_id, str) and match_id:
            return match_id

    raise TestFailure(
        "GET /prediction/matrix: no locked match found in completed_predictions"
    )


def test_prediction_matrix_get(ctx: TestContext) -> None:
    url = f"{ctx.base_url}/prediction/matrix"
    locked_match_id = find_locked_match_id_for_matrix(ctx)

    unauthorized = requests.get(
        url,
        params={"match_id": locked_match_id},
        timeout=ctx.timeout_seconds,
    )
    expect_status(unauthorized, 401, "GET /prediction/matrix no auth")

    missing_query = ctx.session.get(
        url,
        headers=auth_headers(ctx),
        timeout=ctx.timeout_seconds,
    )
    expect_status(missing_query, 400, "GET /prediction/matrix missing query")

    valid = ctx.session.get(
        url,
        params={"match_id": locked_match_id},
        headers=auth_headers(ctx),
        timeout=ctx.timeout_seconds,
    )
    expect_status(valid, 200, "GET /prediction/matrix valid query")

    body = expect_json_object(valid, "GET /prediction/matrix valid query")
    if body.get("match_id") != locked_match_id:
        raise TestFailure("GET /prediction/matrix valid query: match_id mismatch")

    total_predictions = body.get("total_predictions")
    matrix = body.get("matrix")
    if not isinstance(total_predictions, int) or total_predictions < 0:
        raise TestFailure(
            "GET /prediction/matrix valid query: expected non-negative total_predictions"
        )
    if not isinstance(matrix, list):
        raise TestFailure("GET /prediction/matrix valid query: expected matrix list")

    for cell in matrix:
        if not isinstance(cell, dict):
            raise TestFailure("GET /prediction/matrix valid query: matrix cell must be object")
        if not all(
            key in cell
            for key in [
                "home_goals",
                "away_goals",
                "prediction_count",
                "prediction_percentage",
            ]
        ):
            raise TestFailure(
                "GET /prediction/matrix valid query: missing required matrix cell keys"
            )

        prediction_percentage = cell.get("prediction_percentage")
        if not isinstance(prediction_percentage, (int, float)):
            raise TestFailure(
                "GET /prediction/matrix valid query: prediction_percentage must be numeric"
            )
        if prediction_percentage < 0 or prediction_percentage > 100:
            raise TestFailure(
                "GET /prediction/matrix valid query: prediction_percentage out of range"
            )

        home_goals = cell.get("home_goals")
        away_goals = cell.get("away_goals")
        if not isinstance(home_goals, int) or not isinstance(away_goals, int):
            raise TestFailure(
                "GET /prediction/matrix valid query: goal values must be integers"
            )
        if home_goals < 0 or home_goals > 10 or away_goals < 0 or away_goals > 10:
            raise TestFailure(
                "GET /prediction/matrix valid query: goal values must be within 0..10"
            )


def test_match_delete(ctx: TestContext) -> None:
    match_ids = [
        match_id
        for match_id in [ctx.created_match_day_id, ctx.created_match_id]
        if isinstance(match_id, str) and match_id
    ]
    match_ids = list(dict.fromkeys(match_ids))

    if len(match_ids) == 0:
        raise TestFailure("DELETE /match: created match_id missing")

    url = f"{ctx.base_url}/match"

    unauthorized = requests.delete(
        url, params={"match_id": match_ids[0]}, timeout=ctx.timeout_seconds
    )
    expect_status(unauthorized, 401, "DELETE /match no auth")

    for match_id in match_ids:
        valid = ctx.session.delete(
            url,
            params={"match_id": match_id},
            headers=auth_headers(ctx),
            timeout=ctx.timeout_seconds,
        )
        expect_status(valid, 204, "DELETE /match valid delete")


def test_admin_teams_get(ctx: TestContext) -> None:
    url = f"{ctx.base_url}/admin/teams"

    unauthorized = requests.get(url, timeout=ctx.timeout_seconds)
    expect_status(unauthorized, 401, "GET /admin/teams no auth")

    valid = ctx.session.get(url, headers=auth_headers(ctx), timeout=ctx.timeout_seconds)
    expect_status(valid, 200, "GET /admin/teams valid auth")

    try:
        teams = valid.json()
    except ValueError as exc:
        raise TestFailure(
            f"GET /admin/teams valid auth: response body is not valid JSON: {valid.text!r}"
        ) from exc

    if not isinstance(teams, list):
        raise TestFailure("GET /admin/teams valid auth: expected JSON array")


def test_admin_teams_create(ctx: TestContext) -> None:
    url = f"{ctx.base_url}/admin/teams"
    team_name = f"TestTeam-{uuid.uuid4().hex[:8]}"

    unauthorized = requests.post(
        url,
        json={"team_name": team_name, "atk_strength": 1.5, "def_strength": 0.8},
        timeout=ctx.timeout_seconds,
    )
    expect_status(unauthorized, 401, "POST /admin/teams no auth")

    malformed = ctx.session.post(
        url,
        data="{",
        headers={"Content-Type": "application/json", **auth_headers(ctx)},
        timeout=ctx.timeout_seconds,
    )
    expect_status(malformed, 400, "POST /admin/teams malformed JSON")

    empty_name = ctx.session.post(
        url,
        json={"team_name": "", "atk_strength": 1.0, "def_strength": 1.0},
        headers=auth_headers(ctx),
        timeout=ctx.timeout_seconds,
    )
    expect_status(empty_name, 400, "POST /admin/teams empty team_name")

    created = ctx.session.post(
        url,
        json={"team_name": team_name, "atk_strength": 1.5, "def_strength": 0.8},
        headers=auth_headers(ctx),
        timeout=ctx.timeout_seconds,
    )
    expect_status(created, 201, "POST /admin/teams valid create")

    body = expect_json_object(created, "POST /admin/teams valid create")
    team_id = body.get("team_id")
    if not isinstance(team_id, str) or not team_id:
        raise TestFailure("POST /admin/teams valid create: missing team_id")
    if body.get("team_name") != team_name:
        raise TestFailure("POST /admin/teams valid create: team_name mismatch")
    if body.get("atk_strength") != 1.5:
        raise TestFailure("POST /admin/teams valid create: atk_strength mismatch")
    if body.get("def_strength") != 0.8:
        raise TestFailure("POST /admin/teams valid create: def_strength mismatch")

    ctx.created_team_id = team_id

    get_after = ctx.session.get(
        url, headers=auth_headers(ctx), timeout=ctx.timeout_seconds
    )
    expect_status(get_after, 200, "GET /admin/teams after create")
    teams_after = get_after.json()
    if not any(
        isinstance(t, dict) and t.get("team_id") == team_id for t in teams_after
    ):
        raise TestFailure("GET /admin/teams after create: created team not in list")


def test_admin_teams_update(ctx: TestContext) -> None:
    if not ctx.created_team_id:
        raise TestFailure("PUT /admin/teams: created team_id missing")

    url = f"{ctx.base_url}/admin/teams"
    updated_name = f"Updated-{uuid.uuid4().hex[:8]}"

    unauthorized = requests.put(
        url,
        json={
            "team_id": ctx.created_team_id,
            "team_name": updated_name,
            "atk_strength": 2.0,
            "def_strength": 1.2,
        },
        timeout=ctx.timeout_seconds,
    )
    expect_status(unauthorized, 401, "PUT /admin/teams no auth")

    malformed = ctx.session.put(
        url,
        data="{",
        headers={"Content-Type": "application/json", **auth_headers(ctx)},
        timeout=ctx.timeout_seconds,
    )
    expect_status(malformed, 400, "PUT /admin/teams malformed JSON")

    missing_id = ctx.session.put(
        url,
        json={
            "team_id": "",
            "team_name": updated_name,
            "atk_strength": 2.0,
            "def_strength": 1.2,
        },
        headers=auth_headers(ctx),
        timeout=ctx.timeout_seconds,
    )
    expect_status(missing_id, 400, "PUT /admin/teams missing team_id")

    missing_name = ctx.session.put(
        url,
        json={
            "team_id": ctx.created_team_id,
            "team_name": "",
            "atk_strength": 2.0,
            "def_strength": 1.2,
        },
        headers=auth_headers(ctx),
        timeout=ctx.timeout_seconds,
    )
    expect_status(missing_name, 400, "PUT /admin/teams missing team_name")

    updated = ctx.session.put(
        url,
        json={
            "team_id": ctx.created_team_id,
            "team_name": updated_name,
            "atk_strength": 2.0,
            "def_strength": 1.2,
        },
        headers=auth_headers(ctx),
        timeout=ctx.timeout_seconds,
    )
    expect_status(updated, 200, "PUT /admin/teams valid update")

    body = expect_json_object(updated, "PUT /admin/teams valid update")
    if body.get("team_name") != updated_name:
        raise TestFailure("PUT /admin/teams valid update: team_name not updated")
    if body.get("atk_strength") != 2.0:
        raise TestFailure("PUT /admin/teams valid update: atk_strength not updated")
    if body.get("def_strength") != 1.2:
        raise TestFailure("PUT /admin/teams valid update: def_strength not updated")


def test_admin_teams_delete(ctx: TestContext) -> None:
    if not ctx.created_team_id:
        raise TestFailure("DELETE /admin/teams: created team_id missing")

    url = f"{ctx.base_url}/admin/teams"

    unauthorized = requests.delete(
        url, params={"team_id": ctx.created_team_id}, timeout=ctx.timeout_seconds
    )
    expect_status(unauthorized, 401, "DELETE /admin/teams no auth")

    missing_id = ctx.session.delete(
        url, headers=auth_headers(ctx), timeout=ctx.timeout_seconds
    )
    expect_status(missing_id, 400, "DELETE /admin/teams missing team_id")

    valid = ctx.session.delete(
        url,
        params={"team_id": ctx.created_team_id},
        headers=auth_headers(ctx),
        timeout=ctx.timeout_seconds,
    )
    expect_status(valid, 200, "DELETE /admin/teams valid delete")

    get_after = ctx.session.get(
        url, headers=auth_headers(ctx), timeout=ctx.timeout_seconds
    )
    expect_status(get_after, 200, "GET /admin/teams after delete")
    teams_after = get_after.json()
    if any(
        isinstance(t, dict) and t.get("team_id") == ctx.created_team_id
        for t in teams_after
    ):
        raise TestFailure("DELETE /admin/teams: team still present after deletion")

    ctx.created_team_id = None


def test_admin_teams_upload(ctx: TestContext) -> None:
    url = f"{ctx.base_url}/admin/teams/upload"

    unauthorized = requests.post(url, timeout=ctx.timeout_seconds)
    expect_status(unauthorized, 401, "POST /admin/teams/upload no auth")

    no_file = ctx.session.post(
        url, headers=auth_headers(ctx), timeout=ctx.timeout_seconds
    )
    expect_status(no_file, 400, "POST /admin/teams/upload no file")

    bad_csv = "wrong,header\nfoo,1.0\n"
    bad_resp = ctx.session.post(
        url,
        files={"file": ("teams.csv", bad_csv, "text/csv")},
        headers=auth_headers(ctx),
        timeout=ctx.timeout_seconds,
    )
    expect_status(bad_resp, 400, "POST /admin/teams/upload bad header")

    empty_csv = "team_name,atk_strength,def_strength\n"
    empty_resp = ctx.session.post(
        url,
        files={"file": ("teams.csv", empty_csv, "text/csv")},
        headers=auth_headers(ctx),
        timeout=ctx.timeout_seconds,
    )
    expect_status(empty_resp, 400, "POST /admin/teams/upload empty CSV")

    team_name = f"CSVTeam-{uuid.uuid4().hex[:8]}"
    valid_csv = f"team_name,atk_strength,def_strength\n{team_name},1.3,0.9\n"
    valid_resp = ctx.session.post(
        url,
        files={"file": ("teams.csv", valid_csv, "text/csv")},
        headers=auth_headers(ctx),
        timeout=ctx.timeout_seconds,
    )
    expect_status(valid_resp, 200, "POST /admin/teams/upload valid")

    body = expect_json_object(valid_resp, "POST /admin/teams/upload valid")
    if body.get("upserted", 0) < 1:
        raise TestFailure("POST /admin/teams/upload valid: expected upserted >= 1")

    get_resp = ctx.session.get(
        f"{ctx.base_url}/admin/teams",
        headers=auth_headers(ctx),
        timeout=ctx.timeout_seconds,
    )
    teams = get_resp.json()
    if not any(t.get("team_name") == team_name for t in teams):
        raise TestFailure("POST /admin/teams/upload: team not found after upload")

    uploaded_team = next(t for t in teams if t.get("team_name") == team_name)
    cleanup = ctx.session.delete(
        f"{ctx.base_url}/admin/teams",
        params={"team_id": uploaded_team["team_id"]},
        headers=auth_headers(ctx),
        timeout=ctx.timeout_seconds,
    )
    expect_status(cleanup, 200, "DELETE /admin/teams upload cleanup")


def test_auth_logout(ctx: TestContext) -> None:
    url = f"{ctx.base_url}/auth/logout"

    first = ctx.session.delete(url, timeout=ctx.timeout_seconds)
    expect_status(first, 204, "DELETE /auth/logout first request")

    second = ctx.session.delete(url, timeout=ctx.timeout_seconds)
    expect_status(second, 204, "DELETE /auth/logout second request")


def test_system_healthz(ctx: TestContext) -> None:
    response = requests.get(f"{ctx.base_url}/healthz", timeout=ctx.timeout_seconds)
    expect_status(response, 200, "GET /healthz")


def test_system_config(ctx: TestContext) -> None:
    response = requests.get(f"{ctx.base_url}/config", timeout=ctx.timeout_seconds)
    expect_status(response, 200, "GET /config")


def test_system_info(ctx: TestContext) -> None:
    response = requests.get(f"{ctx.base_url}/info", timeout=ctx.timeout_seconds)
    expect_status(response, 200, "GET /info")


def run(name: str, fn: TestFn, ctx: TestContext) -> None:
    try:
        fn(ctx)
        print(f"PASS {name}")
    except Exception as exc:  # pragma: no cover - integration test harness
        raise TestFailure(f"{name} failed: {exc}") from exc


def build_context() -> TestContext:
    base_url = os.getenv("API_BASE_URL", "http://localhost:8000").rstrip("/")
    admin_username = os.getenv("ADMIN_USERNAME", "admin")
    admin_phone_number = os.getenv("ADMIN_PHONE_NUMBER", "447700900000")
    admin_password = os.getenv("ADMIN_PASSWORD", "password")
    refresh_cookie_name = os.getenv("REFRESH_COOKIE_NAME", "X-Refresh-Token")
    timeout_seconds = float(os.getenv("REQUEST_TIMEOUT_SECONDS", "10"))

    return TestContext(
        base_url=base_url,
        admin_username=admin_username,
        admin_phone_number=admin_phone_number,
        admin_password=admin_password,
        original_admin_password=admin_password,
        refresh_cookie_name=refresh_cookie_name,
        timeout_seconds=timeout_seconds,
        session=requests.Session(),
    )


def main() -> int:
    ctx = build_context()
    wait_for_api_ready(ctx)

    tests: list[tuple[str, TestFn]] = [
        ("auth_login", test_auth_login),
        ("auth_refresh", test_auth_refresh),
        ("auth_display", test_auth_display),
        ("auth_update_username", test_auth_update_username),
        ("auth_update_password", test_auth_update_password),
        ("auth_delete", test_auth_delete),
        ("auth_verify_check", test_auth_verify_check),
        ("admin_users", test_admin_users),
        ("admin_update_user_password", test_admin_update_user_password),
        ("admin_create_user", test_admin_create_user),
        ("prediction_config_get", test_prediction_config_get),
        ("admin_matches_cutoff_update", test_admin_matches_cutoff_update),
        ("match_get", test_match_get),
        ("match_create", test_match_create),
        ("match_update", test_match_update),
        ("match_create_with_match_day", test_match_create_with_match_day),
        ("match_day_all", test_match_day_all),
        ("match_day_get", test_match_day_get),
        ("match_full_day", test_match_full_day),
        ("match_full", test_match_full),
        ("match_day_current_next", test_match_day_current_next),
        ("points_get", test_points_get),
        ("points_leaderboard", test_points_leaderboard),
        ("points_calculate", test_points_calculate),
        ("prediction_get", test_prediction_get),
        ("prediction_day_get", test_prediction_day_get),
        ("prediction_matrix_get", test_prediction_matrix_get),
        ("prediction_update", test_prediction_update),
        ("match_delete", test_match_delete),
        ("admin_teams_get", test_admin_teams_get),
        ("admin_teams_create", test_admin_teams_create),
        ("admin_teams_update", test_admin_teams_update),
        ("admin_teams_delete", test_admin_teams_delete),
        ("admin_teams_upload", test_admin_teams_upload),
        ("auth_logout", test_auth_logout),
        ("system_healthz", test_system_healthz),
        ("system_config", test_system_config),
        ("system_info", test_system_info),
    ]

    for name, fn in tests:
        run(name, fn, ctx)

    print("All integration checks passed.")
    return 0


if __name__ == "__main__":
    try:
        raise SystemExit(main())
    except TestFailure as exc:
        print(f"FAIL {exc}", file=sys.stderr)
        raise SystemExit(1) from exc
