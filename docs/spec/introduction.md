# Introduction

luegsch is a local, read-only dashboard for GitLab merge requests (MRs). One binary serves a frontend and a backend on localhost. The backend reads GitLab through the host's `glab` CLI, which is assumed to be authenticated.

## Spec files

- [merge-request-features.md](merge-request-features.md): what the user sees and does
- [configuration.md](configuration.md): the config file and its defaults
- [architecture.md](architecture.md): data flow, polling, errors
- [technical.md](technical.md): tech stack, scaffolding, tests
- [readme.md](readme.md): what the README contains
- [glossary.md](glossary.md): the terms spec and code use

## Requirement IDs

Every requirement has an ID (e.g. `MR-3`). Tests name the IDs they cover. IDs are never renumbered or reused.
