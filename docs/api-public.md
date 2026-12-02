# Public Access API

The operations of this service, with their parameters, examples and answers. Read the [authentication guide](api-authentication.md) first.

<a id="operations"></a>

## Operations

Publish servers on your private network to the internet under your own names. SDK: `c.Public` · CLI: `vdr public` · HTTP: `https://api.vdrtech.ai/v1/public/`

| Operation | Request | Description |
|---|---|---|
| [`ListPublicNames`](#ListPublicNames) | `GET /v1/public/names` | The published names. |
| [`GetPublicName`](#GetPublicName) | `GET /v1/public/names/{id}` | One published name. |
| [`CreatePublicName`](#CreatePublicName) | `POST /v1/public/names` | Publish a name with its first server. It goes live when its A record points to the public IP. |
| [`UpdatePublicName`](#UpdatePublicName) | `PATCH /v1/public/names/{id}` | Change a name's settings (fields left out stay). |
| [`DeletePublicName`](#DeletePublicName) | `DELETE /v1/public/names/{id}` | Stop publishing a name. |
| [`AddPublicBackend`](#AddPublicBackend) | `POST /v1/public/names/{id}/backends` | Add a server behind a name. |
| [`SetPublicGate`](#SetPublicGate) | `PUT /v1/public/names/{id}/gate` | Change a name's sign-in gate (fields left out stay). |
| [`ListPublicAccessRequests`](#ListPublicAccessRequests) | `GET /v1/public/names/{id}/requests` | Requests for time-limited access to a gated name: every pending or live one, and the last 30 days. |
| [`ApprovePublicAccessRequest`](#ApprovePublicAccessRequest) | `POST /v1/public/names/{id}/requests/{request}/approve` | Approve a pending request. Access starts now, for the hours asked. |
| [`DenyPublicAccessRequest`](#DenyPublicAccessRequest) | `POST /v1/public/names/{id}/requests/{request}/deny` | Deny a pending request. |
| [`RevokePublicAccessRequest`](#RevokePublicAccessRequest) | `POST /v1/public/names/{id}/requests/{request}/revoke` | End an approved request now. The person's token ends within 15 minutes. |
| [`RemovePublicBackend`](#RemovePublicBackend) | `DELETE /v1/public/names/{id}/backends/{backend}` | Remove a server. |

<a id="ListPublicNames"></a>

## ListPublicNames

The published names.

### Request

```
GET https://api.vdrtech.ai/v1/public/names
```

### Examples

```
# Command line
vdr public list-public-names

// Go SDK
out, err := c.Public.ListPublicNames(ctx)
```

```
GET /v1/public/names HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [PublicNameList](#obj-PublicNameList) object:

```
{
  "items": [
    {
      "id": "pub-3f9a2c7d1e04",
      "host": "www.example.com",
      "region": "fr1",
      "subscription_id": 1,
      "public_ip": "203.0.113.10",
      "mode": "terminate",
      "status": "running",
      "error": "",
      "cert_state": "ready",
      "cert_not_after": "2026-11-27T10:15:00Z",
      "behind_cdn": true,
      "https_redirect": true,
      "hsts": true,
      "www_redirect": true,
      "allow": [
        "203.0.113.0/24"
      ],
      "deny": [
        "203.0.113.0/24"
      ],
      "rate_limit": 100,
      "balance": "roundrobin",
      "backends": [
        {
          "id": null,
          "path": null,
          "address": null,
          "port": null,
          "tls": null,
          "weight": null,
          "health_path": null
        }
      ],
      "gate": {
        "enabled": true,
        "user_ids": [
          24,
          31
        ],
        "group_ids": [
          24,
          31
        ],
        "requests": true,
        "max_hours": 1
      },
      "created_at": "2026-11-27T10:15:00Z"
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="GetPublicName"></a>

## GetPublicName

One published name.

### Request

```
GET https://api.vdrtech.ai/v1/public/names/{id}
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The resource ID or the numeric ID. |

### Examples

```
# Command line
vdr public get-public-name --id pub-3f9a2c7d1e04

// Go SDK
out, err := c.Public.GetPublicName(ctx, &vdr.IDInput{ID: "pub-3f9a2c7d1e04"})
```

```
GET /v1/public/names/pub-3f9a2c7d1e04 HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [PublicName](#obj-PublicName) object:

```
{
  "id": "pub-3f9a2c7d1e04",
  "host": "www.example.com",
  "region": "fr1",
  "subscription_id": 1,
  "public_ip": "203.0.113.10",
  "mode": "terminate",
  "status": "running",
  "error": "",
  "cert_state": "ready",
  "cert_not_after": "2026-11-27T10:15:00Z",
  "behind_cdn": true,
  "https_redirect": true,
  "hsts": true,
  "www_redirect": true,
  "allow": [
    "203.0.113.0/24"
  ],
  "deny": [
    "203.0.113.0/24"
  ],
  "rate_limit": 100,
  "balance": "roundrobin",
  "backends": [
    {
      "id": 7,
      "path": "/",
      "address": "10.145.0.10",
      "port": 443,
      "tls": true,
      "weight": 100,
      "health_path": "/healthz"
    }
  ],
  "gate": {
    "enabled": true,
    "user_ids": [
      24,
      31
    ],
    "group_ids": [
      24,
      31
    ],
    "requests": true,
    "max_hours": 1
  },
  "created_at": "2026-11-27T10:15:00Z"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="CreatePublicName"></a>

## CreatePublicName

Publish a name with its first server. It goes live when its A record points to the public IP.

### Request

```
POST https://api.vdrtech.ai/v1/public/names
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `host` | body | string | yes | www.example.com |
| `region` | body | string | yes |  |
| `mode` | body | string | no | terminate (default) or passthrough. |
| `behind_cdn` | body | boolean | no | The name is behind the CDN. |
| `subscription_id` | body | integer | no |  |
| `address` | body | string | yes | The first server's private address. |
| `port` | body | integer | yes |  |
| `tls` | body | boolean | no |  |

### Examples

```
# Command line
vdr public create-public-name --host www.example.com --region fr1 --address 10.145.0.10 --port 443

// Go SDK
out, err := c.Public.CreatePublicName(ctx, &vdr.CreatePublicNameInput{Host: "www.example.com", Region: "fr1", Address: "10.145.0.10", Port: 443})
```

```
POST /v1/public/names HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
Content-Type: application/json

{
  "host": "www.example.com",
  "region": "fr1",
  "mode": "terminate",
  "behind_cdn": true,
  "subscription_id": 1,
  "address": "10.145.0.10",
  "port": 443,
  "tls": true
}
```

### Answer

`201 Created`, a [PublicName](#obj-PublicName) object:

```
{
  "id": "pub-3f9a2c7d1e04",
  "host": "www.example.com",
  "region": "fr1",
  "subscription_id": 1,
  "public_ip": "203.0.113.10",
  "mode": "terminate",
  "status": "running",
  "error": "",
  "cert_state": "ready",
  "cert_not_after": "2026-11-27T10:15:00Z",
  "behind_cdn": true,
  "https_redirect": true,
  "hsts": true,
  "www_redirect": true,
  "allow": [
    "203.0.113.0/24"
  ],
  "deny": [
    "203.0.113.0/24"
  ],
  "rate_limit": 100,
  "balance": "roundrobin",
  "backends": [
    {
      "id": 7,
      "path": "/",
      "address": "10.145.0.10",
      "port": 443,
      "tls": true,
      "weight": 100,
      "health_path": "/healthz"
    }
  ],
  "gate": {
    "enabled": true,
    "user_ids": [
      24,
      31
    ],
    "group_ids": [
      24,
      31
    ],
    "requests": true,
    "max_hours": 1
  },
  "created_at": "2026-11-27T10:15:00Z"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="UpdatePublicName"></a>

## UpdatePublicName

Change a name's settings (fields left out stay).

### Request

```
PATCH https://api.vdrtech.ai/v1/public/names/{id}
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes |  |
| `mode` | body | string or null | no |  |
| `behind_cdn` | body | boolean or null | no |  |
| `https_redirect` | body | boolean or null | no |  |
| `hsts` | body | boolean or null | no |  |
| `www_redirect` | body | boolean or null | no |  |
| `allow` | body | array of string or null | no |  |
| `deny` | body | array of string or null | no |  |
| `rate_limit` | body | integer or null | no |  |
| `balance` | body | string or null | no |  |

### Examples

```
# Command line
vdr public update-public-name --id pub-3f9a2c7d1e04

// Go SDK
out, err := c.Public.UpdatePublicName(ctx, &vdr.UpdatePublicNameInput{ID: "pub-3f9a2c7d1e04"})
```

```
PATCH /v1/public/names/pub-3f9a2c7d1e04 HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
Content-Type: application/json

{
  "mode": "terminate",
  "behind_cdn": true,
  "https_redirect": true,
  "hsts": true,
  "www_redirect": true,
  "allow": [
    "203.0.113.0/24"
  ],
  "deny": [
    "203.0.113.0/24"
  ],
  "rate_limit": 100,
  "balance": "roundrobin"
}
```

### Answer

`200 OK`, a [PublicName](#obj-PublicName) object:

```
{
  "id": "pub-3f9a2c7d1e04",
  "host": "www.example.com",
  "region": "fr1",
  "subscription_id": 1,
  "public_ip": "203.0.113.10",
  "mode": "terminate",
  "status": "running",
  "error": "",
  "cert_state": "ready",
  "cert_not_after": "2026-11-27T10:15:00Z",
  "behind_cdn": true,
  "https_redirect": true,
  "hsts": true,
  "www_redirect": true,
  "allow": [
    "203.0.113.0/24"
  ],
  "deny": [
    "203.0.113.0/24"
  ],
  "rate_limit": 100,
  "balance": "roundrobin",
  "backends": [
    {
      "id": 7,
      "path": "/",
      "address": "10.145.0.10",
      "port": 443,
      "tls": true,
      "weight": 100,
      "health_path": "/healthz"
    }
  ],
  "gate": {
    "enabled": true,
    "user_ids": [
      24,
      31
    ],
    "group_ids": [
      24,
      31
    ],
    "requests": true,
    "max_hours": 1
  },
  "created_at": "2026-11-27T10:15:00Z"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="DeletePublicName"></a>

## DeletePublicName

Stop publishing a name.

### Request

```
DELETE https://api.vdrtech.ai/v1/public/names/{id}
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The resource ID or the numeric ID. |

### Examples

```
# Command line
vdr public delete-public-name --id pub-3f9a2c7d1e04

// Go SDK
err := c.Public.DeletePublicName(ctx, &vdr.IDInput{ID: "pub-3f9a2c7d1e04"})
```

```
DELETE /v1/public/names/pub-3f9a2c7d1e04 HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`204 No Content`, no body.

Errors: see [errors and limits](api-errors.md).

<a id="AddPublicBackend"></a>

## AddPublicBackend

Add a server behind a name.

### Request

```
POST https://api.vdrtech.ai/v1/public/names/{id}/backends
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes |  |
| `path` | body | string | no | Default /. |
| `address` | body | string | yes |  |
| `port` | body | integer | yes |  |
| `tls` | body | boolean | no |  |
| `health_path` | body | string | no |  |

### Examples

```
# Command line
vdr public add-public-backend --id pub-3f9a2c7d1e04 --address 10.145.0.10 --port 443

// Go SDK
out, err := c.Public.AddPublicBackend(ctx, &vdr.AddPublicBackendInput{ID: "pub-3f9a2c7d1e04", Address: "10.145.0.10", Port: 443})
```

```
POST /v1/public/names/pub-3f9a2c7d1e04/backends HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
Content-Type: application/json

{
  "path": "/",
  "address": "10.145.0.10",
  "port": 443,
  "tls": true,
  "health_path": "/healthz"
}
```

### Answer

`200 OK`, a [PublicName](#obj-PublicName) object:

```
{
  "id": "pub-3f9a2c7d1e04",
  "host": "www.example.com",
  "region": "fr1",
  "subscription_id": 1,
  "public_ip": "203.0.113.10",
  "mode": "terminate",
  "status": "running",
  "error": "",
  "cert_state": "ready",
  "cert_not_after": "2026-11-27T10:15:00Z",
  "behind_cdn": true,
  "https_redirect": true,
  "hsts": true,
  "www_redirect": true,
  "allow": [
    "203.0.113.0/24"
  ],
  "deny": [
    "203.0.113.0/24"
  ],
  "rate_limit": 100,
  "balance": "roundrobin",
  "backends": [
    {
      "id": 7,
      "path": "/",
      "address": "10.145.0.10",
      "port": 443,
      "tls": true,
      "weight": 100,
      "health_path": "/healthz"
    }
  ],
  "gate": {
    "enabled": true,
    "user_ids": [
      24,
      31
    ],
    "group_ids": [
      24,
      31
    ],
    "requests": true,
    "max_hours": 1
  },
  "created_at": "2026-11-27T10:15:00Z"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="SetPublicGate"></a>

## SetPublicGate

Change a name's sign-in gate (fields left out stay).

### Request

```
PUT https://api.vdrtech.ai/v1/public/names/{id}/gate
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes |  |
| `enabled` | body | boolean or null | no | Left out: keep. |
| `user_ids` | body | array of integer or null | no | Left out: keep. |
| `group_ids` | body | array of integer or null | no | Left out: keep. |
| `requests` | body | boolean or null | no | Left out: keep. |
| `max_hours` | body | integer or null | no | Left out: keep. |

### Examples

```
# Command line
vdr public set-public-gate --id pub-3f9a2c7d1e04

// Go SDK
out, err := c.Public.SetPublicGate(ctx, &vdr.SetPublicGateInput{ID: "pub-3f9a2c7d1e04"})
```

```
PUT /v1/public/names/pub-3f9a2c7d1e04/gate HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
Content-Type: application/json

{
  "enabled": true,
  "user_ids": [
    24,
    31
  ],
  "group_ids": [
    24,
    31
  ],
  "requests": true,
  "max_hours": 1
}
```

### Answer

`200 OK`, a [PublicName](#obj-PublicName) object:

```
{
  "id": "pub-3f9a2c7d1e04",
  "host": "www.example.com",
  "region": "fr1",
  "subscription_id": 1,
  "public_ip": "203.0.113.10",
  "mode": "terminate",
  "status": "running",
  "error": "",
  "cert_state": "ready",
  "cert_not_after": "2026-11-27T10:15:00Z",
  "behind_cdn": true,
  "https_redirect": true,
  "hsts": true,
  "www_redirect": true,
  "allow": [
    "203.0.113.0/24"
  ],
  "deny": [
    "203.0.113.0/24"
  ],
  "rate_limit": 100,
  "balance": "roundrobin",
  "backends": [
    {
      "id": 7,
      "path": "/",
      "address": "10.145.0.10",
      "port": 443,
      "tls": true,
      "weight": 100,
      "health_path": "/healthz"
    }
  ],
  "gate": {
    "enabled": true,
    "user_ids": [
      24,
      31
    ],
    "group_ids": [
      24,
      31
    ],
    "requests": true,
    "max_hours": 1
  },
  "created_at": "2026-11-27T10:15:00Z"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="ListPublicAccessRequests"></a>

## ListPublicAccessRequests

Requests for time-limited access to a gated name: every pending or live one, and the last 30 days.

### Request

```
GET https://api.vdrtech.ai/v1/public/names/{id}/requests
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The resource ID or the numeric ID. |

### Examples

```
# Command line
vdr public list-public-access-requests --id pub-3f9a2c7d1e04

// Go SDK
out, err := c.Public.ListPublicAccessRequests(ctx, &vdr.IDInput{ID: "pub-3f9a2c7d1e04"})
```

```
GET /v1/public/names/pub-3f9a2c7d1e04/requests HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [PublicAccessRequestList](#obj-PublicAccessRequestList) object:

```
{
  "items": [
    {
      "id": 7,
      "user_id": 1,
      "email": "ana@example.com",
      "reason": "example",
      "hours": 1,
      "status": "running",
      "live": true,
      "ends_at": "2026-11-27T10:15:00Z",
      "decided_by": "example",
      "created_at": "2026-11-27T10:15:00Z"
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="ApprovePublicAccessRequest"></a>

## ApprovePublicAccessRequest

Approve a pending request. Access starts now, for the hours asked.

### Request

```
POST https://api.vdrtech.ai/v1/public/names/{id}/requests/{request}/approve
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes |  |
| `request` | path | integer | yes |  |

### Examples

```
# Command line
vdr public approve-public-access-request --id pub-3f9a2c7d1e04 --request 1

// Go SDK
out, err := c.Public.ApprovePublicAccessRequest(ctx, &vdr.PublicAccessRequestInput{ID: "pub-3f9a2c7d1e04", RequestID: 1})
```

```
POST /v1/public/names/pub-3f9a2c7d1e04/requests/1/approve HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [PublicAccessRequest](#obj-PublicAccessRequest) object:

```
{
  "id": 7,
  "user_id": 1,
  "email": "ana@example.com",
  "reason": "example",
  "hours": 1,
  "status": "running",
  "live": true,
  "ends_at": "2026-11-27T10:15:00Z",
  "decided_by": "example",
  "created_at": "2026-11-27T10:15:00Z"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="DenyPublicAccessRequest"></a>

## DenyPublicAccessRequest

Deny a pending request.

### Request

```
POST https://api.vdrtech.ai/v1/public/names/{id}/requests/{request}/deny
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes |  |
| `request` | path | integer | yes |  |

### Examples

```
# Command line
vdr public deny-public-access-request --id pub-3f9a2c7d1e04 --request 1

// Go SDK
out, err := c.Public.DenyPublicAccessRequest(ctx, &vdr.PublicAccessRequestInput{ID: "pub-3f9a2c7d1e04", RequestID: 1})
```

```
POST /v1/public/names/pub-3f9a2c7d1e04/requests/1/deny HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [PublicAccessRequest](#obj-PublicAccessRequest) object:

```
{
  "id": 7,
  "user_id": 1,
  "email": "ana@example.com",
  "reason": "example",
  "hours": 1,
  "status": "running",
  "live": true,
  "ends_at": "2026-11-27T10:15:00Z",
  "decided_by": "example",
  "created_at": "2026-11-27T10:15:00Z"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="RevokePublicAccessRequest"></a>

## RevokePublicAccessRequest

End an approved request now. The person's token ends within 15 minutes.

### Request

```
POST https://api.vdrtech.ai/v1/public/names/{id}/requests/{request}/revoke
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes |  |
| `request` | path | integer | yes |  |

### Examples

```
# Command line
vdr public revoke-public-access-request --id pub-3f9a2c7d1e04 --request 1

// Go SDK
out, err := c.Public.RevokePublicAccessRequest(ctx, &vdr.PublicAccessRequestInput{ID: "pub-3f9a2c7d1e04", RequestID: 1})
```

```
POST /v1/public/names/pub-3f9a2c7d1e04/requests/1/revoke HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [PublicAccessRequest](#obj-PublicAccessRequest) object:

```
{
  "id": 7,
  "user_id": 1,
  "email": "ana@example.com",
  "reason": "example",
  "hours": 1,
  "status": "running",
  "live": true,
  "ends_at": "2026-11-27T10:15:00Z",
  "decided_by": "example",
  "created_at": "2026-11-27T10:15:00Z"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="RemovePublicBackend"></a>

## RemovePublicBackend

Remove a server.

### Request

```
DELETE https://api.vdrtech.ai/v1/public/names/{id}/backends/{backend}
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes |  |
| `backend` | path | integer | yes |  |

### Examples

```
# Command line
vdr public remove-public-backend --id pub-3f9a2c7d1e04 --backend 2

// Go SDK
err := c.Public.RemovePublicBackend(ctx, &vdr.PublicBackendInput{ID: "pub-3f9a2c7d1e04", BackendID: 2})
```

```
DELETE /v1/public/names/pub-3f9a2c7d1e04/backends/2 HTTP/1.1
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

<a id="obj-PublicNameList"></a>

### PublicNameList

| Field | Type | Description |
|---|---|---|
| `items` | array of [PublicName](#obj-PublicName) |  |

<a id="obj-PublicName"></a>

### PublicName

| Field | Type | Description |
|---|---|---|
| `id` | string | pub-… |
| `host` | string |  |
| `region` | string |  |
| `subscription_id` | integer or null |  |
| `public_ip` | string | Point the name's A record here. |
| `mode` | string | terminate or passthrough. |
| `status` | string | dns, live, error. |
| `error` | string |  |
| `cert_state` | string | none, issuing, ready, failed. |
| `cert_not_after` | time or null |  |
| `behind_cdn` | boolean | Only the CDN's address ranges may connect; the visitor's address comes from the CDN's header. |
| `https_redirect` | boolean |  |
| `hsts` | boolean |  |
| `www_redirect` | boolean |  |
| `allow` | array of string |  |
| `deny` | array of string |  |
| `rate_limit` | integer | Requests in 10 s for each visitor address; 0: none. |
| `balance` | string | roundrobin or leastconn. |
| `backends` | array of [PublicBackend](#obj-PublicBackend) |  |
| `gate` | [PublicGate](#obj-PublicGate) or null | The sign-in gate (names that end TLS here). |
| `created_at` | time |  |

<a id="obj-PublicAccessRequestList"></a>

### PublicAccessRequestList

| Field | Type | Description |
|---|---|---|
| `items` | array of [PublicAccessRequest](#obj-PublicAccessRequest) |  |

<a id="obj-PublicAccessRequest"></a>

### PublicAccessRequest

| Field | Type | Description |
|---|---|---|
| `id` | integer |  |
| `user_id` | integer |  |
| `email` | string |  |
| `reason` | string |  |
| `hours` | integer |  |
| `status` | string | pending, approved, denied or revoked. |
| `live` | boolean | Approved and not ended. |
| `ends_at` | time or null |  |
| `decided_by` | string |  |
| `created_at` | time |  |

<a id="obj-PublicBackend"></a>

### PublicBackend

| Field | Type | Description |
|---|---|---|
| `id` | integer |  |
| `path` | string | / or a path prefix. |
| `address` | string | A private address in a cloud subnet. |
| `port` | integer |  |
| `tls` | boolean | The server speaks HTTPS. |
| `weight` | integer |  |
| `health_path` | string |  |

<a id="obj-PublicGate"></a>

### PublicGate

| Field | Type | Description |
|---|---|---|
| `enabled` | boolean | Visitors sign in before they reach the name. The app gets the person's address in X-VDR-User. |
| `user_ids` | array of integer | People who always get through. |
| `group_ids` | array of integer | Groups whose members always get through. |
| `requests` | boolean | Other people of the organisation may ask for time-limited access. |
| `max_hours` | integer | The longest access a request may give, 1 to 720 hours. |

---

Generated from the API model of the VDR Tech platform. The same pages are at https://vdrtech.ai/docs/api-public/.
