import asyncio
import nats

async def main():
    nc = await nats.connect("nats://localhost:4222")

    async def handler(msg):
        print(f"Subject: {msg.subject}")
        print(f"Event: {msg.data.decode()}")

    await nc.subscribe("printer.>", cb=handler)

    print("Listening for printer events...")

    try:
        while True:
            await asyncio.sleep(1)
    finally:
        await nc.close()


def run():
    asyncio.run(main())