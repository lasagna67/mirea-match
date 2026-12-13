## Project
Use README.md for environment setup.
Follow existing patterns instead of introducing new ones
without a concrete need.

## Engineering rules
- Keep changes focused on the requested task.
- Preserve existing API contracts unless explicitly asked
  to change them.
- Follow the established package structure and naming.
- Avoid unrelated refactoring and speculative abstractions.
- Do not add production dependencies without approval.
- Whenever possible, copy code from a similar
  implementation rather than creating it from scratch.
- Do not write or design anything that was not explicitly requested.

## Architecture
- HTTP handlers handle transport concerns.
- Business logic belongs in the service layer.
- Database access belongs in the repository layer.
- Follow existing dependency directions.

## Workflow
- Inspect the relevant implementation and nearby tests.
- Prefer the smallest change that fully solves the task.
- Add regression tests for changed behavior when practical.
- Run relevant tests after changes.
- Do not perform unrelated cleanup.
- Write short comments for functions whose implementation is not obvious.

## Verification
- Use `go test ./...` for repository-wide Go tests when needed.
- Use `go vet ./...` for appropriate static checks.
- Report checks that could not be completed.
- Never claim tests passed unless they were executed.

## Completion
A task is complete when:
- The requested behavior is implemented.
- Relevant checks have been performed where possible.
- The diff has been reviewed for unrelated changes.
- Remaining limitations or risks are reported.

## Safety
- Do not expose credentials or secrets.
- Do not modify production configuration without approval.
- Do not discard existing uncommitted changes.
- Ask before destructive or irreversible operations.

### Testing conventions

- Never use `exact` in React Testing Library `*ByRole` queries.
- Use string accessible names for exact matching.
- Playwright `getByRole` supports `exact: true`.
- Do not weaken existing test assertions.