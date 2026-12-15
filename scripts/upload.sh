#!/bin/sh
set -eu

script_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
file_path="$script_dir/sample-25mm_0.4n_0.2mm_PLA_MK4ISMMU3_5h59m.gcode"

if [ ! -f "$file_path" ]; then
    printf 'G-code file not found: %s\n' "$file_path" >&2
    exit 1
fi

printf 'G-code file: %s\nUploading...\n' "$file_path"
curl --show-error --fail-with-body \
    -F "file=@$file_path;type=application/octet-stream" \
    http://localhost:8080/api/print-file/upload
printf '\nUpload successful!\n'
