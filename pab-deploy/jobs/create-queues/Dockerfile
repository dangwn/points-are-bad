# docker build -t pointsarebad/create-queues .
FROM --platform=linux/amd64 python:3.11-slim

WORKDIR /app

COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt
RUN rm -f requirements.txt

COPY ./src .

CMD ["python", "create_queues.py"]
