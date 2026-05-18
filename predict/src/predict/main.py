from __future__ import annotations

import uvicorn

from predict.api.app import create_app

app = create_app()


def main() -> None:
    """Runs the predict service with a local uvicorn server."""

    uvicorn.run("predict.main:app", host="0.0.0.0", port=9000)
