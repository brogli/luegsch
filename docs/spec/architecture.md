# Architecture

- ARCH-1: A single Go binary runs locally, serves the frontend and reads GitLab by shelling out to the host's `glab` CLI. Each call uses REST or GraphQL, whichever fits it better.
- ARCH-2: The server binds `127.0.0.1` only, on the configured port. On start it prints its URL. It does not open a browser.
- ARCH-3: The app never writes to GitLab.
- ARCH-4: The backend keeps an in-memory snapshot of all open MRs of the polled repos, with the data the facts and the row need (see [merge-request-features.md](merge-request-features.md)). Nothing is persisted between runs.
- ARCH-5: MR lists are evaluated locally against the snapshot. A list causes no GitLab calls of its own.
- ARCH-6: "me" is the configured username. If it is empty, "me" is glab's authenticated user.
- ARCH-7: All repos live on glab's default host. A manually added repo that is not on it, or that cannot be checked yet because glab fails, is not polled. Its banner (ERR-2) names the reason.
- ARCH-8: The snapshot holds all threads of every open MR, however many there are.

## Security

- SEC-1: A web page open in the user's browser cannot read data from the app or change it. The server rejects every request that is not addressed to its own local address.
- SEC-2: The API has no authentication. Frontend and API are served from the same origin.
- SEC-3: A dependency version is adopted only once it has been public for at least 7 days, so a compromised release is likely caught first. This covers transitive dependencies. Tools from nixpkgs are exempt.

## Polling

- POLL-1: Each polled repo is fetched once per polling interval.
- POLL-2: Repos are polled one at a time, spread evenly over the interval. Example: 6 repos at 60 s means one poll every 10 s.
- POLL-4: Polling never blocks serving the frontend.
- POLL-5: On start, every repo is polled once right away, still one at a time.
- POLL-6: Polls never overlap. If a poll runs past its slot, the next repo starts when it finishes.
- POLL-7: The app starts at most one GitLab call every 2 seconds, across polling and discovery. This wins over POLL-1 and POLL-2: with many repos, each is polled less often than configured.

## Discovery

- DISC-1: Discovery finds the repos holding an open MR that "me" authored, is assigned to or reviews, or that has a pending to-do of "me".
- DISC-2: Discovery only decides which repos are polled; it fetches no MR data. It runs on start, before the first polls, and then every 10 minutes.
- DISC-3: The polled repos are the manually added repos plus the discovered ones. A repo in neither stops being polled and leaves the snapshot.
- DISC-4: If discovery fails, the UI shows a banner naming the error. The last discovered repos are kept.

## Frontend refresh

- REF-2: The backend pushes every change of what the dashboard shows to the open dashboard, which shows it right away.
- REF-3: The lists and the config are sent only when they may have changed. A change of the status line or of a banner alone does not send them again.
- REF-4: The dashboard works in any number of browser tabs at once. One in a hidden tab may fall behind; it catches up when it is shown again.

## Errors

- ERR-1: If `glab` is missing or not authenticated, the UI shows a banner naming the problem.
- ERR-2: If polling a repo fails, the UI shows a banner naming the repo and the error. The repo's last good snapshot is kept.
