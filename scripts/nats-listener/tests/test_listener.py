import asyncio
import io
import json
import unittest
from contextlib import redirect_stdout
from types import SimpleNamespace
from unittest.mock import AsyncMock, patch

from nats_listener import main


class ListenerLoggingTests(unittest.IsolatedAsyncioTestCase):
    async def test_messages_are_single_lines_with_current_connection_id(self):
        connection = SimpleNamespace(client_id=12, subscribe=AsyncMock(), close=AsyncMock())
        output = io.StringIO()

        with patch("nats_listener.nats.connect", AsyncMock(return_value=connection)), redirect_stdout(output):
            task = asyncio.create_task(main())
            await asyncio.sleep(0)
            handler = connection.subscribe.call_args.kwargs["cb"]
            await handler(SimpleNamespace(subject="printer.status", data=b"first\nsecond"))
            connection.client_id = 34
            await handler(SimpleNamespace(subject="printer.status", data=b"next"))
            task.cancel()
            with self.assertRaises(asyncio.CancelledError):
                await task

        lines = output.getvalue().splitlines()
        self.assertEqual(len(lines), 3)
        self.assertRegex(lines[0], r"^\d{4}-\d\d-\d\dT\S+ \[client_id=12\] ")
        self.assertRegex(lines[1], r"^\d{4}-\d\d-\d\dT\S+ \[client_id=12\] subject=printer\.status ")
        self.assertEqual(json.loads(lines[1].split(" payload=", 1)[1]), "first\nsecond")
        self.assertIn("[client_id=34] subject=printer.status", lines[2])
        connection.close.assert_awaited_once()
