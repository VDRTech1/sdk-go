# Databases API

The operations of this service, with their parameters, examples and answers. Read the [authentication guide](api-authentication.md) first.

<a id="operations"></a>

## Operations

Database servers, databases and their users. SDK: `c.Databases` · CLI: `vdr databases` · HTTP: `https://api.vdrtech.ai/v1/databases/`

| Operation | Request | Description |
|---|---|---|
| [`ListDatabasePlans`](#ListDatabasePlans) | `GET /v1/databases/plans` | The database server plans. |
| [`ListDatabaseServers`](#ListDatabaseServers) | `GET /v1/databases/servers` | The database servers. |
| [`GetDatabaseServer`](#GetDatabaseServer) | `GET /v1/databases/servers/{id}` | One database server. |
| [`CreateDatabaseServer`](#CreateDatabaseServer) | `POST /v1/databases/servers` | Make a database server. Poll GetDatabaseServer until ready. |
| [`DeleteDatabaseServer`](#DeleteDatabaseServer) | `DELETE /v1/databases/servers/{id}` | Delete a database server with all its databases. |
| [`ListDatabases`](#ListDatabases) | `GET /v1/databases/databases` | The databases. |
| [`GetDatabase`](#GetDatabase) | `GET /v1/databases/databases/{id}` | One database, with its users. |
| [`CreateDatabase`](#CreateDatabase) | `POST /v1/databases/databases` | Make a database on a server, with its first user. |
| [`DeleteDatabase`](#DeleteDatabase) | `DELETE /v1/databases/databases/{id}` | Delete a database and its data. |
| [`CreateDatabaseUser`](#CreateDatabaseUser) | `POST /v1/databases/databases/{id}/users` | Add a user to a database. |
| [`DeleteDatabaseUser`](#DeleteDatabaseUser) | `DELETE /v1/databases/databases/{id}/users/{user}` | Remove a user. |
| [`ResetDatabasePassword`](#ResetDatabasePassword) | `POST /v1/databases/databases/{id}/users/{user}/password` | Give a user a new password. |

<a id="ListDatabasePlans"></a>

## ListDatabasePlans

The database server plans.

### Request

```
GET https://api.vdrtech.ai/v1/databases/plans
```

### Examples

```
# Command line
vdr databases list-database-plans

// Go SDK
out, err := c.Databases.ListDatabasePlans(ctx)
```

```
GET /v1/databases/plans HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [DatabasePlanList](#obj-DatabasePlanList) object:

```
{
  "items": [
    {
      "key": "micro",
      "label": "Sovereign Micro",
      "engines": [
        "mysql",
        "redis"
      ],
      "vcpus": 2,
      "memory_mb": 4096,
      "storage_gb": 60,
      "eur_month": 14
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="ListDatabaseServers"></a>

## ListDatabaseServers

The database servers.

### Request

```
GET https://api.vdrtech.ai/v1/databases/servers
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `subscription` | query | integer | no | 0: every subscription the caller can see. |

### Examples

```
# Command line
vdr databases list-database-servers

// Go SDK
out, err := c.Databases.ListDatabaseServers(ctx, &vdr.ListBySubscriptionInput{})
```

```
GET /v1/databases/servers HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [DatabaseServerList](#obj-DatabaseServerList) object:

```
{
  "items": [
    {
      "id": "dbs-3f9a2c7d1e04",
      "name": "web-1",
      "engine": "mysql",
      "plan": "dedicated-micro",
      "region": "fr1",
      "subscription_id": 1,
      "address": "10.145.0.10",
      "port": 443,
      "vcpus": 2,
      "memory_mb": 4096,
      "disk_gb": 60,
      "status": "running",
      "error": "",
      "databases": 3,
      "created_at": "2026-11-27T10:15:00Z"
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="GetDatabaseServer"></a>

## GetDatabaseServer

One database server.

### Request

```
GET https://api.vdrtech.ai/v1/databases/servers/{id}
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The resource ID or the numeric ID. |

### Examples

```
# Command line
vdr databases get-database-server --id dbs-3f9a2c7d1e04

// Go SDK
out, err := c.Databases.GetDatabaseServer(ctx, &vdr.IDInput{ID: "dbs-3f9a2c7d1e04"})
```

```
GET /v1/databases/servers/dbs-3f9a2c7d1e04 HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [DatabaseServer](#obj-DatabaseServer) object:

```
{
  "id": "dbs-3f9a2c7d1e04",
  "name": "web-1",
  "engine": "mysql",
  "plan": "dedicated-micro",
  "region": "fr1",
  "subscription_id": 1,
  "address": "10.145.0.10",
  "port": 443,
  "vcpus": 2,
  "memory_mb": 4096,
  "disk_gb": 60,
  "status": "running",
  "error": "",
  "databases": 3,
  "created_at": "2026-11-27T10:15:00Z"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="CreateDatabaseServer"></a>

## CreateDatabaseServer

Make a database server. Poll GetDatabaseServer until ready.

The work continues after the answer. Read the resource until its status changes, or use `--wait` in the command line and the waiters of the SDK.

### Request

```
POST https://api.vdrtech.ai/v1/databases/servers
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `name` | body | string | yes |  |
| `engine` | body | string | yes | An engine of the plan. |
| `plan` | body | string | yes | A plan's key from ListDatabasePlans. |
| `subscription_id` | body | integer | no | Default: the organisation's default subscription. |
| `subnet_id` | body | integer | no | A cloud subnet; 0: the default. |

### Examples

```
# Command line
vdr databases create-database-server --name web-1 --engine mysql --plan dedicated-micro --wait

// Go SDK
out, err := c.Databases.CreateDatabaseServer(ctx, &vdr.CreateDatabaseServerInput{Name: "web-1", Engine: "mysql", Plan: "dedicated-micro"})
```

```
POST /v1/databases/servers HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
Content-Type: application/json

{
  "name": "web-1",
  "engine": "mysql",
  "plan": "dedicated-micro",
  "subscription_id": 1,
  "subnet_id": 1
}
```

### Answer

`202 Accepted`, a [DatabaseServer](#obj-DatabaseServer) object:

```
{
  "id": "dbs-3f9a2c7d1e04",
  "name": "web-1",
  "engine": "mysql",
  "plan": "dedicated-micro",
  "region": "fr1",
  "subscription_id": 1,
  "address": "10.145.0.10",
  "port": 443,
  "vcpus": 2,
  "memory_mb": 4096,
  "disk_gb": 60,
  "status": "running",
  "error": "",
  "databases": 3,
  "created_at": "2026-11-27T10:15:00Z"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="DeleteDatabaseServer"></a>

## DeleteDatabaseServer

Delete a database server with all its databases.

The work continues after the answer. Read the resource until its status changes, or use `--wait` in the command line and the waiters of the SDK.

### Request

```
DELETE https://api.vdrtech.ai/v1/databases/servers/{id}
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The resource ID or the numeric ID. |

### Examples

```
# Command line
vdr databases delete-database-server --id dbs-3f9a2c7d1e04 --wait

// Go SDK
err := c.Databases.DeleteDatabaseServer(ctx, &vdr.IDInput{ID: "dbs-3f9a2c7d1e04"})
```

```
DELETE /v1/databases/servers/dbs-3f9a2c7d1e04 HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`204 No Content`, no body.

Errors: see [errors and limits](api-errors.md).

<a id="ListDatabases"></a>

## ListDatabases

The databases.

### Request

```
GET https://api.vdrtech.ai/v1/databases/databases
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `subscription` | query | integer | no | 0: every subscription the caller can see. |

### Examples

```
# Command line
vdr databases list-databases

// Go SDK
out, err := c.Databases.ListDatabases(ctx, &vdr.ListBySubscriptionInput{})
```

```
GET /v1/databases/databases HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [DatabaseList](#obj-DatabaseList) object:

```
{
  "items": [
    {
      "id": "dbs-3f9a2c7d1e04",
      "name": "web-1",
      "db_name": "c42_shop",
      "engine": "mysql",
      "server_id": "dbs-91c0a2e4b7d1",
      "status": "running",
      "size_bytes": 1,
      "users": [
        {
          "username": null,
          "created_at": null
        }
      ],
      "created_at": "2026-11-27T10:15:00Z"
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="GetDatabase"></a>

## GetDatabase

One database, with its users.

### Request

```
GET https://api.vdrtech.ai/v1/databases/databases/{id}
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The resource ID or the numeric ID. |

### Examples

```
# Command line
vdr databases get-database --id dbs-3f9a2c7d1e04

// Go SDK
out, err := c.Databases.GetDatabase(ctx, &vdr.IDInput{ID: "dbs-3f9a2c7d1e04"})
```

```
GET /v1/databases/databases/dbs-3f9a2c7d1e04 HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [Database](#obj-Database) object:

```
{
  "id": "dbs-3f9a2c7d1e04",
  "name": "web-1",
  "db_name": "c42_shop",
  "engine": "mysql",
  "server_id": "dbs-91c0a2e4b7d1",
  "status": "running",
  "size_bytes": 1,
  "users": [
    {
      "username": "c42_shop__app",
      "created_at": "2026-11-27T10:15:00Z"
    }
  ],
  "created_at": "2026-11-27T10:15:00Z"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="CreateDatabase"></a>

## CreateDatabase

Make a database on a server, with its first user.

### Request

```
POST https://api.vdrtech.ai/v1/databases/databases
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `server_id` | body | string | yes |  |
| `name` | body | string | yes | 2 to 30 lower-case letters, digits and single underscores, starting with a letter. |

### Examples

```
# Command line
vdr databases create-database --server-id dbs-91c0a2e4b7d1 --name web-1

// Go SDK
out, err := c.Databases.CreateDatabase(ctx, &vdr.CreateDatabaseInput{ServerID: "dbs-91c0a2e4b7d1", Name: "web-1"})
```

```
POST /v1/databases/databases HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
Content-Type: application/json

{
  "server_id": "dbs-91c0a2e4b7d1",
  "name": "web-1"
}
```

### Answer

`201 Created`, a [NewDatabase](#obj-NewDatabase) object:

```
{
  "database": {
    "id": "dbs-3f9a2c7d1e04",
    "name": "web-1",
    "db_name": "c42_shop",
    "engine": "mysql",
    "server_id": "dbs-91c0a2e4b7d1",
    "status": "running",
    "size_bytes": 1,
    "users": [
      {
        "username": "c42_shop__app",
        "created_at": "2026-11-27T10:15:00Z"
      }
    ],
    "created_at": "2026-11-27T10:15:00Z"
  },
  "username": "c42_shop__app",
  "password": "Yq8…(shown once)"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="DeleteDatabase"></a>

## DeleteDatabase

Delete a database and its data.

### Request

```
DELETE https://api.vdrtech.ai/v1/databases/databases/{id}
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The resource ID or the numeric ID. |

### Examples

```
# Command line
vdr databases delete-database --id dbs-3f9a2c7d1e04

// Go SDK
err := c.Databases.DeleteDatabase(ctx, &vdr.IDInput{ID: "dbs-3f9a2c7d1e04"})
```

```
DELETE /v1/databases/databases/dbs-3f9a2c7d1e04 HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`204 No Content`, no body.

Errors: see [errors and limits](api-errors.md).

<a id="CreateDatabaseUser"></a>

## CreateDatabaseUser

Add a user to a database.

### Request

```
POST https://api.vdrtech.ai/v1/databases/databases/{id}/users
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The database's ID. |
| `username` | body | string | yes |  |

### Examples

```
# Command line
vdr databases create-database-user --id dbs-3f9a2c7d1e04 --username c42_shop__app

// Go SDK
out, err := c.Databases.CreateDatabaseUser(ctx, &vdr.DatabaseUserInput{ID: "dbs-3f9a2c7d1e04", Username: "c42_shop__app"})
```

```
POST /v1/databases/databases/dbs-3f9a2c7d1e04/users HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
Content-Type: application/json

{
  "username": "c42_shop__app"
}
```

### Answer

`201 Created`, a [DatabaseCredentials](#obj-DatabaseCredentials) object:

```
{
  "username": "c42_shop__app",
  "password": "Yq8…(shown once)"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="DeleteDatabaseUser"></a>

## DeleteDatabaseUser

Remove a user.

### Request

```
DELETE https://api.vdrtech.ai/v1/databases/databases/{id}/users/{user}
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The database's ID. |
| `user` | path | string | yes |  |

### Examples

```
# Command line
vdr databases delete-database-user --id dbs-3f9a2c7d1e04 --user example

// Go SDK
err := c.Databases.DeleteDatabaseUser(ctx, &vdr.DatabaseUserPathInput{ID: "dbs-3f9a2c7d1e04", Username: "example"})
```

```
DELETE /v1/databases/databases/dbs-3f9a2c7d1e04/users/example HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`204 No Content`, no body.

Errors: see [errors and limits](api-errors.md).

<a id="ResetDatabasePassword"></a>

## ResetDatabasePassword

Give a user a new password.

### Request

```
POST https://api.vdrtech.ai/v1/databases/databases/{id}/users/{user}/password
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The database's ID. |
| `user` | path | string | yes |  |

### Examples

```
# Command line
vdr databases reset-database-password --id dbs-3f9a2c7d1e04 --user example

// Go SDK
out, err := c.Databases.ResetDatabasePassword(ctx, &vdr.DatabaseUserPathInput{ID: "dbs-3f9a2c7d1e04", Username: "example"})
```

```
POST /v1/databases/databases/dbs-3f9a2c7d1e04/users/example/password HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [DatabaseCredentials](#obj-DatabaseCredentials) object:

```
{
  "username": "c42_shop__app",
  "password": "Yq8…(shown once)"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="objects"></a>

## Objects

<a id="obj-DatabasePlanList"></a>

### DatabasePlanList

| Field | Type | Description |
|---|---|---|
| `items` | array of [DatabasePlan](#obj-DatabasePlan) |  |

<a id="obj-DatabaseServerList"></a>

### DatabaseServerList

| Field | Type | Description |
|---|---|---|
| `items` | array of [DatabaseServer](#obj-DatabaseServer) |  |

<a id="obj-DatabaseServer"></a>

### DatabaseServer

| Field | Type | Description |
|---|---|---|
| `id` | string | dbs-… |
| `name` | string |  |
| `engine` | string |  |
| `plan` | string |  |
| `region` | string |  |
| `subscription_id` | integer |  |
| `address` | string | The private address. |
| `port` | integer |  |
| `vcpus` | integer |  |
| `memory_mb` | integer |  |
| `disk_gb` | integer |  |
| `status` | string | creating, ready, failed, deleting |
| `error` | string |  |
| `databases` | integer |  |
| `created_at` | time |  |

<a id="obj-DatabaseList"></a>

### DatabaseList

| Field | Type | Description |
|---|---|---|
| `items` | array of [Database](#obj-Database) |  |

<a id="obj-Database"></a>

### Database

| Field | Type | Description |
|---|---|---|
| `id` | string | db-… |
| `name` | string |  |
| `db_name` | string | The name on the server. |
| `engine` | string |  |
| `server_id` | string |  |
| `status` | string |  |
| `size_bytes` | integer or null | null: not measured yet. |
| `users` | array of [DatabaseUser](#obj-DatabaseUser) |  |
| `created_at` | time |  |

<a id="obj-NewDatabase"></a>

### NewDatabase

| Field | Type | Description |
|---|---|---|
| `database` | [Database](#obj-Database) |  |
| `username` | string |  |
| `password` | string | Shown only in this answer. |

<a id="obj-DatabaseCredentials"></a>

### DatabaseCredentials

| Field | Type | Description |
|---|---|---|
| `username` | string |  |
| `password` | string | Shown only in this answer. |

<a id="obj-DatabasePlan"></a>

### DatabasePlan

| Field | Type | Description |
|---|---|---|
| `key` | string |  |
| `label` | string |  |
| `engines` | array of string | The engine keys that the plan offers. |
| `vcpus` | integer |  |
| `memory_mb` | integer |  |
| `storage_gb` | integer |  |
| `eur_month` | number |  |

<a id="obj-DatabaseUser"></a>

### DatabaseUser

| Field | Type | Description |
|---|---|---|
| `username` | string |  |
| `created_at` | time |  |

---

Generated from the API model of the VDR Tech platform. The same pages are at https://vdrtech.ai/docs/api-databases/.
