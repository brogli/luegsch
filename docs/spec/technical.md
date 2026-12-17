# Technical Spec

For frontend and project-wide scaffolding, take inspiration from https://github.com/brogli/opinionated-vuejs-starter.

## Project scaffolding

- TECH-1: A nix flake provides the dev shell and the run command. Nix supplies the tools; it does not build the app.
- TECH-2: `renovate.json5` configures Renovate.
- TECH-3: treefmt does repo-wide linting and formatting.
- TECH-4: The frontend lives in `frontend/`, the backend in `backend/`.
- TECH-6: A direnv `.envrc` in the repo root loads the dev shell.
- TECH-8: A dependency update changes only lock files, so Renovate can merge it without further edits.

## Frontend

- Vue.js
- TypeScript
- ESLint + Oxlint
- Oxfmt
- Vitest
- pnpm
- OpenVue (fork of PrimeVue)
- OpenIcons
- Tailwind CSS
- VueUse
- Orval
- Vue Query (TanStack Query)
- vue-i18n

Not used: Vue Router, Pinia, Playwright, Stylelint.

- TECH-7: All UI text comes from vue-i18n messages, including the names of facts and other enum values. Raw identifiers are never shown. English is the only language for now.

## Backend

- Go
- ogen
- TOML for the config file
- TECH-5: The backend is a few flat packages, without further layering.

## API contract

- API-1: The API between frontend and backend is defined once, in a handwritten OpenAPI 3.1 file. Every API change starts there.
- API-2: The Go server code (ogen) and the frontend client code (Orval) are generated from that file. Generated code is never edited or duplicated by hand.
- API-3: Generated code is not checked in. It is generated when needed.
- API-4: All errors have one shape. The frontend gets typed data on success and a typed error on failure.
- API-5: Invalid input is reported as a client error. Internal error details are logged, not sent to the client.

## Versioning

- VER-1: The app follows semantic versioning, starting at `0.1.0`. The version is defined in one place in the repo.
- VER-2: From `1.0.0` on, a change that makes an existing `config.toml` invalid bumps the major version.
- VER-3: The dashboard footer shows the version as `x.y.z-<short commit hash>`. A build with uncommitted changes appends `-dirty`.

## Run

- RUN-1: `nix run .` in the repo root builds the frontend into the Go binary and starts the app. Nothing else is needed. Later runs rebuild only what changed, so an unchanged repo starts at once.
- RUN-2: The only outside dependencies are the nix package manager and the host's authenticated `glab` CLI.
- RUN-3: `nix develop` gives a shell in which the Vite dev server proxies API calls to the Go backend.

## CI

- CI-1: A GitHub Actions workflow runs on every pull request and every push to `main`.
- CI-2: It fails if linting, formatting or any test fails, or if the app does not build.
- CI-3: It uses the same nix flake as local development, so CI and local results match.
- CI-4: Runs cache build results, so parts that did not change are not downloaded or rebuilt.

## Tests

- TEST-1: Go unit tests cover condition evaluation.
- TEST-2: Go unit tests cover the poll scheduler against a fake `glab`.
- TEST-3: Vitest covers the frontend.
- TEST-4: There are no browser end-to-end tests.
