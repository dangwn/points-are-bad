import io
import json
import unittest
from urllib.error import HTTPError
from unittest.mock import patch

from predict.admin_api_client import (
    APIClientError,
    AuthError,
    AuthorizationError,
    fetch_admin_teams,
    login_admin,
)


class StubHTTPResponse:
    def __init__(self, payload: object) -> None:
        self._payload = payload

    def __enter__(self):
        return self

    def __exit__(self, exc_type, exc, tb) -> bool:
        return False

    def read(self) -> bytes:
        return json.dumps(self._payload).encode("utf-8")


class AdminAPIClientTests(unittest.TestCase):
    @patch("predict.admin_api_client.urlopen")
    def test_login_admin_returns_token_on_success(self, urlopen_mock) -> None:
        urlopen_mock.return_value = StubHTTPResponse({"access_token": "abc123"})

        token = login_admin(
            base_url="http://localhost:8000",
            username="admin",
            password="password",
        )

        self.assertEqual(token, "abc123")

    @patch("predict.admin_api_client.urlopen")
    def test_login_admin_raises_auth_error_on_unauthorized(self, urlopen_mock) -> None:
        urlopen_mock.side_effect = HTTPError(
            url="http://localhost:8000/auth/login",
            code=401,
            msg="Unauthorized",
            hdrs=None,
            fp=io.BytesIO(b""),
        )

        with self.assertRaises(AuthError):
            login_admin(
                base_url="http://localhost:8000",
                username="admin",
                password="bad-password",
            )

    @patch("predict.admin_api_client.urlopen")
    def test_login_admin_raises_error_on_missing_access_token(self, urlopen_mock) -> None:
        urlopen_mock.return_value = StubHTTPResponse({"token": "missing"})

        with self.assertRaises(APIClientError):
            login_admin(
                base_url="http://localhost:8000",
                username="admin",
                password="password",
            )

    @patch("predict.admin_api_client.urlopen")
    def test_fetch_admin_teams_returns_rows_on_success(self, urlopen_mock) -> None:
        urlopen_mock.return_value = StubHTTPResponse(
            [
                {"team_name": "England", "atk_strength": 1.4, "def_strength": 0.8},
                {"team_name": "Brazil", "atk_strength": 1, "def_strength": 1.1},
            ]
        )

        rows = fetch_admin_teams(base_url="http://localhost:8000", access_token="abc123")

        self.assertEqual(len(rows), 2)
        self.assertEqual(rows[0]["team_name"], "England")
        self.assertEqual(rows[0]["atk_strength"], 1.4)
        self.assertEqual(rows[1]["def_strength"], 1.1)

    @patch("predict.admin_api_client.urlopen")
    def test_fetch_admin_teams_raises_authorization_error(self, urlopen_mock) -> None:
        urlopen_mock.side_effect = HTTPError(
            url="http://localhost:8000/admin/teams",
            code=403,
            msg="Forbidden",
            hdrs=None,
            fp=io.BytesIO(b""),
        )

        with self.assertRaises(AuthorizationError):
            fetch_admin_teams(base_url="http://localhost:8000", access_token="abc123")

    @patch("predict.admin_api_client.urlopen")
    def test_fetch_admin_teams_raises_error_for_malformed_payload(self, urlopen_mock) -> None:
        urlopen_mock.return_value = StubHTTPResponse({"team_name": "England"})

        with self.assertRaises(APIClientError):
            fetch_admin_teams(base_url="http://localhost:8000", access_token="abc123")


if __name__ == "__main__":
    unittest.main()
