# Configuration

- CFG-1: Configuration is a single TOML file, `config.toml`, in the working directory. With `nix run .` that is the repo root. The dev setup (RUN-3) uses the same file.
- CFG-2: `config.toml` is gitignored.
- CFG-3: If `config.toml` is missing on start, the app creates it with the defaults below.
- CFG-4: Changes made in the app are saved to the file and apply immediately, without a restart. Saving rewrites the whole file; hand-written comments are lost.
- CFG-5: Changes made in the file apply on the next start.
- CFG-7: If `config.toml` cannot be parsed or holds invalid values, the app refuses to start, prints what is wrong and leaves the file unchanged.

## Settings

| Key                        | Meaning                                                    | Default            |
| -------------------------- | ---------------------------------------------------------- | ------------------ |
| `username`                 | GitLab username meant by "me". Empty: glab's authenticated user. | `""`         |
| `polling_interval_seconds` | How often each repo is polled.                             | `60`               |
| `port`                     | Port the server binds on `127.0.0.1`.                      | `8484`             |
| `repos`                    | Repos to poll, as `group/project`.                         | `[]`               |
| `lists`                    | The MR lists, in display order.                            | the [default lists](merge-request-features.md#default-lists) |

- CFG-6: `username`, `polling_interval_seconds`, `repos` and `lists` are editable in the app. `port` is only editable in the file.
