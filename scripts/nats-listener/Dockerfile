FROM ghcr.io/astral-sh/uv:python3.13-bookworm-slim

WORKDIR /app

ENV UV_COMPILE_BYTECODE=1 \
    UV_LINK_MODE=copy \
    PYTHONUNBUFFERED=1

COPY pyproject.toml uv.lock README.md ./
COPY src ./src
RUN uv sync --frozen --no-dev

RUN useradd --uid 10001 --no-create-home listener
USER 10001

ENV NATS_URL=nats://nats:4222 \
    NATS_SUBJECT=printer.>

CMD ["/app/.venv/bin/nats-listener"]
