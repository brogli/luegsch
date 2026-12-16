# Architecture

- a single Go binary that runs locally, serves the frontend and talks to the host's glab cli
- the backend polls Gitlab at a configured interval
- the backend only runs on localhost or 127.0.0.1

## Polling

- the app polly each configured repo in the configured interval
- it does not poll all repos at the same time
- it does not stresstest gitlab's api
- it does poll asynchronously and non blocking
