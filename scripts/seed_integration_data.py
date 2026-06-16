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


@dataclass
class ImminentMatchSeedTarget:
    match_id: str
    match_datetime_utc: str
    home: str
    away: str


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
) -> tuple[int, ImminentMatchSeedTarget]:
    created = 0
    imminent_target: ImminentMatchSeedTarget | None = None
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

            try:
                match_payload = response.json()
            except ValueError as exc:
                raise SeedFailure("POST /match response is not valid JSON") from exc

            match_id = match_payload.get("match_id")
            if not isinstance(match_id, str) or not match_id:
                raise SeedFailure("POST /match response missing match_id")

            if match_day == 1 and match_index == 1:
                imminent_target = ImminentMatchSeedTarget(
                    match_id=match_id,
                    match_datetime_utc=payload["match_datetime_utc"],
                    home=payload["home"],
                    away=payload["away"],
                )

            created += 1

    if imminent_target is None:
        raise SeedFailure("imminent match id was not created")

    return created, imminent_target


def login_user(session: Session, cfg: SeedConfig, username: str, password: str) -> str:
    response = session.post(
        f"{cfg.base_url}/auth/login",
        json={"username": username, "password": password},
        timeout=cfg.timeout_seconds,
    )
    expect_status(response, 202, f"POST /auth/login ({username})")
    return expect_access_token(response)


def get_prediction_cutoff_hours_before(
    session: Session, cfg: SeedConfig
) -> int:
    response = session.get(
        f"{cfg.base_url}/prediction/config",
        timeout=cfg.timeout_seconds,
    )
    expect_status(response, 200, "GET /prediction/config")

    try:
        payload = response.json()
    except ValueError as exc:
        raise SeedFailure("GET /prediction/config response is not valid JSON") from exc

    if not isinstance(payload, dict):
        raise SeedFailure("GET /prediction/config response must be a JSON object")

    cutoff = payload.get("prediction_cutoff_hours_before")
    if not isinstance(cutoff, int) or cutoff < 0:
        raise SeedFailure(
            "GET /prediction/config missing prediction_cutoff_hours_before"
        )
    return cutoff


def update_prediction_cutoff_hours_before(
    session: Session,
    cfg: SeedConfig,
    auth_headers: dict[str, str],
    cutoff_hours_before: int,
) -> None:
    response = session.put(
        f"{cfg.base_url}/admin/matches/cutoff",
        json={"prediction_cutoff_hours_before": cutoff_hours_before},
        headers=auth_headers,
        timeout=cfg.timeout_seconds,
    )
    expect_status(
        response,
        202,
        f"PUT /admin/matches/cutoff ({cutoff_hours_before})",
    )


def seed_imminent_match_predictions(
    cfg: SeedConfig,
    imminent_target: ImminentMatchSeedTarget,
) -> tuple[int, int]:
    seeded_users_count = 0
    seeded_predictions_count = 0
    deterministic_scores: list[tuple[int, int]] = [
        (0, 0),
        (1, 0),
        (1, 1),
        (2, 1),
        (2, 2),
    ]

    for index in range(1, 6):
        username = f"seed-user-{index:02d}"
        home_goals, away_goals = deterministic_scores[index - 1]

        user_session = requests.Session()
        access_token = login_user(user_session, cfg, username, cfg.new_user_password)
        user_headers = {"Authorization": access_token}

        predictions_response = user_session.get(
            f"{cfg.base_url}/prediction",
            headers=user_headers,
            timeout=cfg.timeout_seconds,
        )
        expect_status(predictions_response, 200, f"GET /prediction ({username})")

        try:
            predictions_payload = predictions_response.json()
        except ValueError as exc:
            raise SeedFailure(f"GET /prediction ({username}) returned invalid JSON") from exc

        if not isinstance(predictions_payload, list):
            raise SeedFailure(f"GET /prediction ({username}) must return a JSON list")

        imminent_prediction_ids: list[str] = []
        for prediction in predictions_payload:
            if not isinstance(prediction, dict):
                continue

            match = prediction.get("match")
            if not isinstance(match, dict):
                continue

            if (
                match.get("home") == imminent_target.home
                and match.get("away") == imminent_target.away
                and match.get("match_datetime_utc") == imminent_target.match_datetime_utc
            ):
                prediction_id = prediction.get("prediction_id")
                if isinstance(prediction_id, str) and prediction_id:
                    imminent_prediction_ids.append(prediction_id)

        if len(imminent_prediction_ids) == 0:
            raise SeedFailure(f"Could not find imminent match prediction for user {username}")

        updates = [
            {
                "prediction_id": prediction_id,
                "home_goals": home_goals,
                "away_goals": away_goals,
                "penalties": None,
            }
            for prediction_id in imminent_prediction_ids
        ]

        update_response = user_session.put(
            f"{cfg.base_url}/prediction",
            json=updates,
            headers=user_headers,
            timeout=cfg.timeout_seconds,
        )
        expect_status(update_response, 202, f"PUT /prediction ({username})")
        seeded_users_count += 1
        seeded_predictions_count += len(imminent_prediction_ids)

    return seeded_users_count, seeded_predictions_count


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

    matches_created, imminent_target = create_matches(session, cfg, auth_headers)
    users_created, users_skipped = create_users(session, cfg, auth_headers)

    original_cutoff = get_prediction_cutoff_hours_before(session, cfg)
    if original_cutoff != 0:
        update_prediction_cutoff_hours_before(session, cfg, auth_headers, 0)

    try:
        imminent_seeded_users, imminent_seeded_predictions = seed_imminent_match_predictions(
            cfg,
            imminent_target,
        )
    finally:
        if original_cutoff != 0:
            update_prediction_cutoff_hours_before(
                session,
                cfg,
                auth_headers,
                original_cutoff,
            )

    print(f"Created {matches_created} matches across 4 match days.")
    print(
        "Seeded deterministic imminent-match predictions: "
        f"users_seeded={imminent_seeded_users}, "
        f"predictions_seeded={imminent_seeded_predictions}, "
        f"primary_match_id={imminent_target.match_id}, "
        f"fixture={imminent_target.home} vs {imminent_target.away} @ {imminent_target.match_datetime_utc}."
    )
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
