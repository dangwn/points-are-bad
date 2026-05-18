FROM python:3.13-slim

ENV PYTHONDONTWRITEBYTECODE=1 \
    PYTHONUNBUFFERED=1 \
    PIP_NO_CACHE_DIR=1

WORKDIR /app

COPY pyproject.toml uv.lock README.md ./
COPY src ./src
COPY data ./data

RUN pip install --upgrade pip && pip install .

EXPOSE 9000

CMD ["uvicorn", "predict.main:app", "--host", "0.0.0.0", "--port", "9000"]
