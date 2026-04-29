import os

__all__ = [
    "AUTH_SERVER_URL", "USERNAME", "EMAIL", "PASSWORD"
]

AUTH_SERVER_URL: str = os.getenv("AUTH_SERVER_URL", "http://auth-server:9001")

USERNAME: str = os.getenv("USERNAME", "dan")
EMAIL: str = os.getenv("EMAIL", "dan@dan.com")
PASSWORD: str = os.getenv("PASSWORD", "password")
