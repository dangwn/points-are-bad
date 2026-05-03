# docker build -t pointsarebad/db-migrations .
FROM --platform=linux/amd64 python:3.11-slim

WORKDIR /app

COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt
RUN rm -f requirements.txt

COPY ./src .

CMD ["python", "run_migrations.py"]
