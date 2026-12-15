#!/bin/sh
set -eu

exec curl --show-error --fail-with-body http://localhost:8080/api/health
