import unittest

import httpx
from predict.services.go_auth import GoAuthClient, UnauthorizedError, UpstreamAuthError


class GoAuthClientTests(unittest.IsolatedAsyncioTestCase):
    async def test_validate_admin_token_accepts_admin_user(self) -> None:
        def handler(request: httpx.Request) -> httpx.Response:
            self.assertEqual(str(request.url), "http://go-api.local/auth/display")
            self.assertEqual(request.headers.get("Authorization"), "admin-token")
            return httpx.Response(
                status_code=200,
                json={"username": "admin", "is_admin": True},
            )

        transport = httpx.MockTransport(handler)
        async with httpx.AsyncClient(transport=transport) as http_client:
            auth_client = GoAuthClient(
                base_url="http://go-api.local",
                http_client=http_client,
            )
            user = await auth_client.validate_admin_token("admin-token")

        self.assertEqual(user.username, "admin")
        self.assertTrue(user.is_admin)

    async def test_validate_admin_token_rejects_missing_token(self) -> None:
        auth_client = GoAuthClient(base_url="http://go-api.local")

        with self.assertRaises(UnauthorizedError):
            await auth_client.validate_admin_token(None)

        await auth_client.close()

    async def test_validate_admin_token_rejects_non_admin(self) -> None:
        def handler(_: httpx.Request) -> httpx.Response:
            return httpx.Response(
                status_code=200,
                json={"username": "user", "is_admin": False},
            )

        transport = httpx.MockTransport(handler)
        async with httpx.AsyncClient(transport=transport) as http_client:
            auth_client = GoAuthClient(
                base_url="http://go-api.local",
                http_client=http_client,
            )
            with self.assertRaises(UnauthorizedError):
                await auth_client.validate_admin_token("non-admin-token")

    async def test_validate_admin_token_raises_upstream_error_on_5xx(self) -> None:
        def handler(_: httpx.Request) -> httpx.Response:
            return httpx.Response(status_code=503, json={"error": "unavailable"})

        transport = httpx.MockTransport(handler)
        async with httpx.AsyncClient(transport=transport) as http_client:
            auth_client = GoAuthClient(
                base_url="http://go-api.local",
                http_client=http_client,
            )
            with self.assertRaises(UpstreamAuthError):
                await auth_client.validate_admin_token("admin-token")

    async def test_validate_admin_token_raises_upstream_error_on_network_failure(
        self,
    ) -> None:
        def handler(request: httpx.Request) -> httpx.Response:
            raise httpx.ConnectError("connection failed", request=request)

        transport = httpx.MockTransport(handler)
        async with httpx.AsyncClient(transport=transport) as http_client:
            auth_client = GoAuthClient(
                base_url="http://go-api.local",
                http_client=http_client,
            )
            with self.assertRaises(UpstreamAuthError):
                await auth_client.validate_admin_token("admin-token")


if __name__ == "__main__":
    unittest.main()
