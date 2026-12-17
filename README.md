# luegsch

A local, read-only dashboard for GitLab merge requests.

One binary serves the frontend and the backend on localhost. It reads GitLab through your `glab` CLI.

Merge requests are shown in lists that you build from simple conditions. Three lists come by default:

- To review
- Awaiting my reply
- My MRs with open threads

## Run

You need:

- [nix](https://nixos.org/download/) with flakes enabled
- the [`glab`](https://gitlab.com/gitlab-org/cli) CLI, logged in (`glab auth login`)

In the repo root:

```sh
nix run .
```

It prints its URL, by default <http://127.0.0.1:8484>. It does not open a browser.

The first run downloads the dependencies and builds the app. Later runs rebuild only what changed, so after a `git pull` with no changes to the app it starts at once.

## Configuration

Configuration lives in `config.toml` in the working directory. With `nix run .` that is the repo root. The file is created with defaults on first start and is gitignored.

| Key                        | Meaning                                                       | Default         |
| -------------------------- | ------------------------------------------------------------- | --------------- |
| `username`                 | Your GitLab username. Empty: the user `glab` is logged in as. | `""`            |
| `polling_interval_seconds` | How often each repo is polled.                                | `60`            |
| `port`                     | Port the server listens on.                                   | `8484`          |
| `repos`                    | Repos to poll, as `group/project`.                            | `[]`            |
| `lists`                    | The merge request lists, in display order.                    | the three above |

Everything but `port` can be edited in the app. Saving in the app rewrites the file, so comments in it are lost. Edits to the file apply on the next start.

## Security features

- It binds to `127.0.0.1` only.
- It rejects every request that is not addressed to its own local address (Host header check). Web pages open in your browser cannot read or change its data (DNS rebinding protection).
- It has no authentication. Frontend and API are served from the same origin.
- It never writes to GitLab.
- Its dependencies are only updated to versions that have been public for at least 7 days, so a compromised release is likely caught before it gets in (supply chain protection).

## Development

`nix develop` gives a shell with all tools. In it:

```sh
task run                  # backend, as `nix run .` does
pnpm --dir frontend dev   # Vite dev server, proxies API calls to the backend
task ci                   # what CI checks
```
