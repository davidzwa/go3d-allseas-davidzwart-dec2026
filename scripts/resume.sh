#!/bin/sh
set -eu

printf 'Calling...\n'
curl --show-error --fail-with-body -X POST http://localhost:8080/api/print-control/resume
printf '\nResume successful!\n'
