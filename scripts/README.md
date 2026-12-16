# Print controls

With Go3D running on localhost:8080, use `pause.ps1`, `resume.ps1`, `upload.ps1` or
`cancel.ps1` in PowerShell. On Unix-like systems, use `sh pause.sh`,
`sh resume.sh`, `sh upload.sh` or `sh cancel.sh`.

# Code coverage

Generate an HTML coverage report with the unit tests:

- PowerShell: `powershell -File scripts/coverage.ps1`
- Unix-like: `sh scripts/coverage.sh`

The report is written to `coverage.html` and the raw Go profile to `coverage.out`.
