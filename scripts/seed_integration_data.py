from __future__ import annotations

import os
import sys
from dataclasses import dataclass
from datetime import datetime, timedelta, timezone

import requests
from requests import Response, Session


class SeedFailure(Exception):
    pass


@dataclass
class SeedConfig:
    base_url: str
    admin_username: str
    admin_password: str
    timeout_seconds: float
    new_user_password: str
    phone_prefix: str
    phone_start: int


def expect_status(response: Response, expected: int, label: str) -> None:
    if response.status_code != expected:
        raise SeedFailure(
            f"{label}: expected {expected}, got {response.status_code}, body={response.text!r}"
        )


def expect_access_token(response: Response) -> str:
    try:
        payload = response.json()
    except ValueError as exc:
        raise SeedFailure(
            f"login response is not valid JSON: {response.text!r}"
        ) from exc

    if not isinstance(payload, dict):
        raise SeedFailure("login response must be a JSON object")

    access_token = payload.get("access_token")
    if not isinstance(access_token, str) or not access_token:
        raise SeedFailure("login response missing access_token")
    return access_token


def build_config() -> SeedConfig:
    return SeedConfig(
        base_url=os.getenv("API_BASE_URL", "http://localhost:8000").rstrip("/"),
        admin_username=os.getenv("ADMIN_USERNAME", "admin"),
        admin_password=os.getenv("ADMIN_PASSWORD", "password"),
        timeout_seconds=float(os.getenv("REQUEST_TIMEOUT_SECONDS", "10")),
        new_user_password=os.getenv("SEED_USER_PASSWORD", "password"),
        phone_prefix=os.getenv("SEED_USER_PHONE_PREFIX", "44770091"),
        phone_start=int(os.getenv("SEED_USER_PHONE_START", "1000")),
    )


def login_admin(session: Session, cfg: SeedConfig) -> str:
    response = session.post(
        f"{cfg.base_url}/auth/login",
        json={"username": cfg.admin_username, "password": cfg.admin_password},
        timeout=cfg.timeout_seconds,
    )
    expect_status(response, 202, "POST /auth/login")
    return expect_access_token(response)


def create_matches(
    session: Session, cfg: SeedConfig, auth_headers: dict[str, str]
) -> int:
    created = 0
    now_utc = datetime.now(timezone.utc)
    imminent_kickoff = (now_utc + timedelta(hours=1)).replace(
        minute=0,
        second=0,
        microsecond=0,
    )
    start_time = (now_utc + timedelta(days=1)).replace(
        minute=0,
        second=0,
        microsecond=0,
    )

    for match_day in range(1, 5):
        for match_index in range(1, 6):
            if match_day == 1 and match_index == 1:
                kickoff = imminent_kickoff
            else:
                kickoff = start_time + timedelta(
                    days=match_day - 1, hours=(match_index - 1) * 2
                )
            payload = {
                "match_datetime_utc": kickoff.isoformat().replace("+00:00", "Z"),
                "home": f"Team-{match_day}-{match_index}-A",
                "away": f"Team-{match_day}-{match_index}-B",
                "match_day": match_day,
            }
            response = session.post(
                f"{cfg.base_url}/match",
                json=payload,
                headers=auth_headers,
                timeout=cfg.timeout_seconds,
            )
            expect_status(
                response, 201, f"POST /match (day={match_day}, match={match_index})"
            )
            created += 1

    return created


def create_users(
    session: Session, cfg: SeedConfig, auth_headers: dict[str, str]
) -> tuple[int, int]:
    created = 0
    skipped_existing = 0

    for index in range(1, 6):
        username = f"seed-user-{index:02d}"
        phone_number = f"{cfg.phone_prefix}{cfg.phone_start + index:04d}"
        response = session.post(
            f"{cfg.base_url}/admin/users",
            json={
                "username": username,
                "phone_number": phone_number,
                "password": cfg.new_user_password,
                "is_admin": False,
            },
            headers=auth_headers,
            timeout=cfg.timeout_seconds,
        )

        if response.status_code == 201:
            created += 1
            continue

        if response.status_code == 403:
            skipped_existing += 1
            continue

        raise SeedFailure(
            f"POST /admin/users ({username}): expected 201 or 403, "
            f"got {response.status_code}, body={response.text!r}"
        )

    return created, skipped_existing


def main() -> int:
    cfg = build_config()
    session = requests.Session()

    access_token = login_admin(session, cfg)
    auth_headers = {"Authorization": access_token}

    matches_created = create_matches(session, cfg, auth_headers)
    users_created, users_skipped = create_users(session, cfg, auth_headers)

    print(f"Created {matches_created} matches across 4 match days.")
    print(
        "User creation complete: "
        f"created={users_created}, skipped_existing={users_skipped}, total_attempted=5."
    )
    return 0


if __name__ == "__main__":
    try:
        raise SystemExit(main())
    except SeedFailure as exc:
        print(f"FAIL {exc}", file=sys.stderr)
        raise SystemExit(1) from exc
