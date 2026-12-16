# Technical Spec

For frontend/project wide scaffolding, inspiration from https://github.com/brogli/opinionated-vuejs-starter can be taken.

## Project Scaffolding

- has a nix shell that provides the necessary dependencies
- renovate.json5 for renovate
- treefmt is used for repo wide linting / formatting
- frontend folder for frontend, backend folder for backend

## Frontend

- VueJs
- TypeScript
- Vue Router
- Pinia
- ESLint + Oxlint
- Oxfmt
- Vitest
- Playwright
- pnpm
- OpenVue (Fork of PrimeVue)
- OpenIcons
- Tailwind CSS
- Stylelint
- VueUse

## Backend

- Go
- OpenApi
- Ogen Openapi code generator for Go
- The backend talks to the host machine's glab cli.

## Run the app

- As a user I want to run "nix run ." in the project root, nothing more. Only outside dependencies are nix package manager and the host's glab cli
