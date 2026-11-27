# API guide: Go SDK

The Go SDK covers every operation of the API. It signs requests, retries safely and gives typed inputs and outputs.

<a id="install"></a>

## Install

```
go get vdrtech.ai/sdk-go
```

The SDK needs Go 1.24 or later and no other dependencies. Its source and releases are public.

<a id="credentials"></a>

## Credentials

`vdr.New()` looks for credentials in this order:

1. Options given to `vdr.New`, such as `vdr.WithCredentials` or `vdr.WithProfile`.
2. `VDR_ACCESS_KEY_ID` and `VDR_SECRET_ACCESS_KEY`.
3. `VDR_TOKEN`, a bearer token.
4. The profile `VDR_PROFILE` (default `default`) in `~/.vdr/credentials`.

```
[default]
access_key_id = VDRKZ4NMEQ2QX7LJ3B5A
secret_access_key = …

[staging]
access_key_id = VDRK…
secret_access_key = …
```

<a id="use"></a>

## Calling services

Each service is a field of the client, and each operation is a method with an input and an output type of the same name.

```
c, err := vdr.New()
vm, err := c.Compute.CreateInstance(ctx, &vdr.CreateInstanceInput{
	Name: "web-1", Type: "micro", SSHKey: key, ProjectID: 7,
})
vm, err = c.Compute.WaitInstance(ctx, vm.ID, "running")

_, err = c.Resources.TagResource(ctx, &vdr.TagResourceInput{ID: vm.ID, Tags: map[string]string{"env": "prod"}})
```

<a id="errors"></a>

## Errors

An error answer becomes a `*vdr.Error` with the status, the code, the message and the request ID. `vdr.IsNotFound(err)` tests for a missing resource.

```
var apiErr *vdr.Error
if errors.As(err, &apiErr) {
	log.Printf("%s (%d %s, request %s)", apiErr.Message, apiErr.Status, apiErr.Code, apiErr.RequestID)
}
```

<a id="behaviour"></a>

## Retries, idempotency and waiters

- Calls that fail with 429, 502, 503 or 504 are retried up to three times with backoff. Set `MaxRetries` to change it.
- Every POST carries an idempotency key, the same for each retry, so a retry is never done twice.
- `WaitInstance` and `WaitInstanceDeleted` poll until a virtual machine reaches a state.
- `WithEndpoint` and `WithHTTPClient` change the address and the HTTP client, for example for a proxy.

---

Generated from the API model of the VDR Tech platform. The same pages are at https://vdrtech.ai/docs/api-sdk-go/.
