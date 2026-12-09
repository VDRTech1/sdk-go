# API overview

Every service of the platform has an API. The console, the Go SDK and the vdr command line use the same operations, so anything you do in the console can be automated.

The API is a JSON API over HTTPS at `https://api.vdrtech.ai/v1/`. Requests are signed with an access key; answers are JSON objects with predictable shapes and errors.

<a id="guides"></a>

## Guides

| Guide | What it covers |
|---|---|
| [Quickstart](api-quickstart.md) | Your first call in five minutes, with the command line, the Go SDK or curl. |
| [Authentication and signing](api-authentication.md) | API tokens, access keys, the VDR1-HMAC-SHA256 signature and key rotation. |
| [Requests and answers](api-conventions.md) | Resource IDs, subscriptions, regions, lists, times, secrets and long-running operations. |
| [Errors, limits and retries](api-errors.md) | The error format, every status code, rate limits, retries and idempotency keys. |
| [Go SDK](api-sdk-go.md) | Install the Go SDK, configure credentials, call services, handle errors and wait for resources. |
| [Command line](api-cli.md) | Install vdr, configure profiles, run commands and use the output in scripts. |

<a id="services"></a>

## Services

Each service has its own reference page with every operation, its parameters, examples and the shape of its answer.

| Service | Path | Go SDK | Command line | Operations |
|---|---|---|---|---|
| [Zero Trust Access](api-access.md) | `/v1/access/` | `c.Access` | `vdr access` | 12 |
| [AI gateway](api-aigateway.md) | `/v1/aigateway/` | `c.AIGateway` | `vdr aigateway` | 28 |
| [Billing](api-billing.md) | `/v1/billing/` | `c.Billing` | `vdr billing` | 1 |
| [Virtual machines](api-compute.md) | `/v1/compute/` | `c.Compute` | `vdr compute` | 10 |
| [Containers](api-containers.md) | `/v1/containers/` | `c.Containers` | `vdr containers` | 22 |
| [Databases](api-databases.md) | `/v1/databases/` | `c.Databases` | `vdr databases` | 12 |
| [DNS](api-dns.md) | `/v1/dns/` | `c.Dns` | `vdr dns` | 13 |
| [Identity and access](api-iam.md) | `/v1/iam/` | `c.IAM` | `vdr iam` | 32 |
| [PKI](api-pki.md) | `/v1/pki/` | `c.PKI` | `vdr pki` | 30 |
| [Public Access](api-public.md) | `/v1/public/` | `c.Public` | `vdr public` | 12 |
| [Resources and tags](api-resources.md) | `/v1/resources/` | `c.Resources` | `vdr resources` | 10 |
| [Security](api-security.md) | `/v1/security/` | `c.Security` | `vdr security` | 2 |

[All operations on one page](api-reference.md)

<a id="openapi"></a>

## OpenAPI description

The complete, machine-readable description of the API is at `https://api.vdrtech.ai/v1/openapi.json` (OpenAPI 3.1). Use it to generate clients in other languages, or to import the API into tools such as API explorers and test suites.

The description, these pages, the Go SDK and the command line are all made from the same model as the API itself, so they always match.

---

Generated from the API model of the VDR Tech platform. The same pages are at https://vdrtech.ai/docs/api/.
