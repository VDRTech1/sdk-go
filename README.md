# VDR Tech SDK for Go and the vdr command line

The Go SDK and the `vdr` command line for the VDR Tech API (`https://api.vdrtech.ai`).

## Documentation

The complete API documentation is in [`docs/`](docs/README.md). It is the same text as https://vdrtech.ai/docs/api/.

| Guide | What it covers |
|---|---|
| [API overview](docs/README.md) | The services, the guides and the OpenAPI description. |
| [Quickstart](docs/api-quickstart.md) | Your first call with the command line, the Go SDK or curl. |
| [Authentication and signing](docs/api-authentication.md) | API tokens, access keys, the `VDR1-HMAC-SHA256` signature, key rotation. |
| [Requests and answers](docs/api-conventions.md) | Resource IDs, projects, regions, lists, long-running operations. |
| [Errors, limits and retries](docs/api-errors.md) | Error format, status codes, rate limits, idempotency keys. |
| [Go SDK](docs/api-sdk-go.md) | Credentials, services, errors, waiters. |
| [Command line](docs/api-cli.md) | Profiles, commands, output in scripts. |
| [All operations](docs/api-reference.md) | Every operation of every service on one page. |

Each service has a reference page with every operation, its parameters, examples in the CLI, Go and HTTP, and the answer:
[Identity and access](docs/api-iam.md) ·
[Resources and tags](docs/api-resources.md) ·
[Virtual machines](docs/api-compute.md) ·
[Databases](docs/api-databases.md) ·
[Containers](docs/api-containers.md) ·
[Zero Trust Access](docs/api-access.md) ·
[Public Access](docs/api-public.md) ·
[AI gateway](docs/api-aigateway.md) ·
[Billing](docs/api-billing.md) ·
[Security](docs/api-security.md).

The machine-readable description is at `https://api.vdrtech.ai/v1/openapi.json` (OpenAPI 3.1).

## Install

    go get vdrtech.ai/sdk-go                      # the SDK
    go install vdrtech.ai/sdk-go/cmd/vdr@latest   # the command line

Binaries of the command line for Linux, macOS and Windows are on the releases page.

## Credentials

Make an API token in the console (Identity and access › API tokens). Copy its access key ID and secret access key. Give the token a role.

    vdr configure

This writes `~/.vdr/credentials`. The SDK and the command line read, in this order:

1. `VDR_ACCESS_KEY_ID` and `VDR_SECRET_ACCESS_KEY`.
2. `VDR_TOKEN` (a bearer token).
3. The profile `VDR_PROFILE` (default `default`) in `~/.vdr/credentials`.

Each request is signed with `VDR1-HMAC-SHA256`. The secret does not go over the network.

## SDK

```go
c, err := vdr.New()
if err != nil {
	log.Fatal(err)
}
out, err := c.Compute.ListInstances(ctx, &vdr.ListInstancesInput{})
vm, err := c.Compute.CreateInstance(ctx, &vdr.CreateInstanceInput{Name: "web-1", Type: "micro", SSHKey: key})
vm, err = c.Compute.WaitInstance(ctx, vm.ID, "running")
```

- Each service is a field of the client: `IAM`, `Resources`, `Compute`, `Databases`, `Containers`, `Access`, `Public`, `AIGateway`, `Billing`, `Security`.
- The SDK tries a call again after 429, 502, 503 and 504. Each POST has an idempotency key, so a retry is never done twice.
- An error is a `*vdr.Error` with the HTTP status, a code, a message and the request ID.

## Command line

    vdr compute list-instances
    vdr compute create-instance --name web-1 --type micro --ssh-key "$(cat ~/.ssh/id_ed25519.pub)" --wait
    vdr resources tag-resource --id vm-3f9a2c7d1e04 --tags '{"env":"prod"}'
    vdr --profile staging databases list-databases
    vdr aigateway list-ai-events --limit 20
    vdr compute help
    vdr compute create-instance --help

## Licence

Apache License 2.0. See `LICENSE`.

The files `zz_*.go`, `cmd/vdr/zz_ops.go` and `docs/` are generated from the API model. Do not change them by hand.
