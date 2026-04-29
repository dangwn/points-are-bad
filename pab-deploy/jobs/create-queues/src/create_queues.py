from requests import Session
from requests.auth import HTTPBasicAuth
from typing import Any
from functools import cached_property
import logging
import config as c

class RabbitMQAdmin:
    def __init__(
        self,
        host: str = c.RABBITMQ_HOST,
        port: int | str = c.RABBITMQ_PORT,
        username: str = c.RABBITMQ_USERNAME,
        password: str = c.RABBITMQ_PASSWORD,
        vhost: str = c.RABBITMQ_VHOST,
    ) -> None:
        self.base_url: str = f"http://{host}:{port}"
        self.vhost: str = vhost

        self.session: Session = Session()
        self.auth: HTTPBasicAuth = HTTPBasicAuth(username=username, password=password)

        self.logger: logging.Logger = logging.getLogger(__name__)
        self.logger.setLevel(logging.INFO)

    @cached_property
    def exchange_data(self) -> dict[str, Any]:
        return {"type": "direct", "durable": True}
    
    @cached_property
    def queue_data(self) -> dict[str, Any]:
        return {"durable": True}

    def create_exchange(self, name: str, data: dict[str, Any] | None = None) -> None:
        if data is None:
            data = self.exchange_data

        url = f"{self.base_url}/api/exchanges/{self.vhost}/{name}"

        resp = self.session.put(
            url=url, json=data, auth=self.auth
        )
        resp.raise_for_status()
        self.logger.info("Exchange [%s] successfully created", name)

    def create_queue(self, name: str, data: dict[str, Any] | None = None) -> None:
        if data is None:
            data = self.queue_data
        
        url = f"{self.base_url}/api/queues/{self.vhost}/{name}"

        resp = self.session.put(
            url=url, json=data, auth=self.auth,
        )
        resp.raise_for_status()
        self.logger.info("Queue [%s] successfully created", name)

    def bind_queue(
        self, 
        exchange_name: str, 
        queue_name: str, 
        routing_key: str | None = None,
        data: dict[str, Any] | None = None
    ) -> None:
        if data is None:
            data = {}
        if data.get("routing_key") is None:
            if routing_key is None:
                routing_key = exchange_name
            data = {**{"routing_key": routing_key}, **data}

        url = f"{self.base_url}/api/bindings/{self.vhost}/e/{exchange_name}/q/{queue_name}"
        
        resp = self.session.post(
            url=url, json=data, auth=self.auth,
        )
        resp.raise_for_status()
        self.logger.info(
            "Queue [%s] bound to exchange [%s] with key [%s]", 
            queue_name,
            exchange_name,
            data.get("routing_key", ""),
        )


def main():
    rmq = RabbitMQAdmin()
    for q in c.QUEUES:
        rmq.create_queue(name=q)

if __name__ == "__main__":
    main()