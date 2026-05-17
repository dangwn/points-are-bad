import os
from collections.abc import Mapping, Sequence

import streamlit as st

from predict.admin_api_client import (
    APIClientError,
    AuthError,
    AuthorizationError,
    fetch_admin_teams,
    login_admin,
)
from predict.model.predictor import Predictor
from predict.model.xg_provider import XGProvider

PREDICT_API_BASE_URL_ENV = "PREDICT_API_BASE_URL"
DEFAULT_PREDICT_API_BASE_URL = "http://localhost:8000"


class InsufficientTeamDataError(Exception):
    pass


def api_base_url() -> str:
    return os.getenv(PREDICT_API_BASE_URL_ENV, DEFAULT_PREDICT_API_BASE_URL)


def team_names_from_rows(rows: Sequence[Mapping[str, object]]) -> list[str]:
    names = {
        str(row["team_name"]).strip()
        for row in rows
        if isinstance(row.get("team_name"), str) and str(row["team_name"]).strip()
    }
    return sorted(names, key=str.casefold)


def prediction_blocker_message(
    *,
    access_token: str,
    team_names: Sequence[str],
    predictor: Predictor | None,
) -> str | None:
    if access_token.strip() == "":
        return "Log in as an admin to use predictions."

    if predictor is None or len(team_names) < 2:
        return "At least two teams are required to make a prediction. Refresh team data after teams are loaded."

    return None


def refresh_predictor_data(
    base_url: str, access_token: str
) -> tuple[Predictor, list[str]]:
    rows = fetch_admin_teams(base_url=base_url, access_token=access_token)
    team_names = team_names_from_rows(rows)

    if len(team_names) < 2:
        raise InsufficientTeamDataError(
            "At least two teams are required to make a prediction. Load teams in the admin flow, then refresh."
        )

    provider = XGProvider.from_rows(rows)
    predictor = Predictor(provider=provider)
    return predictor, team_names


def initialize_session_state() -> None:
    st.session_state.setdefault("auth_token", "")
    st.session_state.setdefault("predictor", None)
    st.session_state.setdefault("team_names", [])


def clear_prediction_state() -> None:
    existing_predictor = st.session_state.get("predictor")
    if isinstance(existing_predictor, Predictor):
        existing_predictor.clear_cache()
    st.session_state["predictor"] = None
    st.session_state["team_names"] = []


def clear_auth_state() -> None:
    st.session_state["auth_token"] = ""
    clear_prediction_state()


def apply_refresh(base_url: str) -> None:
    access_token = str(st.session_state.get("auth_token", ""))
    predictor, team_names = refresh_predictor_data(
        base_url=base_url,
        access_token=access_token,
    )

    clear_prediction_state()
    st.session_state["predictor"] = predictor
    st.session_state["team_names"] = team_names


def _handle_refresh_request(base_url: str) -> None:
    try:
        apply_refresh(base_url=base_url)
    except AuthorizationError:
        clear_auth_state()
        st.error("Admin session is invalid or expired. Please log in again.")
        return
    except InsufficientTeamDataError as exc:
        clear_prediction_state()
        st.warning(str(exc))
        return
    except APIClientError as exc:
        st.error(f"Failed to refresh team data: {exc}")
        return

    st.success("Team data refreshed.")


def _handle_login_submit(base_url: str, username: str, password: str) -> None:
    try:
        token = login_admin(base_url=base_url, username=username, password=password)
    except AuthError as exc:
        clear_auth_state()
        st.error(str(exc))
        return
    except APIClientError as exc:
        clear_auth_state()
        st.error(f"Login failed: {exc}")
        return

    st.session_state["auth_token"] = token
    _handle_refresh_request(base_url=base_url)


def validate_team_selection(home: str, away: str) -> str | None:
    if home.strip().lower() == away.strip().lower():
        return "Home and away teams must be different."
    return None


def predict_score(
    predictor: Predictor,
    home: str,
    away: str,
    n_sims: int,
    use_best_ev: bool,
) -> tuple[int, int]:
    samples = int(n_sims)
    if use_best_ev:
        return predictor.get_best_ev_prediction(home, away, n_samples=samples)
    return predictor.make_prediction(home, away, n_samples=samples)


def format_prediction(home: str, away: str, score: tuple[int, int]) -> str:
    return f"Predicted score: {home} {score[0]} - {score[1]} {away}"


def main() -> None:
    st.set_page_config(page_title="PAB Predictor", page_icon=":soccer:")
    st.title("PAB Predictor")
    st.caption("Admin login is required to use predictions.")

    initialize_session_state()
    base_url = api_base_url()
    st.caption(f"API: {base_url}")

    auth_token = str(st.session_state.get("auth_token", ""))

    if auth_token == "":
        with st.form("admin-login"):
            username = st.text_input("Admin username")
            password = st.text_input("Admin password", type="password")
            submitted = st.form_submit_button("Log in", type="primary")

        if submitted:
            _handle_login_submit(
                base_url=base_url, username=username, password=password
            )
            auth_token = str(st.session_state.get("auth_token", ""))

    if auth_token == "":
        st.info("Log in with an admin account to load teams and make predictions.")
        return

    session_controls = st.columns(2)
    with session_controls[0]:
        if st.button("Refresh team data"):
            _handle_refresh_request(base_url=base_url)
    with session_controls[1]:
        if st.button("Log out"):
            clear_auth_state()
            st.rerun()

    predictor = st.session_state.get("predictor")
    if not isinstance(predictor, Predictor):
        predictor = None

    teams = st.session_state.get("team_names", [])
    if not isinstance(teams, list):
        teams = []

    blocker = prediction_blocker_message(
        access_token=auth_token,
        team_names=teams,
        predictor=predictor,
    )
    if blocker is not None:
        st.warning(blocker)
        return

    if predictor is None:
        st.error("Predictor is not available. Refresh team data.")
        return

    left, right = st.columns(2)
    with left:
        home_team = st.selectbox("Home team", options=teams, index=0)
    with right:
        away_team = st.selectbox("Away team", options=teams, index=1)

    n_sims = st.number_input(
        "Number of simulations",
        min_value=1,
        value=100,
        step=1,
        format="%d",
    )
    use_best_ev = st.checkbox("Best EV prediction", value=False)

    if st.button("Predict", type="primary"):
        error = validate_team_selection(home_team, away_team)
        if error is not None:
            st.error(error)
            return

        try:
            prediction = predict_score(
                predictor=predictor,
                home=home_team,
                away=away_team,
                n_sims=int(n_sims),
                use_best_ev=use_best_ev,
            )
        except Exception as exc:
            st.error(f"Failed to make prediction: {exc}")
            return

        st.success(format_prediction(home_team, away_team, prediction))


if __name__ == "__main__":
    main()
