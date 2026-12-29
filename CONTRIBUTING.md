# Contributing

## Development Setup

1. Install [Go 1.27+](https://go.dev/dl/)
2. Install [mise](https://mise.jdx.dev/) for tool management
3. Clone the repo and install dependencies:

```bash
git clone https://github.com/terrakube-io/terrakube-go.git
cd terrakube-go
mise install
go mod download
```

## Code Standards

- All exported types and functions must have doc comments
- No `omitempty` on boolean `jsonapi` struct tags (booleans must serialize `false`)
- Use `*string` for optional string fields
- Use `*time.Time` with the `rfc3339` tag option for date attributes: `jsonapi:"attr,createdDate,rfc3339"`
- All service methods take `context.Context` as first parameter
- Validate non-empty IDs before building URL paths
- Use `google/jsonapi` for JSON:API serialization, `encoding/json` only for non-JSON:API endpoints

## Testing

Every service file has a corresponding `_test.go` covering:

- Successful CRUD operations
- Error responses (404, 422, 500)
- Empty ID validation
- Boolean serialization (false not dropped)
- Auth header presence

Run tests:

```bash
mise run test       # all tests
mise run coverage   # with coverage report
mise run check      # vet + lint + test
```

### Smoke test

`smoke_test.go` (build tag `smoke`) runs read/write round trips against a real Terrakube server of the version in `TargetAPIVersion()`. The unit tests cannot see a mismatch between the library and the server; this test can. It creates one organization and disables it at the end.

```bash
TERRAKUBE_SMOKE_ENDPOINT=https://terrakube-api.localhost \
TERRAKUBE_SMOKE_TOKEN=<token of an instance administrator> \
mise run smoke
```

The `Smoke` workflow runs it in CI against the Terrakube docker-compose stack: start it by hand from the Actions tab, and it runs automatically before a release is created.

## Commit Format

Use [conventional commits](https://www.conventionalcommits.org/):

```
type(scope): description

feat(workspace): add schedule support
fix(client): check HTTP status codes in do()
test(team): add boolean serialization tests
docs(readme): add webhook examples
```

Types: `feat`, `fix`, `docs`, `test`, `refactor`, `chore`

## Pull Requests

1. Create a feature branch from `main`
2. Make changes with tests
3. Ensure `mise run check` passes
4. Add an entry under `Unreleased` in `CHANGELOG.md` for any change a user of the library can notice
5. Open a PR against `main`
