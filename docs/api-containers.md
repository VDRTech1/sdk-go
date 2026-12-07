# Containers API

The operations of this service, with their parameters, examples and answers. Read the [authentication guide](api-authentication.md) first.

<a id="operations"></a>

## Operations

Container environments, apps, own domains and the registry. SDK: `c.Containers` · CLI: `vdr containers` · HTTP: `https://api.vdrtech.ai/v1/containers/`

| Operation | Request | Description |
|---|---|---|
| [`ListContainerPlans`](#ListContainerPlans) | `GET /v1/containers/plans` | The environment plans. |
| [`ListEnvironments`](#ListEnvironments) | `GET /v1/containers/environments` | The container environments. |
| [`GetEnvironment`](#GetEnvironment) | `GET /v1/containers/environments/{id}` | One environment. |
| [`CreateEnvironment`](#CreateEnvironment) | `POST /v1/containers/environments` | Make an environment. Poll GetEnvironment until ready. |
| [`DeleteEnvironment`](#DeleteEnvironment) | `DELETE /v1/containers/environments/{id}` | Delete an environment with its apps. |
| [`ListApps`](#ListApps) | `GET /v1/containers/apps` | The apps. |
| [`GetApp`](#GetApp) | `GET /v1/containers/apps/{id}` | One app. |
| [`CreateApp`](#CreateApp) | `POST /v1/containers/apps` | Deploy an app in an environment. |
| [`UpdateApp`](#UpdateApp) | `PATCH /v1/containers/apps/{id}` | Change an app (image, size, copies, variables). |
| [`StartApp`](#StartApp) | `POST /v1/containers/apps/{id}/start` | Start a stopped app. |
| [`StopApp`](#StopApp) | `POST /v1/containers/apps/{id}/stop` | Stop an app (no copies run). |
| [`RestartApp`](#RestartApp) | `POST /v1/containers/apps/{id}/restart` | Restart an app's copies. |
| [`DeleteApp`](#DeleteApp) | `DELETE /v1/containers/apps/{id}` | Delete an app and its data. |
| [`GetAppLogs`](#GetAppLogs) | `GET /v1/containers/apps/{id}/logs` | The last log lines of each copy. |
| [`ListAppDomains`](#ListAppDomains) | `GET /v1/containers/apps/{id}/domains` | An app's own domains. |
| [`AddAppDomain`](#AddAppDomain) | `POST /v1/containers/apps/{id}/domains` | Add an own domain to an app. |
| [`RemoveAppDomain`](#RemoveAppDomain) | `DELETE /v1/containers/apps/{id}/domains/{domain}` | Remove an own domain. |
| [`ListRegistryLogins`](#ListRegistryLogins) | `GET /v1/containers/registry/logins` | The registry logins. |
| [`CreateRegistryLogin`](#CreateRegistryLogin) | `POST /v1/containers/registry/logins` | Make a registry login. |
| [`DeleteRegistryLogin`](#DeleteRegistryLogin) | `DELETE /v1/containers/registry/logins/{id}` | Delete a registry login. |
| [`ListRepositories`](#ListRepositories) | `GET /v1/containers/registry/repositories` | The organisation's images and tags. |
| [`DeleteImageTag`](#DeleteImageTag) | `POST /v1/containers/registry/delete-tag` | Delete an image tag. |

<a id="ListContainerPlans"></a>

## ListContainerPlans

The environment plans.

### Request

```
GET https://api.vdrtech.ai/v1/containers/plans
```

### Examples

```
# Command line
vdr containers list-container-plans

// Go SDK
out, err := c.Containers.ListContainerPlans(ctx)
```

```
GET /v1/containers/plans HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [ContainerPlanList](#obj-ContainerPlanList) object:

```
{
  "items": [
    {
      "key": "micro",
      "label": "Sovereign Micro",
      "vcpus": 2,
      "memory_mb": 4096,
      "disk_gb": 60,
      "eur_month": 14
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="ListEnvironments"></a>

## ListEnvironments

The container environments.

### Request

```
GET https://api.vdrtech.ai/v1/containers/environments
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `subscription` | query | integer | no | 0: every subscription the caller can see. |

### Examples

```
# Command line
vdr containers list-environments

// Go SDK
out, err := c.Containers.ListEnvironments(ctx, &vdr.ListBySubscriptionInput{})
```

```
GET /v1/containers/environments HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, an [EnvironmentList](#obj-EnvironmentList) object:

```
{
  "items": [
    {
      "id": "app-3f9a2c7d1e04",
      "name": "web-1",
      "plan": "dedicated-micro",
      "region": "fr1",
      "subscription_id": 1,
      "address": "10.145.0.10",
      "vcpus": 2,
      "memory_mb": 4096,
      "disk_gb": 60,
      "status": "running",
      "error": "",
      "apps": 4,
      "created_at": "2026-11-27T10:15:00Z"
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="GetEnvironment"></a>

## GetEnvironment

One environment.

### Request

```
GET https://api.vdrtech.ai/v1/containers/environments/{id}
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The resource ID or the numeric ID. |

### Examples

```
# Command line
vdr containers get-environment --id app-3f9a2c7d1e04

// Go SDK
out, err := c.Containers.GetEnvironment(ctx, &vdr.IDInput{ID: "app-3f9a2c7d1e04"})
```

```
GET /v1/containers/environments/app-3f9a2c7d1e04 HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, an [Environment](#obj-Environment) object:

```
{
  "id": "app-3f9a2c7d1e04",
  "name": "web-1",
  "plan": "dedicated-micro",
  "region": "fr1",
  "subscription_id": 1,
  "address": "10.145.0.10",
  "vcpus": 2,
  "memory_mb": 4096,
  "disk_gb": 60,
  "status": "running",
  "error": "",
  "apps": 4,
  "created_at": "2026-11-27T10:15:00Z"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="CreateEnvironment"></a>

## CreateEnvironment

Make an environment. Poll GetEnvironment until ready.

The work continues after the answer. Read the resource until its status changes, or use `--wait` in the command line and the waiters of the SDK.

### Request

```
POST https://api.vdrtech.ai/v1/containers/environments
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `name` | body | string | yes |  |
| `plan` | body | string | yes | A plan's key from ListContainerPlans. |
| `subscription_id` | body | integer | no | Default: the organisation's default subscription. |
| `subnet_id` | body | integer | no | A cloud subnet; 0: the default. |

### Examples

```
# Command line
vdr containers create-environment --name web-1 --plan dedicated-micro --wait

// Go SDK
out, err := c.Containers.CreateEnvironment(ctx, &vdr.CreateEnvironmentInput{Name: "web-1", Plan: "dedicated-micro"})
```

```
POST /v1/containers/environments HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
Content-Type: application/json

{
  "name": "web-1",
  "plan": "dedicated-micro",
  "subscription_id": 1,
  "subnet_id": 1
}
```

### Answer

`202 Accepted`, an [Environment](#obj-Environment) object:

```
{
  "id": "app-3f9a2c7d1e04",
  "name": "web-1",
  "plan": "dedicated-micro",
  "region": "fr1",
  "subscription_id": 1,
  "address": "10.145.0.10",
  "vcpus": 2,
  "memory_mb": 4096,
  "disk_gb": 60,
  "status": "running",
  "error": "",
  "apps": 4,
  "created_at": "2026-11-27T10:15:00Z"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="DeleteEnvironment"></a>

## DeleteEnvironment

Delete an environment with its apps.

The work continues after the answer. Read the resource until its status changes, or use `--wait` in the command line and the waiters of the SDK.

### Request

```
DELETE https://api.vdrtech.ai/v1/containers/environments/{id}
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The resource ID or the numeric ID. |

### Examples

```
# Command line
vdr containers delete-environment --id app-3f9a2c7d1e04 --wait

// Go SDK
err := c.Containers.DeleteEnvironment(ctx, &vdr.IDInput{ID: "app-3f9a2c7d1e04"})
```

```
DELETE /v1/containers/environments/app-3f9a2c7d1e04 HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`204 No Content`, no body.

Errors: see [errors and limits](api-errors.md).

<a id="ListApps"></a>

## ListApps

The apps.

### Request

```
GET https://api.vdrtech.ai/v1/containers/apps
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `environment` | query | string | no | An environment's ID; empty: every environment. |

### Examples

```
# Command line
vdr containers list-apps

// Go SDK
out, err := c.Containers.ListApps(ctx, &vdr.ListAppsInput{})
```

```
GET /v1/containers/apps HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, an [AppList](#obj-AppList) object:

```
{
  "items": [
    {
      "id": "app-3f9a2c7d1e04",
      "environment_id": "cth-5b2e8f1a0c3d",
      "name": "web-1",
      "image": "registry.vdrtech.ai/c42/shop:1.4",
      "port": 443,
      "replicas": 2,
      "cpu_m": 500,
      "memory_mb": 4096,
      "public_name": "shop-c42.vdrtech.ai",
      "data_path": "/var/lib/app",
      "data_gb": 10,
      "env": {
        "env": "prod",
        "team": "web"
      },
      "status": "running",
      "error": "",
      "created_at": "2026-11-27T10:15:00Z",
      "updated_at": "2026-11-27T10:15:00Z"
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="GetApp"></a>

## GetApp

One app.

### Request

```
GET https://api.vdrtech.ai/v1/containers/apps/{id}
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The resource ID or the numeric ID. |

### Examples

```
# Command line
vdr containers get-app --id app-3f9a2c7d1e04

// Go SDK
out, err := c.Containers.GetApp(ctx, &vdr.IDInput{ID: "app-3f9a2c7d1e04"})
```

```
GET /v1/containers/apps/app-3f9a2c7d1e04 HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, an [App](#obj-App) object:

```
{
  "id": "app-3f9a2c7d1e04",
  "environment_id": "cth-5b2e8f1a0c3d",
  "name": "web-1",
  "image": "registry.vdrtech.ai/c42/shop:1.4",
  "port": 443,
  "replicas": 2,
  "cpu_m": 500,
  "memory_mb": 4096,
  "public_name": "shop-c42.vdrtech.ai",
  "data_path": "/var/lib/app",
  "data_gb": 10,
  "env": {
    "env": "prod",
    "team": "web"
  },
  "status": "running",
  "error": "",
  "created_at": "2026-11-27T10:15:00Z",
  "updated_at": "2026-11-27T10:15:00Z"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="CreateApp"></a>

## CreateApp

Deploy an app in an environment.

### Request

```
POST https://api.vdrtech.ai/v1/containers/apps
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `environment_id` | body | string | yes |  |
| `name` | body | string | yes |  |
| `image` | body | string | yes | registry.vdrtech.ai/c&lt;org&gt;/name:tag or a public image. |
| `port` | body | integer | yes |  |
| `replicas` | body | integer | no | Default 1. |
| `cpu_m` | body | integer | yes | CPU limit, millicores. |
| `memory_mb` | body | integer | yes |  |
| `public` | body | boolean | no | Give the app a public name. |
| `env` | body | object of string | no | Environment variables. |
| `data_path` | body | string | no | A folder kept across restarts. |
| `data_gb` | body | integer | no |  |

### Examples

```
# Command line
vdr containers create-app --environment-id cth-5b2e8f1a0c3d --name web-1 --image registry.vdrtech.ai/c42/shop:1.4 --port 443 --cpu-m 500 --memory-mb 4096

// Go SDK
out, err := c.Containers.CreateApp(ctx, &vdr.CreateAppInput{EnvironmentID: "cth-5b2e8f1a0c3d", Name: "web-1", Image: "registry.vdrtech.ai/c42/shop:1.4", Port: 443, CPUm: 500, MemoryMB: 4096})
```

```
POST /v1/containers/apps HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
Content-Type: application/json

{
  "environment_id": "cth-5b2e8f1a0c3d",
  "name": "web-1",
  "image": "registry.vdrtech.ai/c42/shop:1.4",
  "port": 443,
  "replicas": 2,
  "cpu_m": 500,
  "memory_mb": 4096,
  "public": true,
  "env": {
    "env": "prod",
    "team": "web"
  },
  "data_path": "/var/lib/app",
  "data_gb": 10
}
```

### Answer

`201 Created`, an [App](#obj-App) object:

```
{
  "id": "app-3f9a2c7d1e04",
  "environment_id": "cth-5b2e8f1a0c3d",
  "name": "web-1",
  "image": "registry.vdrtech.ai/c42/shop:1.4",
  "port": 443,
  "replicas": 2,
  "cpu_m": 500,
  "memory_mb": 4096,
  "public_name": "shop-c42.vdrtech.ai",
  "data_path": "/var/lib/app",
  "data_gb": 10,
  "env": {
    "env": "prod",
    "team": "web"
  },
  "status": "running",
  "error": "",
  "created_at": "2026-11-27T10:15:00Z",
  "updated_at": "2026-11-27T10:15:00Z"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="UpdateApp"></a>

## UpdateApp

Change an app (image, size, copies, variables).

### Request

```
PATCH https://api.vdrtech.ai/v1/containers/apps/{id}
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes |  |
| `image` | body | string | no | Empty: keep. |
| `port` | body | integer | no | 0: keep. |
| `replicas` | body | integer | no | 0: keep. |
| `cpu_m` | body | integer | no | 0: keep. |
| `memory_mb` | body | integer | no | 0: keep. |
| `public` | body | boolean or null | no | null: keep. |
| `env` | body | object of string | no | null: keep; else all the variables (the whole set is replaced). |
| `env_set` | body | object of string | no | Add or change these variables; the others stay. Not with env. |
| `env_unset` | body | array of string | no | Remove these variables; the others stay. Not with env. |

### Examples

```
# Command line
vdr containers update-app --id app-3f9a2c7d1e04

// Go SDK
out, err := c.Containers.UpdateApp(ctx, &vdr.UpdateAppInput{ID: "app-3f9a2c7d1e04"})
```

```
PATCH /v1/containers/apps/app-3f9a2c7d1e04 HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
Content-Type: application/json

{
  "image": "registry.vdrtech.ai/c42/shop:1.4",
  "port": 443,
  "replicas": 2,
  "cpu_m": 500,
  "memory_mb": 4096,
  "public": true,
  "env": {
    "env": "prod",
    "team": "web"
  },
  "env_set": {
    "key": "value"
  },
  "env_unset": [
    "203.0.113.0/24"
  ]
}
```

### Answer

`200 OK`, an [App](#obj-App) object:

```
{
  "id": "app-3f9a2c7d1e04",
  "environment_id": "cth-5b2e8f1a0c3d",
  "name": "web-1",
  "image": "registry.vdrtech.ai/c42/shop:1.4",
  "port": 443,
  "replicas": 2,
  "cpu_m": 500,
  "memory_mb": 4096,
  "public_name": "shop-c42.vdrtech.ai",
  "data_path": "/var/lib/app",
  "data_gb": 10,
  "env": {
    "env": "prod",
    "team": "web"
  },
  "status": "running",
  "error": "",
  "created_at": "2026-11-27T10:15:00Z",
  "updated_at": "2026-11-27T10:15:00Z"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="StartApp"></a>

## StartApp

Start a stopped app.

### Request

```
POST https://api.vdrtech.ai/v1/containers/apps/{id}/start
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The resource ID or the numeric ID. |

### Examples

```
# Command line
vdr containers start-app --id app-3f9a2c7d1e04

// Go SDK
out, err := c.Containers.StartApp(ctx, &vdr.IDInput{ID: "app-3f9a2c7d1e04"})
```

```
POST /v1/containers/apps/app-3f9a2c7d1e04/start HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, an [App](#obj-App) object:

```
{
  "id": "app-3f9a2c7d1e04",
  "environment_id": "cth-5b2e8f1a0c3d",
  "name": "web-1",
  "image": "registry.vdrtech.ai/c42/shop:1.4",
  "port": 443,
  "replicas": 2,
  "cpu_m": 500,
  "memory_mb": 4096,
  "public_name": "shop-c42.vdrtech.ai",
  "data_path": "/var/lib/app",
  "data_gb": 10,
  "env": {
    "env": "prod",
    "team": "web"
  },
  "status": "running",
  "error": "",
  "created_at": "2026-11-27T10:15:00Z",
  "updated_at": "2026-11-27T10:15:00Z"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="StopApp"></a>

## StopApp

Stop an app (no copies run).

### Request

```
POST https://api.vdrtech.ai/v1/containers/apps/{id}/stop
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The resource ID or the numeric ID. |

### Examples

```
# Command line
vdr containers stop-app --id app-3f9a2c7d1e04

// Go SDK
out, err := c.Containers.StopApp(ctx, &vdr.IDInput{ID: "app-3f9a2c7d1e04"})
```

```
POST /v1/containers/apps/app-3f9a2c7d1e04/stop HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, an [App](#obj-App) object:

```
{
  "id": "app-3f9a2c7d1e04",
  "environment_id": "cth-5b2e8f1a0c3d",
  "name": "web-1",
  "image": "registry.vdrtech.ai/c42/shop:1.4",
  "port": 443,
  "replicas": 2,
  "cpu_m": 500,
  "memory_mb": 4096,
  "public_name": "shop-c42.vdrtech.ai",
  "data_path": "/var/lib/app",
  "data_gb": 10,
  "env": {
    "env": "prod",
    "team": "web"
  },
  "status": "running",
  "error": "",
  "created_at": "2026-11-27T10:15:00Z",
  "updated_at": "2026-11-27T10:15:00Z"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="RestartApp"></a>

## RestartApp

Restart an app's copies.

### Request

```
POST https://api.vdrtech.ai/v1/containers/apps/{id}/restart
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The resource ID or the numeric ID. |

### Examples

```
# Command line
vdr containers restart-app --id app-3f9a2c7d1e04

// Go SDK
out, err := c.Containers.RestartApp(ctx, &vdr.IDInput{ID: "app-3f9a2c7d1e04"})
```

```
POST /v1/containers/apps/app-3f9a2c7d1e04/restart HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, an [App](#obj-App) object:

```
{
  "id": "app-3f9a2c7d1e04",
  "environment_id": "cth-5b2e8f1a0c3d",
  "name": "web-1",
  "image": "registry.vdrtech.ai/c42/shop:1.4",
  "port": 443,
  "replicas": 2,
  "cpu_m": 500,
  "memory_mb": 4096,
  "public_name": "shop-c42.vdrtech.ai",
  "data_path": "/var/lib/app",
  "data_gb": 10,
  "env": {
    "env": "prod",
    "team": "web"
  },
  "status": "running",
  "error": "",
  "created_at": "2026-11-27T10:15:00Z",
  "updated_at": "2026-11-27T10:15:00Z"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="DeleteApp"></a>

## DeleteApp

Delete an app and its data.

### Request

```
DELETE https://api.vdrtech.ai/v1/containers/apps/{id}
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The resource ID or the numeric ID. |

### Examples

```
# Command line
vdr containers delete-app --id app-3f9a2c7d1e04

// Go SDK
err := c.Containers.DeleteApp(ctx, &vdr.IDInput{ID: "app-3f9a2c7d1e04"})
```

```
DELETE /v1/containers/apps/app-3f9a2c7d1e04 HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`204 No Content`, no body.

Errors: see [errors and limits](api-errors.md).

<a id="GetAppLogs"></a>

## GetAppLogs

The last log lines of each copy.

### Request

```
GET https://api.vdrtech.ai/v1/containers/apps/{id}/logs
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The resource ID or the numeric ID. |

### Examples

```
# Command line
vdr containers get-app-logs --id app-3f9a2c7d1e04

// Go SDK
out, err := c.Containers.GetAppLogs(ctx, &vdr.IDInput{ID: "app-3f9a2c7d1e04"})
```

```
GET /v1/containers/apps/app-3f9a2c7d1e04/logs HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, an [AppLogs](#obj-AppLogs) object:

```
{
  "pods": {
    "shop-7d9f-x2k4": "listening on :8080"
  }
}
```

Errors: see [errors and limits](api-errors.md).

<a id="ListAppDomains"></a>

## ListAppDomains

An app's own domains.

### Request

```
GET https://api.vdrtech.ai/v1/containers/apps/{id}/domains
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The resource ID or the numeric ID. |

### Examples

```
# Command line
vdr containers list-app-domains --id app-3f9a2c7d1e04

// Go SDK
out, err := c.Containers.ListAppDomains(ctx, &vdr.IDInput{ID: "app-3f9a2c7d1e04"})
```

```
GET /v1/containers/apps/app-3f9a2c7d1e04/domains HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, an [AppDomainList](#obj-AppDomainList) object:

```
{
  "items": [
    {
      "id": 7,
      "domain": "shop.example.com",
      "status": "running",
      "txt": "vdr-verify=8f3a…",
      "missing": "example",
      "checked_at": "2026-11-27T10:15:00Z"
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="AddAppDomain"></a>

## AddAppDomain

Add an own domain to an app.

### Request

```
POST https://api.vdrtech.ai/v1/containers/apps/{id}/domains
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The app's ID. |
| `domain` | body | string | yes |  |

### Examples

```
# Command line
vdr containers add-app-domain --id app-3f9a2c7d1e04 --domain shop.example.com

// Go SDK
out, err := c.Containers.AddAppDomain(ctx, &vdr.AddAppDomainInput{ID: "app-3f9a2c7d1e04", Domain: "shop.example.com"})
```

```
POST /v1/containers/apps/app-3f9a2c7d1e04/domains HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
Content-Type: application/json

{
  "domain": "shop.example.com"
}
```

### Answer

`200 OK`, an [AppDomain](#obj-AppDomain) object:

```
{
  "id": 7,
  "domain": "shop.example.com",
  "status": "running",
  "txt": "vdr-verify=8f3a…",
  "missing": "example",
  "checked_at": "2026-11-27T10:15:00Z"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="RemoveAppDomain"></a>

## RemoveAppDomain

Remove an own domain.

### Request

```
DELETE https://api.vdrtech.ai/v1/containers/apps/{id}/domains/{domain}
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The app's ID. |
| `domain` | path | integer | yes |  |

### Examples

```
# Command line
vdr containers remove-app-domain --id app-3f9a2c7d1e04 --domain 4

// Go SDK
err := c.Containers.RemoveAppDomain(ctx, &vdr.AppDomainInput{ID: "app-3f9a2c7d1e04", DomainID: 4})
```

```
DELETE /v1/containers/apps/app-3f9a2c7d1e04/domains/4 HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`204 No Content`, no body.

Errors: see [errors and limits](api-errors.md).

<a id="ListRegistryLogins"></a>

## ListRegistryLogins

The registry logins.

### Request

```
GET https://api.vdrtech.ai/v1/containers/registry/logins
```

### Examples

```
# Command line
vdr containers list-registry-logins

// Go SDK
out, err := c.Containers.ListRegistryLogins(ctx)
```

```
GET /v1/containers/registry/logins HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [RegistryLoginList](#obj-RegistryLoginList) object:

```
{
  "items": [
    {
      "id": 7,
      "name": "web-1",
      "username": "c42_shop__app",
      "push": true,
      "created_at": "2026-11-27T10:15:00Z",
      "last_used": "2026-11-27T10:15:00Z"
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="CreateRegistryLogin"></a>

## CreateRegistryLogin

Make a registry login.

### Request

```
POST https://api.vdrtech.ai/v1/containers/registry/logins
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `name` | body | string | yes |  |
| `push` | body | boolean | no | true: may push; false: pull only. |

### Examples

```
# Command line
vdr containers create-registry-login --name web-1

// Go SDK
out, err := c.Containers.CreateRegistryLogin(ctx, &vdr.CreateRegistryLoginInput{Name: "web-1"})
```

```
POST /v1/containers/registry/logins HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
Content-Type: application/json

{
  "name": "web-1",
  "push": true
}
```

### Answer

`201 Created`, a [NewRegistryLogin](#obj-NewRegistryLogin) object:

```
{
  "login": {
    "id": 7,
    "name": "web-1",
    "username": "c42_shop__app",
    "push": true,
    "created_at": "2026-11-27T10:15:00Z",
    "last_used": "2026-11-27T10:15:00Z"
  },
  "password": "Yq8…(shown once)",
  "registry": "example"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="DeleteRegistryLogin"></a>

## DeleteRegistryLogin

Delete a registry login.

### Request

```
DELETE https://api.vdrtech.ai/v1/containers/registry/logins/{id}
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | integer | yes |  |

### Examples

```
# Command line
vdr containers delete-registry-login --id app-3f9a2c7d1e04

// Go SDK
err := c.Containers.DeleteRegistryLogin(ctx, &vdr.NumIDInput{ID: 7})
```

```
DELETE /v1/containers/registry/logins/7 HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`204 No Content`, no body.

Errors: see [errors and limits](api-errors.md).

<a id="ListRepositories"></a>

## ListRepositories

The organisation's images and tags.

### Request

```
GET https://api.vdrtech.ai/v1/containers/registry/repositories
```

### Examples

```
# Command line
vdr containers list-repositories

// Go SDK
out, err := c.Containers.ListRepositories(ctx)
```

```
GET /v1/containers/registry/repositories HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [RepositoryList](#obj-RepositoryList) object:

```
{
  "items": [
    {
      "name": "web-1",
      "tags": [
        "1.4",
        "1.3"
      ]
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="DeleteImageTag"></a>

## DeleteImageTag

Delete an image tag.

### Request

```
POST https://api.vdrtech.ai/v1/containers/registry/delete-tag
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `repository` | body | string | yes |  |
| `tag` | body | string | yes |  |

### Examples

```
# Command line
vdr containers delete-image-tag --repository shop --tag 1.4

// Go SDK
err := c.Containers.DeleteImageTag(ctx, &vdr.DeleteImageTagInput{Repository: "shop", Tag: "1.4"})
```

```
POST /v1/containers/registry/delete-tag HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
Content-Type: application/json

{
  "repository": "shop",
  "tag": "1.4"
}
```

### Answer

`204 No Content`, no body.

Errors: see [errors and limits](api-errors.md).

<a id="objects"></a>

## Objects

<a id="obj-ContainerPlanList"></a>

### ContainerPlanList

| Field | Type | Description |
|---|---|---|
| `items` | array of [ContainerPlan](#obj-ContainerPlan) |  |

<a id="obj-EnvironmentList"></a>

### EnvironmentList

| Field | Type | Description |
|---|---|---|
| `items` | array of [Environment](#obj-Environment) |  |

<a id="obj-Environment"></a>

### Environment

| Field | Type | Description |
|---|---|---|
| `id` | string | cth-… |
| `name` | string |  |
| `plan` | string |  |
| `region` | string |  |
| `subscription_id` | integer |  |
| `address` | string | The private address. |
| `vcpus` | integer |  |
| `memory_mb` | integer |  |
| `disk_gb` | integer |  |
| `status` | string | creating, ready, failed, deleting |
| `error` | string |  |
| `apps` | integer |  |
| `created_at` | time |  |

<a id="obj-AppList"></a>

### AppList

| Field | Type | Description |
|---|---|---|
| `items` | array of [App](#obj-App) |  |

<a id="obj-App"></a>

### App

| Field | Type | Description |
|---|---|---|
| `id` | string | app-… |
| `environment_id` | string |  |
| `name` | string |  |
| `image` | string |  |
| `port` | integer |  |
| `replicas` | integer |  |
| `cpu_m` | integer | CPU limit, millicores. |
| `memory_mb` | integer |  |
| `public_name` | string | The app's public name; empty: private only. |
| `data_path` | string |  |
| `data_gb` | integer |  |
| `env` | object of string | The environment variables. GetApp only, and only for a caller with the Write right. |
| `status` | string |  |
| `error` | string |  |
| `created_at` | time |  |
| `updated_at` | time |  |

<a id="obj-AppLogs"></a>

### AppLogs

| Field | Type | Description |
|---|---|---|
| `pods` | object of string | The last lines of each copy's log. |

<a id="obj-AppDomainList"></a>

### AppDomainList

| Field | Type | Description |
|---|---|---|
| `items` | array of [AppDomain](#obj-AppDomain) |  |

<a id="obj-AppDomain"></a>

### AppDomain

| Field | Type | Description |
|---|---|---|
| `id` | integer |  |
| `domain` | string |  |
| `status` | string | pending, active |
| `txt` | string | The TXT value that proves the domain is yours. |
| `missing` | string | What the last check did not find: txt, address. |
| `checked_at` | time or null |  |

<a id="obj-RegistryLoginList"></a>

### RegistryLoginList

| Field | Type | Description |
|---|---|---|
| `items` | array of [RegistryLogin](#obj-RegistryLogin) |  |

<a id="obj-NewRegistryLogin"></a>

### NewRegistryLogin

| Field | Type | Description |
|---|---|---|
| `login` | [RegistryLogin](#obj-RegistryLogin) |  |
| `password` | string | Shown only in this answer. |
| `registry` | string |  |

<a id="obj-RepositoryList"></a>

### RepositoryList

| Field | Type | Description |
|---|---|---|
| `items` | array of [Repository](#obj-Repository) |  |

<a id="obj-ContainerPlan"></a>

### ContainerPlan

| Field | Type | Description |
|---|---|---|
| `key` | string |  |
| `label` | string |  |
| `vcpus` | integer |  |
| `memory_mb` | integer |  |
| `disk_gb` | integer |  |
| `eur_month` | number |  |

<a id="obj-RegistryLogin"></a>

### RegistryLogin

| Field | Type | Description |
|---|---|---|
| `id` | integer |  |
| `name` | string |  |
| `username` | string |  |
| `push` | boolean |  |
| `created_at` | time |  |
| `last_used` | time or null |  |

<a id="obj-Repository"></a>

### Repository

| Field | Type | Description |
|---|---|---|
| `name` | string |  |
| `tags` | array of string |  |

---

Generated from the API model of the VDR Tech platform. The same pages are at https://vdrtech.ai/docs/api-containers/.
