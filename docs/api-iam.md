# Identity and access API

The operations of this service, with their parameters, examples and answers. Read the [authentication guide](api-authentication.md) first.

<a id="operations"></a>

## Operations

Projects, users, groups, roles, API tokens and access keys. SDK: `c.IAM` · CLI: `vdr iam` · HTTP: `https://api.vdrtech.ai/v1/iam/`

| Operation | Request | Description |
|---|---|---|
| [`GetCallerIdentity`](#GetCallerIdentity) | `GET /v1/iam/whoami` | Who the credential is, with its roles. |
| [`ListProjects`](#ListProjects) | `GET /v1/iam/projects` | The projects the caller can see. |
| [`CreateProject`](#CreateProject) | `POST /v1/iam/projects` | Make a project. |
| [`DeleteProject`](#DeleteProject) | `DELETE /v1/iam/projects/{id}` | Delete an empty project. |
| [`ListUsers`](#ListUsers) | `GET /v1/iam/users` | The organisation's users. |
| [`ListGroups`](#ListGroups) | `GET /v1/iam/groups` | The organisation's groups. |
| [`ListGrants`](#ListGrants) | `GET /v1/iam/grants` | The role grants. |
| [`CreateGrant`](#CreateGrant) | `POST /v1/iam/grants` | Give a user, group or token a role on the organisation or a project. |
| [`DeleteGrant`](#DeleteGrant) | `DELETE /v1/iam/grants/{id}` | Remove a grant. |
| [`ListTokens`](#ListTokens) | `GET /v1/iam/tokens` | The API tokens, with their access keys. |
| [`RevokeToken`](#RevokeToken) | `DELETE /v1/iam/tokens/{id}` | End a token, its access keys and its grants. |
| [`CreateAccessKey`](#CreateAccessKey) | `POST /v1/iam/tokens/{id}/access-keys` | Add an access key to a token (at most two). |
| [`DeleteAccessKey`](#DeleteAccessKey) | `DELETE /v1/iam/tokens/{id}/access-keys/{key}` | Delete an access key. |

<a id="GetCallerIdentity"></a>

## GetCallerIdentity

Who the credential is, with its roles.

### Request

```
GET https://api.vdrtech.ai/v1/iam/whoami
```

### Examples

```
# Command line
vdr iam get-caller-identity

// Go SDK
out, err := c.IAM.GetCallerIdentity(ctx)
```

```
GET /v1/iam/whoami HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, an [Identity](#obj-Identity) object:

```
{
  "organisation": 42,
  "account": "483920174625",
  "name": "web-1",
  "user": 24,
  "token": 3,
  "roles": [
    "operator"
  ],
  "project_roles": {
    "7": "operator"
  }
}
```

Errors: see [errors and limits](api-errors.md).

<a id="ListProjects"></a>

## ListProjects

The projects the caller can see.

### Request

```
GET https://api.vdrtech.ai/v1/iam/projects
```

### Examples

```
# Command line
vdr iam list-projects

// Go SDK
out, err := c.IAM.ListProjects(ctx)
```

```
GET /v1/iam/projects HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [ProjectList](#obj-ProjectList) object:

```
{
  "items": [
    {
      "id": 7,
      "name": "web-1",
      "description": "Production workloads",
      "created_at": "2026-11-27T10:15:00Z",
      "resources": 9
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="CreateProject"></a>

## CreateProject

Make a project.

### Request

```
POST https://api.vdrtech.ai/v1/iam/projects
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `name` | body | string | yes | 2 to 40 characters. |
| `description` | body | string | no |  |

### Examples

```
# Command line
vdr iam create-project --name web-1

// Go SDK
out, err := c.IAM.CreateProject(ctx, &vdr.CreateProjectInput{Name: "web-1"})
```

```
POST /v1/iam/projects HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
Content-Type: application/json

{
  "name": "web-1",
  "description": "Production workloads"
}
```

### Answer

`201 Created`, a [Project](#obj-Project) object:

```
{
  "id": 7,
  "name": "web-1",
  "description": "Production workloads",
  "created_at": "2026-11-27T10:15:00Z",
  "resources": 9
}
```

Errors: see [errors and limits](api-errors.md).

<a id="DeleteProject"></a>

## DeleteProject

Delete an empty project.

### Request

```
DELETE https://api.vdrtech.ai/v1/iam/projects/{id}
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The resource ID or the numeric ID. |

### Examples

```
# Command line
vdr iam delete-project --id prj-3f9a2c7d1e04

// Go SDK
err := c.IAM.DeleteProject(ctx, &vdr.IDInput{ID: "prj-3f9a2c7d1e04"})
```

```
DELETE /v1/iam/projects/prj-3f9a2c7d1e04 HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`204 No Content`, no body.

Errors: see [errors and limits](api-errors.md).

<a id="ListUsers"></a>

## ListUsers

The organisation's users.

### Request

```
GET https://api.vdrtech.ai/v1/iam/users
```

### Examples

```
# Command line
vdr iam list-users

// Go SDK
out, err := c.IAM.ListUsers(ctx)
```

```
GET /v1/iam/users HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, an [UserList](#obj-UserList) object:

```
{
  "items": [
    {
      "id": 7,
      "email": "ana@example.com",
      "name": "web-1",
      "role": "operator",
      "two_step": true,
      "disabled": false,
      "last_login": "2026-11-27T10:15:00Z"
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="ListGroups"></a>

## ListGroups

The organisation's groups.

### Request

```
GET https://api.vdrtech.ai/v1/iam/groups
```

### Examples

```
# Command line
vdr iam list-groups

// Go SDK
out, err := c.IAM.ListGroups(ctx)
```

```
GET /v1/iam/groups HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [GroupList](#obj-GroupList) object:

```
{
  "items": [
    {
      "id": 7,
      "name": "web-1",
      "description": "Production workloads",
      "members": [
        24,
        31
      ]
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="ListGrants"></a>

## ListGrants

The role grants.

### Request

```
GET https://api.vdrtech.ai/v1/iam/grants
```

### Examples

```
# Command line
vdr iam list-grants

// Go SDK
out, err := c.IAM.ListGrants(ctx)
```

```
GET /v1/iam/grants HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [GrantList](#obj-GrantList) object:

```
{
  "items": [
    {
      "id": 7,
      "project_id": 7,
      "project": "default",
      "subject_type": "user",
      "subject_id": 24,
      "subject": "ana@example.com",
      "role": "operator"
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="CreateGrant"></a>

## CreateGrant

Give a user, group or token a role on the organisation or a project.

### Request

```
POST https://api.vdrtech.ai/v1/iam/grants
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `project_id` | body | integer | no | 0: the whole organisation. |
| `subject_type` | body | string | yes | user, group or token. |
| `subject_id` | body | integer | yes |  |
| `role` | body | string | yes | owner, admin, operator, viewer or billing. |

### Examples

```
# Command line
vdr iam create-grant --subject-type user --subject-id 24 --role operator

// Go SDK
err := c.IAM.CreateGrant(ctx, &vdr.CreateGrantInput{SubjectType: "user", SubjectID: 24, Role: "operator"})
```

```
POST /v1/iam/grants HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
Content-Type: application/json

{
  "project_id": 7,
  "subject_type": "user",
  "subject_id": 24,
  "role": "operator"
}
```

### Answer

`204 No Content`, no body.

Errors: see [errors and limits](api-errors.md).

<a id="DeleteGrant"></a>

## DeleteGrant

Remove a grant.

### Request

```
DELETE https://api.vdrtech.ai/v1/iam/grants/{id}
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The resource ID or the numeric ID. |

### Examples

```
# Command line
vdr iam delete-grant --id prj-3f9a2c7d1e04

// Go SDK
err := c.IAM.DeleteGrant(ctx, &vdr.IDInput{ID: "prj-3f9a2c7d1e04"})
```

```
DELETE /v1/iam/grants/prj-3f9a2c7d1e04 HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`204 No Content`, no body.

Errors: see [errors and limits](api-errors.md).

<a id="ListTokens"></a>

## ListTokens

The API tokens, with their access keys.

### Request

```
GET https://api.vdrtech.ai/v1/iam/tokens
```

### Examples

```
# Command line
vdr iam list-tokens

// Go SDK
out, err := c.IAM.ListTokens(ctx)
```

```
GET /v1/iam/tokens HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [TokenList](#obj-TokenList) object:

```
{
  "items": [
    {
      "id": 7,
      "name": "web-1",
      "prefix": "vdrk_AbCdEf",
      "created_by": "ana@example.com",
      "created_at": "2026-11-27T10:15:00Z",
      "expires_at": "2026-11-27T10:15:00Z",
      "last_used_at": "2026-11-27T10:15:00Z",
      "last_used_ip": "198.51.100.7",
      "access_keys": [
        {
          "access_key_id": null,
          "created_at": null,
          "last_used_at": null
        }
      ]
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="RevokeToken"></a>

## RevokeToken

End a token, its access keys and its grants.

### Request

```
DELETE https://api.vdrtech.ai/v1/iam/tokens/{id}
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The resource ID or the numeric ID. |

### Examples

```
# Command line
vdr iam revoke-token --id prj-3f9a2c7d1e04

// Go SDK
err := c.IAM.RevokeToken(ctx, &vdr.IDInput{ID: "prj-3f9a2c7d1e04"})
```

```
DELETE /v1/iam/tokens/prj-3f9a2c7d1e04 HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`204 No Content`, no body.

Errors: see [errors and limits](api-errors.md).

<a id="CreateAccessKey"></a>

## CreateAccessKey

Add an access key to a token (at most two).

### Request

```
POST https://api.vdrtech.ai/v1/iam/tokens/{id}/access-keys
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The resource ID or the numeric ID. |

### Examples

```
# Command line
vdr iam create-access-key --id prj-3f9a2c7d1e04

// Go SDK
out, err := c.IAM.CreateAccessKey(ctx, &vdr.IDInput{ID: "prj-3f9a2c7d1e04"})
```

```
POST /v1/iam/tokens/prj-3f9a2c7d1e04/access-keys HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`201 Created`, a [NewAccessKey](#obj-NewAccessKey) object:

```
{
  "access_key_id": "VDRKZ4NMEQ2QX7LJ3B5A",
  "secret_access_key": "w5Lr0…(shown once)"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="DeleteAccessKey"></a>

## DeleteAccessKey

Delete an access key.

### Request

```
DELETE https://api.vdrtech.ai/v1/iam/tokens/{id}/access-keys/{key}
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The token's ID. |
| `key` | path | string | yes |  |

### Examples

```
# Command line
vdr iam delete-access-key --id prj-3f9a2c7d1e04 --key micro

// Go SDK
err := c.IAM.DeleteAccessKey(ctx, &vdr.AccessKeyInput{ID: "prj-3f9a2c7d1e04", AccessKeyID: "micro"})
```

```
DELETE /v1/iam/tokens/prj-3f9a2c7d1e04/access-keys/micro HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`204 No Content`, no body.

Errors: see [errors and limits](api-errors.md).

<a id="objects"></a>

## Objects

<a id="obj-Identity"></a>

### Identity

| Field | Type | Description |
|---|---|---|
| `organisation` | integer | The organisation's number. |
| `account` | string | The organisation's 12-digit account number (in TRNs). |
| `name` | string |  |
| `user` | integer |  |
| `token` | integer |  |
| `roles` | array of string | Roles on the whole organisation. |
| `project_roles` | object of string | Role on each project, by project ID. |

<a id="obj-ProjectList"></a>

### ProjectList

| Field | Type | Description |
|---|---|---|
| `items` | array of [Project](#obj-Project) |  |

<a id="obj-Project"></a>

### Project

| Field | Type | Description |
|---|---|---|
| `id` | integer |  |
| `name` | string |  |
| `description` | string |  |
| `created_at` | time |  |
| `resources` | integer |  |

<a id="obj-UserList"></a>

### UserList

| Field | Type | Description |
|---|---|---|
| `items` | array of [User](#obj-User) |  |

<a id="obj-GroupList"></a>

### GroupList

| Field | Type | Description |
|---|---|---|
| `items` | array of [Group](#obj-Group) |  |

<a id="obj-GrantList"></a>

### GrantList

| Field | Type | Description |
|---|---|---|
| `items` | array of [Grant](#obj-Grant) |  |

<a id="obj-TokenList"></a>

### TokenList

| Field | Type | Description |
|---|---|---|
| `items` | array of [Token](#obj-Token) |  |

<a id="obj-NewAccessKey"></a>

### NewAccessKey

| Field | Type | Description |
|---|---|---|
| `access_key_id` | string |  |
| `secret_access_key` | string | Shown only in this answer. |

<a id="obj-User"></a>

### User

| Field | Type | Description |
|---|---|---|
| `id` | integer |  |
| `email` | string |  |
| `name` | string |  |
| `role` | string | Role on the whole organisation. |
| `two_step` | boolean |  |
| `disabled` | boolean |  |
| `last_login` | time or null |  |

<a id="obj-Group"></a>

### Group

| Field | Type | Description |
|---|---|---|
| `id` | integer |  |
| `name` | string |  |
| `description` | string |  |
| `members` | array of integer | User IDs. |

<a id="obj-Grant"></a>

### Grant

| Field | Type | Description |
|---|---|---|
| `id` | integer |  |
| `project_id` | integer or null | null: the whole organisation. |
| `project` | string |  |
| `subject_type` | string | user, group or token. |
| `subject_id` | integer |  |
| `subject` | string |  |
| `role` | string |  |

<a id="obj-Token"></a>

### Token

| Field | Type | Description |
|---|---|---|
| `id` | integer |  |
| `name` | string |  |
| `prefix` | string |  |
| `created_by` | string |  |
| `created_at` | time |  |
| `expires_at` | time or null |  |
| `last_used_at` | time or null |  |
| `last_used_ip` | string |  |
| `access_keys` | array of [AccessKey](#obj-AccessKey) |  |

<a id="obj-AccessKey"></a>

### AccessKey

| Field | Type | Description |
|---|---|---|
| `access_key_id` | string |  |
| `created_at` | time |  |
| `last_used_at` | time or null |  |

---

Generated from the API model of the VDR Tech platform. The same pages are at https://vdrtech.ai/docs/api-iam/.
