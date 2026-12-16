# luegsch

Spec-driven: `docs/spec/` is the single source of truth. Start at `docs/spec/introduction.md`.

- The spec states intent: high level, generic, concise. Implementation detail does not belong in it.
- Implement what the spec says, nothing more. For a spec change, implement its diff.
- Never edit `docs/spec/` unprompted. If the spec is wrong, ambiguous or silent, propose a change and wait.
- Tests name the requirement IDs they cover (e.g. `COND-2`).
- Requirement IDs are stable: never renumber or reuse one.
- Use the terms in `docs/spec/glossary.md` in spec and code.
