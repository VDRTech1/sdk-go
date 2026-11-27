# VDR Tech SDK for Go and the vdr command line

The Go SDK and the `vdr` command line for the VDR Tech API (`https://api.vdrtech.ai`).
The API reference is at https://vdrtech.ai/docs/api/.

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

- Each service is a field of the client: `IAM`, `Resources`, `Compute`, `Databases`, `Containers`, `Access`, `Public`, `Billing`, `Security`.
- The SDK tries a call again after 429, 502, 503 and 504. Each POST has an idempotency key, so a retry is never done twice.
- An error is a `*vdr.Error` with the HTTP status, a code, a message and the request ID.

## Command line

    vdr compute list-instances
    vdr compute create-instance --name web-1 --type micro --ssh-key "$(cat ~/.ssh/id_ed25519.pub)" --wait
    vdr resources tag-resource --id vm-3f9a2c7d1e04 --tags '{"env":"prod"}'
    vdr --profile staging databases list-databases
    vdr compute help
    vdr compute create-instance --help

## Licence

Apache License 2.0. See `LICENSE`.

The files `zz_*.go` are generated from the API model. Do not change them by hand.
