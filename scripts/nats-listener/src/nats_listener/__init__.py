import asyncio
import json
import os
from datetime import datetime

import nats

NATS_URL = os.environ.get("NATS_URL", "nats://localhost:4222")
NATS_SUBJECT = os.environ.get("NATS_SUBJECT", "printer.>")


def log_message(client_id, message):
    timestamp = datetime.now().astimezone().isoformat(timespec="seconds")
    print(f"{timestamp} [client_id={client_id}] {message}", flush=True)


async def main():
    nc = await nats.connect(NATS_URL, max_reconnect_attempts=-1)

    async def handler(msg):
        payload = json.dumps(msg.data.decode(), ensure_ascii=False)
        log_message(nc.client_id, f"subject={msg.subject} payload={payload}")

    await nc.subscribe(NATS_SUBJECT, cb=handler)

    log_message(nc.client_id, f"Listening for printer events on {NATS_SUBJECT} at {NATS_URL}")

    try:
        while True:
            await asyncio.sleep(1)
    finally:
        await nc.close()


def run():
    asyncio.run(main())