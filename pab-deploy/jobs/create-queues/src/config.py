import os

QUEUE_STRING: str = os.getenv("QUEUES", "email-verify,heartbeat")
QUEUES: list[str] = QUEUE_STRING.split(",")

RABBITMQ_HOST: str = os.getenv("RABBITMQ_HOST", "rabbitmq")
RABBITMQ_PORT: int = int(os.getenv("RABBITMQ_PORT", 15672))
RABBITMQ_USERNAME: str = os.getenv("RABBITMQ_USERNAME", "guest")
RABBITMQ_PASSWORD: str = os.getenv("RABBITMQ_PASSWORD", "guest")
RABBITMQ_VHOST: str = "%2F"
