# Identity and access API

The operations of this service, with their parameters, examples and answers. Read the [authentication guide](api-authentication.md) first.

<a id="operations"></a>

## Operations

Subscriptions, users, groups, roles, API tokens and access keys. SDK: `c.IAM` · CLI: `vdr iam` · HTTP: `https://api.vdrtech.ai/v1/iam/`

| Operation | Request | Description |
|---|---|---|
| [`GetCallerIdentity`](#GetCallerIdentity) | `GET /v1/iam/whoami` | Who the credential is, with its roles. |
| [`ListSubscriptions`](#ListSubscriptions) | `GET /v1/iam/subscriptions` | The subscriptions the caller can see. |
| [`CreateSubscription`](#CreateSubscription) | `POST /v1/iam/subscriptions` | Make a subscription. |
| [`DeleteSubscription`](#DeleteSubscription) | `DELETE /v1/iam/subscriptions/{id}` | Delete an empty subscription. |
| [`ListUsers`](#ListUsers) | `GET /v1/iam/users` | The organisation's users. |
| [`InviteUser`](#InviteUser) | `POST /v1/iam/invitations` | Invite a person to the organisation by email. They become a user when they accept (7 days). Then give them roles with CreateGrant. |
| [`ListInvitations`](#ListInvitations) | `GET /v1/iam/invitations` | The invitations not yet accepted, withdrawn or expired. |
| [`RevokeInvitation`](#RevokeInvitation) | `DELETE /v1/iam/invitations/{id}` | Withdraw an invitation. |
| [`ListGroups`](#ListGroups) | `GET /v1/iam/groups` | The organisation's groups. |
| [`ListGrants`](#ListGrants) | `GET /v1/iam/grants` | The role grants. |
| [`CreateGrant`](#CreateGrant) | `POST /v1/iam/grants` | Give a user, group or token a role on the organisation or a subscription. |
| [`DeleteGrant`](#DeleteGrant) | `DELETE /v1/iam/grants/{id}` | Remove a grant. |
| [`ListTokens`](#ListTokens) | `GET /v1/iam/tokens` | The API tokens, with their access keys and roles. |
| [`CreateToken`](#CreateToken) | `POST /v1/iam/tokens` | Make a token with its first role and access key. The secrets are in this answer only. |
| [`GetToken`](#GetToken) | `GET /v1/iam/tokens/{id}` | One token, with its access keys and roles. |
| [`UpdateToken`](#UpdateToken) | `PATCH /v1/iam/tokens/{id}` | Rename a token or change its expiry (fields left out stay). |
| [`RevokeToken`](#RevokeToken) | `DELETE /v1/iam/tokens/{id}` | End a token, its access keys and its grants. |
| [`RefreshToken`](#RefreshToken) | `POST /v1/iam/tokens/{id}/refresh` | Give a token a new bearer secret (in this answer only). The old one stops working at once. |
| [`AddTokenRole`](#AddTokenRole) | `POST /v1/iam/tokens/{id}/roles` | Give a token a role on the organisation or a subscription. |
| [`RemoveTokenRole`](#RemoveTokenRole) | `DELETE /v1/iam/tokens/{id}/roles/{grant}` | Take a role back from a token. |
| [`ListTokenRules`](#ListTokenRules) | `GET /v1/iam/token-rules` | The sign-in rules of the API tokens: the networks and countries they may call from. |
| [`CreateTokenRule`](#CreateTokenRule) | `POST /v1/iam/token-rules` | Add a token sign-in rule. A call with a token must pass every enabled rule that applies to it. |
| [`GetTokenRule`](#GetTokenRule) | `GET /v1/iam/token-rules/{id}` | One token sign-in rule. |
| [`UpdateTokenRule`](#UpdateTokenRule) | `PATCH /v1/iam/token-rules/{id}` | Change a token sign-in rule (fields left out stay). |
| [`DeleteTokenRule`](#DeleteTokenRule) | `DELETE /v1/iam/token-rules/{id}` | Delete a token sign-in rule. |
| [`ListPersonRules`](#ListPersonRules) | `GET /v1/iam/person-rules` | The sign-in rules for chosen people and groups, on top of the organisation's rules. |
| [`CreatePersonRule`](#CreatePersonRule) | `POST /v1/iam/person-rules` | Add a sign-in rule for people. A person must pass every enabled rule that names them or one of their groups. |
| [`GetPersonRule`](#GetPersonRule) | `GET /v1/iam/person-rules/{id}` | One sign-in rule for people. |
| [`UpdatePersonRule`](#UpdatePersonRule) | `PATCH /v1/iam/person-rules/{id}` | Change a sign-in rule for people (fields left out stay). |
| [`DeletePersonRule`](#DeletePersonRule) | `DELETE /v1/iam/person-rules/{id}` | Delete a sign-in rule for people. |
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
  "subscription_roles": {
    "key": "value"
  }
}
```

Errors: see [errors and limits](api-errors.md).

<a id="ListSubscriptions"></a>

## ListSubscriptions

The subscriptions the caller can see.

### Request

```
GET https://api.vdrtech.ai/v1/iam/subscriptions
```

### Examples

```
# Command line
vdr iam list-subscriptions

// Go SDK
out, err := c.IAM.ListSubscriptions(ctx)
```

```
GET /v1/iam/subscriptions HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [SubscriptionList](#obj-SubscriptionList) object:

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

<a id="CreateSubscription"></a>

## CreateSubscription

Make a subscription.

### Request

```
POST https://api.vdrtech.ai/v1/iam/subscriptions
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `name` | body | string | yes | 2 to 40 characters. |
| `description` | body | string | no |  |

### Examples

```
# Command line
vdr iam create-subscription --name web-1

// Go SDK
out, err := c.IAM.CreateSubscription(ctx, &vdr.CreateSubscriptionInput{Name: "web-1"})
```

```
POST /v1/iam/subscriptions HTTP/1.1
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

`201 Created`, a [Subscription](#obj-Subscription) object:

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

<a id="DeleteSubscription"></a>

## DeleteSubscription

Delete an empty subscription.

### Request

```
DELETE https://api.vdrtech.ai/v1/iam/subscriptions/{id}
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The resource ID or the numeric ID. |

### Examples

```
# Command line
vdr iam delete-subscription --id prj-3f9a2c7d1e04

// Go SDK
err := c.IAM.DeleteSubscription(ctx, &vdr.IDInput{ID: "prj-3f9a2c7d1e04"})
```

```
DELETE /v1/iam/subscriptions/prj-3f9a2c7d1e04 HTTP/1.1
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

<a id="InviteUser"></a>

## InviteUser

Invite a person to the organisation by email. They become a user when they accept (7 days). Then give them roles with CreateGrant.

### Request

```
POST https://api.vdrtech.ai/v1/iam/invitations
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `email` | body | string | yes | The person's email address. It must not have a VDR Tech account yet. |
| `role` | body | string | no | admin, billing or member (default). |

### Examples

```
# Command line
vdr iam invite-user --email ana@example.com

// Go SDK
out, err := c.IAM.InviteUser(ctx, &vdr.InviteUserInput{Email: "ana@example.com"})
```

```
POST /v1/iam/invitations HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
Content-Type: application/json

{
  "email": "ana@example.com",
  "role": "operator"
}
```

### Answer

`200 OK`, an [Invitation](#obj-Invitation) object:

```
{
  "id": 7,
  "email": "ana@example.com",
  "role": "operator",
  "created_at": "2026-11-27T10:15:00Z",
  "expires_at": "2026-11-27T10:15:00Z"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="ListInvitations"></a>

## ListInvitations

The invitations not yet accepted, withdrawn or expired.

### Request

```
GET https://api.vdrtech.ai/v1/iam/invitations
```

### Examples

```
# Command line
vdr iam list-invitations

// Go SDK
out, err := c.IAM.ListInvitations(ctx)
```

```
GET /v1/iam/invitations HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, an [InvitationList](#obj-InvitationList) object:

```
{
  "items": [
    {
      "id": 7,
      "email": "ana@example.com",
      "role": "operator",
      "created_at": "2026-11-27T10:15:00Z",
      "expires_at": "2026-11-27T10:15:00Z"
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="RevokeInvitation"></a>

## RevokeInvitation

Withdraw an invitation.

### Request

```
DELETE https://api.vdrtech.ai/v1/iam/invitations/{id}
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | integer | yes |  |

### Examples

```
# Command line
vdr iam revoke-invitation --id prj-3f9a2c7d1e04

// Go SDK
err := c.IAM.RevokeInvitation(ctx, &vdr.NumIDInput{ID: 7})
```

```
DELETE /v1/iam/invitations/7 HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`204 No Content`, no body.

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
      "subscription_id": 1,
      "subscription": "example",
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

Give a user, group or token a role on the organisation or a subscription.

### Request

```
POST https://api.vdrtech.ai/v1/iam/grants
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `subscription_id` | body | integer | no | 0: the whole organisation. |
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
  "subscription_id": 1,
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

The API tokens, with their access keys and roles.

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
      ],
      "roles": [
        {
          "grant_id": null,
          "role": null,
          "subscription_id": null,
          "subscription_name": null
        }
      ]
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="CreateToken"></a>

## CreateToken

Make a token with its first role and access key. The secrets are in this answer only.

### Request

```
POST https://api.vdrtech.ai/v1/iam/tokens
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `name` | body | string | yes | 2 to 60 characters, unique in the organisation. |
| `days` | body | integer | no | Days until it expires, at most 730. 0: no expiry. |
| `role` | body | string | yes | Its first role: owner, admin, operator, viewer, billing or a custom role. |
| `subscription_id` | body | integer | no | Where the role applies. 0: the whole organisation. |

### Examples

```
# Command line
vdr iam create-token --name web-1 --role operator

// Go SDK
out, err := c.IAM.CreateToken(ctx, &vdr.CreateTokenInput{Name: "web-1", Role: "operator"})
```

```
POST /v1/iam/tokens HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
Content-Type: application/json

{
  "name": "web-1",
  "days": 1,
  "role": "operator",
  "subscription_id": 1
}
```

### Answer

`201 Created`, a [NewToken](#obj-NewToken) object:

```
{
  "token": {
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
        "access_key_id": "VDRKZ4NMEQ2QX7LJ3B5A",
        "created_at": "2026-11-27T10:15:00Z",
        "last_used_at": "2026-11-27T10:15:00Z"
      }
    ],
    "roles": [
      {
        "grant_id": 1,
        "role": "operator",
        "subscription_id": 1,
        "subscription_name": "example"
      }
    ]
  },
  "bearer_token": "example",
  "access_key_id": "VDRKZ4NMEQ2QX7LJ3B5A",
  "secret_access_key": "w5Lr0…(shown once)"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="GetToken"></a>

## GetToken

One token, with its access keys and roles.

### Request

```
GET https://api.vdrtech.ai/v1/iam/tokens/{id}
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The resource ID or the numeric ID. |

### Examples

```
# Command line
vdr iam get-token --id prj-3f9a2c7d1e04

// Go SDK
out, err := c.IAM.GetToken(ctx, &vdr.IDInput{ID: "prj-3f9a2c7d1e04"})
```

```
GET /v1/iam/tokens/prj-3f9a2c7d1e04 HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [Token](#obj-Token) object:

```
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
      "access_key_id": "VDRKZ4NMEQ2QX7LJ3B5A",
      "created_at": "2026-11-27T10:15:00Z",
      "last_used_at": "2026-11-27T10:15:00Z"
    }
  ],
  "roles": [
    {
      "grant_id": 1,
      "role": "operator",
      "subscription_id": 1,
      "subscription_name": "example"
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="UpdateToken"></a>

## UpdateToken

Rename a token or change its expiry (fields left out stay).

### Request

```
PATCH https://api.vdrtech.ai/v1/iam/tokens/{id}
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The token's ID. |
| `name` | body | string or null | no | Left out: keep. |
| `days` | body | integer or null | no | Left out: keep. 0: no expiry, else it expires that many days from now (at most 730). |

### Examples

```
# Command line
vdr iam update-token --id prj-3f9a2c7d1e04

// Go SDK
out, err := c.IAM.UpdateToken(ctx, &vdr.UpdateTokenInput{ID: "prj-3f9a2c7d1e04"})
```

```
PATCH /v1/iam/tokens/prj-3f9a2c7d1e04 HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
Content-Type: application/json

{
  "name": "web-1",
  "days": 1
}
```

### Answer

`200 OK`, a [Token](#obj-Token) object:

```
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
      "access_key_id": "VDRKZ4NMEQ2QX7LJ3B5A",
      "created_at": "2026-11-27T10:15:00Z",
      "last_used_at": "2026-11-27T10:15:00Z"
    }
  ],
  "roles": [
    {
      "grant_id": 1,
      "role": "operator",
      "subscription_id": 1,
      "subscription_name": "example"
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

<a id="RefreshToken"></a>

## RefreshToken

Give a token a new bearer secret (in this answer only). The old one stops working at once.

### Request

```
POST https://api.vdrtech.ai/v1/iam/tokens/{id}/refresh
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The resource ID or the numeric ID. |

### Examples

```
# Command line
vdr iam refresh-token --id prj-3f9a2c7d1e04

// Go SDK
out, err := c.IAM.RefreshToken(ctx, &vdr.IDInput{ID: "prj-3f9a2c7d1e04"})
```

```
POST /v1/iam/tokens/prj-3f9a2c7d1e04/refresh HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [RefreshedToken](#obj-RefreshedToken) object:

```
{
  "token": {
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
        "access_key_id": "VDRKZ4NMEQ2QX7LJ3B5A",
        "created_at": "2026-11-27T10:15:00Z",
        "last_used_at": "2026-11-27T10:15:00Z"
      }
    ],
    "roles": [
      {
        "grant_id": 1,
        "role": "operator",
        "subscription_id": 1,
        "subscription_name": "example"
      }
    ]
  },
  "bearer_token": "example"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="AddTokenRole"></a>

## AddTokenRole

Give a token a role on the organisation or a subscription.

### Request

```
POST https://api.vdrtech.ai/v1/iam/tokens/{id}/roles
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The token's ID. |
| `role` | body | string | yes | owner, admin, operator, viewer, billing or a custom role. |
| `subscription_id` | body | integer | no | 0: the whole organisation. |

### Examples

```
# Command line
vdr iam add-token-role --id prj-3f9a2c7d1e04 --role operator

// Go SDK
out, err := c.IAM.AddTokenRole(ctx, &vdr.TokenRoleInput{ID: "prj-3f9a2c7d1e04", Role: "operator"})
```

```
POST /v1/iam/tokens/prj-3f9a2c7d1e04/roles HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
Content-Type: application/json

{
  "role": "operator",
  "subscription_id": 1
}
```

### Answer

`200 OK`, a [Token](#obj-Token) object:

```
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
      "access_key_id": "VDRKZ4NMEQ2QX7LJ3B5A",
      "created_at": "2026-11-27T10:15:00Z",
      "last_used_at": "2026-11-27T10:15:00Z"
    }
  ],
  "roles": [
    {
      "grant_id": 1,
      "role": "operator",
      "subscription_id": 1,
      "subscription_name": "example"
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="RemoveTokenRole"></a>

## RemoveTokenRole

Take a role back from a token.

### Request

```
DELETE https://api.vdrtech.ai/v1/iam/tokens/{id}/roles/{grant}
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The token's ID. |
| `grant` | path | string | yes | The role's grant_id. |

### Examples

```
# Command line
vdr iam remove-token-role --id prj-3f9a2c7d1e04 --grant example

// Go SDK
out, err := c.IAM.RemoveTokenRole(ctx, &vdr.TokenRoleIDInput{ID: "prj-3f9a2c7d1e04", GrantID: "example"})
```

```
DELETE /v1/iam/tokens/prj-3f9a2c7d1e04/roles/example HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [Token](#obj-Token) object:

```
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
      "access_key_id": "VDRKZ4NMEQ2QX7LJ3B5A",
      "created_at": "2026-11-27T10:15:00Z",
      "last_used_at": "2026-11-27T10:15:00Z"
    }
  ],
  "roles": [
    {
      "grant_id": 1,
      "role": "operator",
      "subscription_id": 1,
      "subscription_name": "example"
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="ListTokenRules"></a>

## ListTokenRules

The sign-in rules of the API tokens: the networks and countries they may call from.

### Request

```
GET https://api.vdrtech.ai/v1/iam/token-rules
```

### Examples

```
# Command line
vdr iam list-token-rules

// Go SDK
out, err := c.IAM.ListTokenRules(ctx)
```

```
GET /v1/iam/token-rules HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [TokenRuleList](#obj-TokenRuleList) object:

```
{
  "items": [
    {
      "id": 7,
      "name": "web-1",
      "token_ids": [
        24,
        31
      ],
      "networks": [
        "203.0.113.0/24"
      ],
      "countries": [
        "203.0.113.0/24"
      ],
      "enabled": true,
      "updated_by": "example",
      "updated_at": "2026-11-27T10:15:00Z"
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="CreateTokenRule"></a>

## CreateTokenRule

Add a token sign-in rule. A call with a token must pass every enabled rule that applies to it.

### Request

```
POST https://api.vdrtech.ai/v1/iam/token-rules
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `name` | body | string | yes | 2 to 60 characters, unique in the organisation. |
| `token_ids` | body | array of integer | no | The tokens it applies to. Empty: every token. |
| `networks` | body | array of string | no | Allowed addresses or ranges (IPv4 or IPv6), at most 50. |
| `countries` | body | array of string | no | Allowed two-letter country codes, at most 100. |
| `enabled` | body | boolean or null | no | Left out: true. |

### Examples

```
# Command line
vdr iam create-token-rule --name web-1

// Go SDK
out, err := c.IAM.CreateTokenRule(ctx, &vdr.CreateTokenRuleInput{Name: "web-1"})
```

```
POST /v1/iam/token-rules HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
Content-Type: application/json

{
  "name": "web-1",
  "token_ids": [
    24,
    31
  ],
  "networks": [
    "203.0.113.0/24"
  ],
  "countries": [
    "203.0.113.0/24"
  ],
  "enabled": true
}
```

### Answer

`201 Created`, a [TokenRule](#obj-TokenRule) object:

```
{
  "id": 7,
  "name": "web-1",
  "token_ids": [
    24,
    31
  ],
  "networks": [
    "203.0.113.0/24"
  ],
  "countries": [
    "203.0.113.0/24"
  ],
  "enabled": true,
  "updated_by": "example",
  "updated_at": "2026-11-27T10:15:00Z"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="GetTokenRule"></a>

## GetTokenRule

One token sign-in rule.

### Request

```
GET https://api.vdrtech.ai/v1/iam/token-rules/{id}
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The resource ID or the numeric ID. |

### Examples

```
# Command line
vdr iam get-token-rule --id prj-3f9a2c7d1e04

// Go SDK
out, err := c.IAM.GetTokenRule(ctx, &vdr.IDInput{ID: "prj-3f9a2c7d1e04"})
```

```
GET /v1/iam/token-rules/prj-3f9a2c7d1e04 HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [TokenRule](#obj-TokenRule) object:

```
{
  "id": 7,
  "name": "web-1",
  "token_ids": [
    24,
    31
  ],
  "networks": [
    "203.0.113.0/24"
  ],
  "countries": [
    "203.0.113.0/24"
  ],
  "enabled": true,
  "updated_by": "example",
  "updated_at": "2026-11-27T10:15:00Z"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="UpdateTokenRule"></a>

## UpdateTokenRule

Change a token sign-in rule (fields left out stay).

### Request

```
PATCH https://api.vdrtech.ai/v1/iam/token-rules/{id}
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The rule's ID. |
| `name` | body | string or null | no | Left out: keep. |
| `token_ids` | body | array of integer or null | no | Left out: keep. Empty: every token. |
| `networks` | body | array of string or null | no | Left out: keep. |
| `countries` | body | array of string or null | no | Left out: keep. |
| `enabled` | body | boolean or null | no | Left out: keep. |

### Examples

```
# Command line
vdr iam update-token-rule --id prj-3f9a2c7d1e04

// Go SDK
out, err := c.IAM.UpdateTokenRule(ctx, &vdr.UpdateTokenRuleInput{ID: "prj-3f9a2c7d1e04"})
```

```
PATCH /v1/iam/token-rules/prj-3f9a2c7d1e04 HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
Content-Type: application/json

{
  "name": "web-1",
  "token_ids": [
    24,
    31
  ],
  "networks": [
    "203.0.113.0/24"
  ],
  "countries": [
    "203.0.113.0/24"
  ],
  "enabled": true
}
```

### Answer

`200 OK`, a [TokenRule](#obj-TokenRule) object:

```
{
  "id": 7,
  "name": "web-1",
  "token_ids": [
    24,
    31
  ],
  "networks": [
    "203.0.113.0/24"
  ],
  "countries": [
    "203.0.113.0/24"
  ],
  "enabled": true,
  "updated_by": "example",
  "updated_at": "2026-11-27T10:15:00Z"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="DeleteTokenRule"></a>

## DeleteTokenRule

Delete a token sign-in rule.

### Request

```
DELETE https://api.vdrtech.ai/v1/iam/token-rules/{id}
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The resource ID or the numeric ID. |

### Examples

```
# Command line
vdr iam delete-token-rule --id prj-3f9a2c7d1e04

// Go SDK
err := c.IAM.DeleteTokenRule(ctx, &vdr.IDInput{ID: "prj-3f9a2c7d1e04"})
```

```
DELETE /v1/iam/token-rules/prj-3f9a2c7d1e04 HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`204 No Content`, no body.

Errors: see [errors and limits](api-errors.md).

<a id="ListPersonRules"></a>

## ListPersonRules

The sign-in rules for chosen people and groups, on top of the organisation's rules.

### Request

```
GET https://api.vdrtech.ai/v1/iam/person-rules
```

### Examples

```
# Command line
vdr iam list-person-rules

// Go SDK
out, err := c.IAM.ListPersonRules(ctx)
```

```
GET /v1/iam/person-rules HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [PersonRuleList](#obj-PersonRuleList) object:

```
{
  "items": [
    {
      "id": 7,
      "name": "web-1",
      "user_ids": [
        24,
        31
      ],
      "group_ids": [
        24,
        31
      ],
      "require_mfa": true,
      "session_hours": 1,
      "networks": [
        "203.0.113.0/24"
      ],
      "countries": [
        "203.0.113.0/24"
      ],
      "enabled": true,
      "updated_by": "example",
      "updated_at": "2026-11-27T10:15:00Z"
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="CreatePersonRule"></a>

## CreatePersonRule

Add a sign-in rule for people. A person must pass every enabled rule that names them or one of their groups.

### Request

```
POST https://api.vdrtech.ai/v1/iam/person-rules
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `name` | body | string | yes | 2 to 60 characters, unique in the organisation. |
| `user_ids` | body | array of integer | no | The people it applies to (at most 200). |
| `group_ids` | body | array of integer | no | The groups it applies to (at most 50). Give a person or a group. |
| `require_mfa` | body | boolean | no | Require two-step sign-in. |
| `session_hours` | body | integer | no | The longest sign-in in hours, 1 to 720. 0: no limit of its own. |
| `networks` | body | array of string | no | Allowed addresses or ranges (IPv4 or IPv6), at most 50. |
| `countries` | body | array of string | no | Allowed two-letter country codes, at most 100. |
| `enabled` | body | boolean or null | no | Left out: true. |

### Examples

```
# Command line
vdr iam create-person-rule --name web-1

// Go SDK
out, err := c.IAM.CreatePersonRule(ctx, &vdr.CreatePersonRuleInput{Name: "web-1"})
```

```
POST /v1/iam/person-rules HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
Content-Type: application/json

{
  "name": "web-1",
  "user_ids": [
    24,
    31
  ],
  "group_ids": [
    24,
    31
  ],
  "require_mfa": true,
  "session_hours": 1,
  "networks": [
    "203.0.113.0/24"
  ],
  "countries": [
    "203.0.113.0/24"
  ],
  "enabled": true
}
```

### Answer

`201 Created`, a [PersonRule](#obj-PersonRule) object:

```
{
  "id": 7,
  "name": "web-1",
  "user_ids": [
    24,
    31
  ],
  "group_ids": [
    24,
    31
  ],
  "require_mfa": true,
  "session_hours": 1,
  "networks": [
    "203.0.113.0/24"
  ],
  "countries": [
    "203.0.113.0/24"
  ],
  "enabled": true,
  "updated_by": "example",
  "updated_at": "2026-11-27T10:15:00Z"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="GetPersonRule"></a>

## GetPersonRule

One sign-in rule for people.

### Request

```
GET https://api.vdrtech.ai/v1/iam/person-rules/{id}
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The resource ID or the numeric ID. |

### Examples

```
# Command line
vdr iam get-person-rule --id prj-3f9a2c7d1e04

// Go SDK
out, err := c.IAM.GetPersonRule(ctx, &vdr.IDInput{ID: "prj-3f9a2c7d1e04"})
```

```
GET /v1/iam/person-rules/prj-3f9a2c7d1e04 HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [PersonRule](#obj-PersonRule) object:

```
{
  "id": 7,
  "name": "web-1",
  "user_ids": [
    24,
    31
  ],
  "group_ids": [
    24,
    31
  ],
  "require_mfa": true,
  "session_hours": 1,
  "networks": [
    "203.0.113.0/24"
  ],
  "countries": [
    "203.0.113.0/24"
  ],
  "enabled": true,
  "updated_by": "example",
  "updated_at": "2026-11-27T10:15:00Z"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="UpdatePersonRule"></a>

## UpdatePersonRule

Change a sign-in rule for people (fields left out stay).

### Request

```
PATCH https://api.vdrtech.ai/v1/iam/person-rules/{id}
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The rule's ID. |
| `name` | body | string or null | no | Left out: keep. |
| `user_ids` | body | array of integer or null | no | Left out: keep. |
| `group_ids` | body | array of integer or null | no | Left out: keep. |
| `require_mfa` | body | boolean or null | no | Left out: keep. |
| `session_hours` | body | integer or null | no | Left out: keep. |
| `networks` | body | array of string or null | no | Left out: keep. |
| `countries` | body | array of string or null | no | Left out: keep. |
| `enabled` | body | boolean or null | no | Left out: keep. |

### Examples

```
# Command line
vdr iam update-person-rule --id prj-3f9a2c7d1e04

// Go SDK
out, err := c.IAM.UpdatePersonRule(ctx, &vdr.UpdatePersonRuleInput{ID: "prj-3f9a2c7d1e04"})
```

```
PATCH /v1/iam/person-rules/prj-3f9a2c7d1e04 HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
Content-Type: application/json

{
  "name": "web-1",
  "user_ids": [
    24,
    31
  ],
  "group_ids": [
    24,
    31
  ],
  "require_mfa": true,
  "session_hours": 1,
  "networks": [
    "203.0.113.0/24"
  ],
  "countries": [
    "203.0.113.0/24"
  ],
  "enabled": true
}
```

### Answer

`200 OK`, a [PersonRule](#obj-PersonRule) object:

```
{
  "id": 7,
  "name": "web-1",
  "user_ids": [
    24,
    31
  ],
  "group_ids": [
    24,
    31
  ],
  "require_mfa": true,
  "session_hours": 1,
  "networks": [
    "203.0.113.0/24"
  ],
  "countries": [
    "203.0.113.0/24"
  ],
  "enabled": true,
  "updated_by": "example",
  "updated_at": "2026-11-27T10:15:00Z"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="DeletePersonRule"></a>

## DeletePersonRule

Delete a sign-in rule for people.

### Request

```
DELETE https://api.vdrtech.ai/v1/iam/person-rules/{id}
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The resource ID or the numeric ID. |

### Examples

```
# Command line
vdr iam delete-person-rule --id prj-3f9a2c7d1e04

// Go SDK
err := c.IAM.DeletePersonRule(ctx, &vdr.IDInput{ID: "prj-3f9a2c7d1e04"})
```

```
DELETE /v1/iam/person-rules/prj-3f9a2c7d1e04 HTTP/1.1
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
| `subscription_roles` | object of string | Role on each subscription, by subscription ID. |

<a id="obj-SubscriptionList"></a>

### SubscriptionList

| Field | Type | Description |
|---|---|---|
| `items` | array of [Subscription](#obj-Subscription) |  |

<a id="obj-Subscription"></a>

### Subscription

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

<a id="obj-Invitation"></a>

### Invitation

| Field | Type | Description |
|---|---|---|
| `id` | integer |  |
| `email` | string |  |
| `role` | string | admin, billing or member |
| `created_at` | time |  |
| `expires_at` | time |  |

<a id="obj-InvitationList"></a>

### InvitationList

| Field | Type | Description |
|---|---|---|
| `items` | array of [Invitation](#obj-Invitation) |  |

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

<a id="obj-NewToken"></a>

### NewToken

| Field | Type | Description |
|---|---|---|
| `token` | [Token](#obj-Token) |  |
| `bearer_token` | string | Shown only in this answer. |
| `access_key_id` | string |  |
| `secret_access_key` | string | Shown only in this answer. |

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
| `roles` | array of [TokenRole](#obj-TokenRole) |  |

<a id="obj-RefreshedToken"></a>

### RefreshedToken

| Field | Type | Description |
|---|---|---|
| `token` | [Token](#obj-Token) |  |
| `bearer_token` | string | Shown only in this answer. |

<a id="obj-TokenRuleList"></a>

### TokenRuleList

| Field | Type | Description |
|---|---|---|
| `items` | array of [TokenRule](#obj-TokenRule) |  |

<a id="obj-TokenRule"></a>

### TokenRule

| Field | Type | Description |
|---|---|---|
| `id` | integer |  |
| `name` | string |  |
| `token_ids` | array of integer | Empty: every token, also the ones made later. |
| `networks` | array of string | Allowed addresses or ranges. Empty: any network. |
| `countries` | array of string | Allowed two-letter country codes. Empty: any country. |
| `enabled` | boolean |  |
| `updated_by` | string |  |
| `updated_at` | time |  |

<a id="obj-PersonRuleList"></a>

### PersonRuleList

| Field | Type | Description |
|---|---|---|
| `items` | array of [PersonRule](#obj-PersonRule) |  |

<a id="obj-PersonRule"></a>

### PersonRule

| Field | Type | Description |
|---|---|---|
| `id` | integer |  |
| `name` | string |  |
| `user_ids` | array of integer | The people it applies to. |
| `group_ids` | array of integer | The groups it applies to: every member. |
| `require_mfa` | boolean | These people must use two-step sign-in. |
| `session_hours` | integer | The longest sign-in in hours. 0: no limit of its own. |
| `networks` | array of string | Allowed addresses or ranges. Empty: any network. |
| `countries` | array of string | Allowed two-letter country codes. Empty: any country. |
| `enabled` | boolean |  |
| `updated_by` | string |  |
| `updated_at` | time |  |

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
| `subscription_id` | integer or null | null: the whole organisation. |
| `subscription` | string |  |
| `subject_type` | string | user, group or token. |
| `subject_id` | integer |  |
| `subject` | string |  |
| `role` | string |  |

<a id="obj-AccessKey"></a>

### AccessKey

| Field | Type | Description |
|---|---|---|
| `access_key_id` | string |  |
| `created_at` | time |  |
| `last_used_at` | time or null |  |

<a id="obj-TokenRole"></a>

### TokenRole

| Field | Type | Description |
|---|---|---|
| `grant_id` | integer |  |
| `role` | string |  |
| `subscription_id` | integer or null | null: the whole organisation. |
| `subscription_name` | string |  |

---

Generated from the API model of the VDR Tech platform. The same pages are at https://vdrtech.ai/docs/api-iam/.
