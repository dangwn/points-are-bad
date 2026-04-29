from requests import Session, Response
from config import *
import time
import logging

logger: logging.Logger = logging.getLogger(__name__)
logger.setLevel(logging.INFO)

def main() -> None:
    sess = Session()
    
    while True:
        print("Trying to create admin user...")
        url: str = f"{AUTH_SERVER_URL}/v1/create"
        resp: Response = sess.post(
            url=url,
            json={
                "email": EMAIL,
                "username": USERNAME,
                "password": PASSWORD,
            },
        )
        if resp.status_code == 201:
            logger.info("Admin user successfully created")
            break
        
        logger.warning("Request returned status code: ", resp.status_code)
        try:
            logger.warning("JSON: ", resp.json())
        except:
            logger.warning("Could not load response json")
        time.sleep(5)


if __name__ == "__main__":
    main()
