# NATS listener

The listener logs one line per message, prefixed with the local timestamp and
the listener's server-assigned NATS client ID. This ID identifies the listener
connection, not the publisher, and may change after reconnecting.