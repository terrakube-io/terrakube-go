# terrakube-go

[![Go Reference](https://pkg.go.dev/badge/github.com/terrakube-io/terrakube-go.svg)](https://pkg.go.dev/github.com/terrakube-io/terrakube-go)

Go client library for the [Terrakube](https://terrakube.io) API.

## Installation

```bash
go get github.com/terrakube-io/terrakube-go
```

Requires Go 1.27 or later; see [Compatibility](#compatibility).

## Usage

```go
package main

import (
    "context"
    "fmt"
    "log"

    terrakube "github.com/terrakube-io/terrakube-go"
)

func main() {
    client, err := terrakube.NewClient(
        terrakube.WithEndpoint("https://terrakube.example.com"),
        terrakube.WithToken("your-api-token"),
    )
    if err != nil {
        log.Fatal(err)
    }

    orgs, err := client.Organizations.List(context.Background(), nil)
    if err != nil {
        log.Fatal(err)
    }

    for _, org := range orgs {
        fmt.Printf("Organization: %s (%s)\n", org.Name, org.ID)
    }
}
```

### Updating

`Update` sends unchanged attributes too. A zero value can overwrite the value on the server. Nil optional fields tagged `omitempty`, including the 2.35 project defaults, are left out. To clear a default explicitly, use `UpdateFields`. For a full update, fetch the resource with `Get`, change it and pass it to `Update`.

```go
ws, err := client.Workspaces.Get(ctx, orgID, wsID)
if err != nil {
    log.Fatal(err)
}
ws.Description = new("managed by automation")
ws, err = client.Workspaces.Update(ctx, orgID, ws)
```

`UpdateFields` sends only the attributes and relationships you name, and a `Relationship` with a nil `ID` clears that link. For a to-many relationship set `Many` and list every target in `IDs` (an empty list clears the set). `CreateFields` does the same on create, so the server applies its defaults to everything else:

```go
ws, err := client.Workspaces.UpdateFields(ctx, orgID, wsID, terrakube.Patch{
    Attributes:    map[string]any{"description": "managed by automation"},
    Relationships: map[string]terrakube.Relationship{"vcs": {Type: "vcs", ID: nil}}, // unlink the VCS connection
})
```

### Registry modules

Typed writes omit refresh metadata and share links even when a module is included in a parent request. `CreateFields` and `UpdateFields` send the fields you supply.

On Terrakube 2.35, sign in as a module manager in the publishing organization to read grants with `ModuleShares.List` and `ModuleShares.Get`. A grant lets the named organization install stable releases, including deprecated versions. Previews stay private.

When listing versions, use `ListOptions{Include: "module"}` to read module attributes or `ListOptions{Include: "module.share"}` to include grant IDs as well. With `"module"` alone, `Shares` stays empty even when grants exist. Use `ModuleShares.List` to check grants directly.

Pin a preview to its exact version. To change its availability, use `ModuleVersions.UpdateFields` with `status` and, if needed, `deprecationMessage`.

### Policy exemption addresses

Set `ResourceAddress` to an exact instance such as `module.edge["eu"].aws_instance.web[1]` once the API and all executors support resource-scoped exemptions. A nil address is omitted. To remove a restriction deliberately, use `UpdateFields` with `"resourceAddress": nil`. A sparse update keeps the existing expiry if you omit `expiresAt`. A null expiry, including a nil `ExpiresAt` in a full update, removes the time limit.

Setting an address requires read access. The client checks support before writing. It saves a new or changed restriction expired, reads back the address, then applies and verifies the intended expiry. This keeps a server that ignores the address from activating a rule-wide exemption. A failed check can leave an existing exemption expired. Read it again and review both fields before retrying.

When setting an address, use whole seconds for the expiry. The API returns whole seconds even when it accepts a fraction. The client rejects non-zero fractions before sending a request. Both `2032-01-01T00:00:00.000Z` and `2032-01-01T01:00:00+01:00` are valid.

### Listing

`List` with no page options lists the collection and never follows links found in responses. Workspaces, workspace tags, actions, federated, agents, organization variables, and workspace access are fetched page by page until the server reports no more, ordered by id. Every other resource type, and any type for which the server refuses paging, is fetched in one request, so the result stops at any limit the server applies to it.

`ListOptions.Page` and `PageSize` return one page. The server accepts them only for those seven types (verified on Terrakube 2.34.1); for every other resource type `List` returns a `*ValidationError` without sending a request.

### Step logs

`StepLogs.Get` returns a step's log as a stream; while the step runs, it is the output so far. `StepLogOptions.Offset` reads from a byte offset on, and `StepLog.Incomplete` reports a log the server marked as incomplete. `StepLogs.Follow` reads a running step's log as it is written and calls your function for each output event:

```go
err := client.StepLogs.Follow(ctx, orgID, jobID, stepID, nil, func(e terrakube.StepLogEvent) error {
    if e.Gap != nil {
        // The stream skipped output: read the whole log with StepLogs.Get.
        return nil
    }
    fmt.Println(e.Data)
    return nil
})
```

`Follow` returns nil when the job is complete. It reconnects after the server rotates the stream, a dropped connection or a 429/5xx answer (honouring `Retry-After`), resuming after the last event it delivered, and gives up after `StepLogFollowOptions.MaxFailures` failed connection attempts in a row (5 by default). `StepLogFollowOptions.LastEventID` resumes from an event ID you saved.

### Personal access tokens and permissions

`PATs` manages the caller's personal access tokens. `Create` takes a lifetime in days (0 for a token that never expires, if the server's maximum allows it) and returns the token once; `PATCreated.ID` is read from the token and is what `Delete` takes. `Access` tells what the caller may do:

```go
pat, err := client.PATs.Create(ctx, 30, "ci")
// use pat.Token; later: client.PATs.Delete(ctx, pat.ID)

teams, err := client.Access.CurrentTeams(ctx)                      // ["TERRAKUBE_ADMIN", ...]
perms, err := client.Access.WorkspacePermissions(ctx, orgID, wsID) // perms.PlanJob, perms.ApproveJob, ...
```

The server lets only an interactive user create tokens: `PATs.Create` answers 403 when the client is authenticated with a personal access token, a team token or a federated token, unless the server allows a personal access token to create tokens that expire before it does.

## Supported Resources

| Resource | Service Field | Scope |
|----------|--------------|-------|
| Organization | `Organizations` | Top-level |
| Workspace | `Workspaces` | Organization |
| Module | `Modules` | Organization |
| Module Version | `ModuleVersions` | Module |
| Module Share | `ModuleShares` (List, Get) | Module |
| Team | `Teams` | Organization |
| Team Token | `TeamTokens` | Organization |
| Template | `Templates` | Organization |
| Tag | `Tags` | Organization |
| VCS | `VCS` | Organization |
| SSH | `SSH` | Organization |
| Agent | `Agents` | Organization |
| Collection | `Collections` | Organization |
| Collection Item | `CollectionItems` | Collection |
| Collection Reference | `CollectionReferences` | Collection |
| Variable | `Variables` | Workspace |
| Organization Variable | `OrganizationVariables` | Organization |
| Workspace Tag | `WorkspaceTags` | Workspace |
| Workspace Access | `WorkspaceAccess` | Workspace |
| Workspace Schedule | `WorkspaceSchedules` | Workspace |
| Webhook | `Webhooks` | Workspace |
| Webhook Event | `WebhookEvents` | Webhook |
| History | `History` | Workspace |
| Job | `Jobs` | Organization |
| Action | `Actions` | Top-level |
| Step | `Steps` | Job |
| Address | `Addresses` | Job |
| Project | `Projects` | Organization |
| Project Tag | `ProjectTags` | Project |
| Project Summary | `ProjectSummaries` | Organization |
| Announcement | `Announcements` | Organization |
| Provider Signing Key | `ProviderSigningKeys` | Organization |
| Provider Publish Event | `ProviderPublishEvents` | Organization |
| Provider Documentation | `ProviderDocumentations` | Provider version |
| Provider Documentation Page | `ProviderDocumentationPages` | Provider documentation |
| Project Access | `ProjectAccess` | Project |
| Federated | `Federated` | Top-level |
| Federated Claim | `FederatedClaims` | Federated |
| Provider | `Providers` | Organization |
| Provider Version | `ProviderVersions` | Provider |
| Implementation | `Implementations` | Provider Version |
| GitHub App Token | `GithubAppTokens` | Top-level (registry service only, read-only) |
| Notification Configuration | `NotificationConfigurations` | Organization |
| Notification Trigger | `NotificationTriggers` | Notification Configuration |
| Policy Set | `PolicySets` | Organization |
| Policy Set Parameter | `PolicySetParameters` | Policy Set |
| Policy Attachment | `PolicyAttachments` | Policy Set |
| Policy Exemption | `PolicyExemptions` | Organization |
| Policy Evaluation | `PolicyEvaluations` | Job (read-only) |
| Policy Override | `PolicyOverrides` | Policy Evaluation |
| Run Trigger | `RunTriggers` | Workspace |
| State | `State` | Workspace (state files, not JSON:API) |
| Output | `Outputs` | Workspace (read from the state) |
| Step Log | `StepLogs` | Step (logs, not JSON:API) |
| Personal Access Token | `PATs` | Caller (not JSON:API) |
| Teams and Permissions | `Access` | Caller (read-only, not JSON:API) |

## API Version

The `TargetAPIVersion()` function tracks which Terrakube OpenAPI specification version this library targets.

```go
fmt.Println(terrakube.TargetAPIVersion()) // "2.35.0" (prerelease)
```

To check compatibility with the additional 2.34.3 snapshot, run `go -C tools/speccheck run . check --version 2.34.3 --fail-on-missing`.

## Compatibility

From v1.0.0 the library follows [Semantic Versioning](https://semver.org/). Within a major version the exported API of the `terrakube` package does not change incompatibly.

- **Terrakube.** A release targets exactly one Terrakube API version, the one in `TargetAPIVersion()`. Support for a newer Terrakube version ships as a minor release. Other server versions may work but are not tested.
- **Removed attributes.** When Terrakube drops an attribute, the struct field stays and is marked deprecated; it is removed only in the next major version.
- **Go.** The library requires the latest stable Go release, and only that release is tested. Moving to a newer Go release is a minor release, not a breaking change.
- **Not covered.** Behavior that only mirrors the server, such as which resource types it can paginate; the `testutil` package, which exists for this library's own tests; and `tools/speccheck`, a separate module.

Changes are listed in [CHANGELOG.md](CHANGELOG.md). To report a security problem, see [SECURITY.md](SECURITY.md).

## Configuration

| Option | Description | Required |
|--------|-------------|----------|
| `WithEndpoint(url)` | Terrakube server URL | Yes |
| `WithToken(token)` | API bearer token | Yes |
| `WithHTTPClient(client)` | Custom `*http.Client` | No |
| `WithInsecureTLS()` | Skip TLS verification | No |
| `WithUserAgent(ua)` | Custom User-Agent header | No |

## Error Handling

```go
org, err := client.Organizations.Get(ctx, "org-id")
if err != nil {
    if terrakube.IsNotFound(err) {
        // handle 404
    }
    if terrakube.IsUnauthorized(err) {
        // handle 401
    }
    // handle other errors
}
```

## Development

Requires Go 1.27+ and [mise](https://mise.jdx.dev/).

```bash
mise install          # install tools
mise run test         # run tests
mise run lint         # run linter
mise run check        # vet + lint + test
mise run coverage     # test with coverage report
```

## OpenAPI Spec Tracking

The library supports one Terrakube API version at a time, the one in the `TargetAPIVersion()` function. Its OpenAPI document is vendored in [`openapi/`](openapi/). The `speccheck` tool in [`tools/speccheck`](tools/speccheck) (a separate Go module, so its dependencies never reach the library) keeps the client and the document in step:

```bash
mise run spec-check                                  # compare models, paths, and filter keys with openapi/v{APIVersion}.json
mise run spec-check -- --verbose                     # also list fields that exist only in Go
mise run spec-fetch -- --server=https://terrakube-api.example.com --version=2.35.0   # token from $TERRAKUBE_TOKEN
mise run spec-diff -- --from=2.34.1 --to=2.35.0     # what changed, with semver guidance
mise run spec-sync -- --to=2.35.0 --dry-run         # what sync would change
mise run spec-sync -- --to=2.35.0                   # update the source
```

To move to a new Terrakube release:

1. Fetch its document. Terrakube no longer publishes current documents on GitHub, so fetch it from a running server of that version (`GET /doc`, bearer token from `$TERRAKUBE_TOKEN`). `--repo`/`--ref` fetch from GitHub when an upstream file exists.
2. Run `spec-diff` against the current version to see what changed.
3. Run `spec-sync --to=<version>`. It updates the version returned by `TargetAPIVersion()`, fixes resource types and filter keys, adds new attributes and relationships, marks fields the document no longer lists with a `// Deprecated:` doc comment (it never deletes them), and generates new resources with their service, interfaces, and tests.
4. Review the generated code, add new resources to the table above, and run `mise run check` and `mise run spec-check -- --fail-on-missing`.

CI runs the tool's tests and fails when the client no longer matches the vendored document.

## Documentation

Full API reference is available on [pkg.go.dev](https://pkg.go.dev/github.com/terrakube-io/terrakube-go). This README covers quickstart and configuration basics.

## License

Apache 2.0 - see [LICENSE](LICENSE).
