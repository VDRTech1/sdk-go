# Zero Trust Access API

The operations of this service, with their parameters, examples and answers. Read the [authentication guide](api-authentication.md) first.

<a id="operations"></a>

## Operations

Sites, reachable resources, access grants and subnets. SDK: `c.Access` · CLI: `vdr access` · HTTP: `https://api.vdrtech.ai/v1/access/`

| Operation | Request | Description |
|---|---|---|
| [`ListSites`](#ListSites) | `GET /v1/access/sites` | The sites. |
| [`ListAccessResources`](#ListAccessResources) | `GET /v1/access/resources` | The resources that grants can reach. |
| [`ListAccessGrants`](#ListAccessGrants) | `GET /v1/access/grants` | The access grants. |
| [`CreateAccessGrant`](#CreateAccessGrant) | `POST /v1/access/grants` | Let a subject reach a resource or a tag on a protocol and ports. |
| [`DeleteAccessGrant`](#DeleteAccessGrant) | `DELETE /v1/access/grants/{id}` | Remove an access grant. |
| [`ListSubnets`](#ListSubnets) | `GET /v1/access/subnets` | The organisation's subnets. |

<a id="ListSites"></a>

## ListSites

The sites.

### Request

```
GET https://api.vdrtech.ai/v1/access/sites
```

### Examples

```
# Command line
vdr access list-sites

// Go SDK
out, err := c.Access.ListSites(ctx)
```

```
GET /v1/access/sites HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [SiteList](#obj-SiteList) object:

```
{
  "items": [
    {
      "id": 7,
      "name": "web-1",
      "kind": "cloud",
      "region": "fr1",
      "block": "10.145.0.0/20",
      "relay": false,
      "seen_at": "2026-11-27T10:15:00Z",
      "version": "1.9.1"
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="ListAccessResources"></a>

## ListAccessResources

The resources that grants can reach.

### Request

```
GET https://api.vdrtech.ai/v1/access/resources
```

### Examples

```
# Command line
vdr access list-access-resources

// Go SDK
out, err := c.Access.ListAccessResources(ctx)
```

```
GET /v1/access/resources HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, an [AccessResourceList](#obj-AccessResourceList) object:

```
{
  "items": [
    {
      "id": "srv-3f9a2c7d1e04",
      "name": "web-1",
      "type": "micro",
      "subscription_id": 1
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="ListAccessGrants"></a>

## ListAccessGrants

The access grants.

### Request

```
GET https://api.vdrtech.ai/v1/access/grants
```

### Examples

```
# Command line
vdr access list-access-grants

// Go SDK
out, err := c.Access.ListAccessGrants(ctx)
```

```
GET /v1/access/grants HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, an [AccessGrantList](#obj-AccessGrantList) object:

```
{
  "items": [
    {
      "id": 7,
      "subject_type": "user",
      "subject_id": "24",
      "subject": "ana@example.com",
      "target_type": "resource",
      "target_id": "vm-3f9a2c7d1e04",
      "target": "web-1",
      "protocol": "tcp",
      "ports": "22",
      "created_by": "ana@example.com"
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="CreateAccessGrant"></a>

## CreateAccessGrant

Let a subject reach a resource or a tag on a protocol and ports.

### Request

```
POST https://api.vdrtech.ai/v1/access/grants
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `subject_type` | body | string | yes | user, group, role, tag or resource. |
| `subject_id` | body | string | yes | A user ID, group ID, role name, tag (key=value) or resource ID. |
| `target_type` | body | string | yes | resource or tag. |
| `target_id` | body | string | yes |  |
| `protocol` | body | string | no | tcp, udp, icmp or any. Default: any (all traffic). |
| `ports` | body | string | no |  |

### Examples

```
# Command line
vdr access create-access-grant --subject-type user --subject-id 24 --target-type resource --target-id vm-3f9a2c7d1e04

// Go SDK
err := c.Access.CreateAccessGrant(ctx, &vdr.CreateAccessGrantInput{SubjectType: "user", SubjectID: "24", TargetType: "resource", TargetID: "vm-3f9a2c7d1e04"})
```

```
POST /v1/access/grants HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
Content-Type: application/json

{
  "subject_type": "user",
  "subject_id": "24",
  "target_type": "resource",
  "target_id": "vm-3f9a2c7d1e04",
  "protocol": "tcp",
  "ports": "22"
}
```

### Answer

`204 No Content`, no body.

Errors: see [errors and limits](api-errors.md).

<a id="DeleteAccessGrant"></a>

## DeleteAccessGrant

Remove an access grant.

### Request

```
DELETE https://api.vdrtech.ai/v1/access/grants/{id}
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | integer | yes |  |

### Examples

```
# Command line
vdr access delete-access-grant --id srv-3f9a2c7d1e04

// Go SDK
err := c.Access.DeleteAccessGrant(ctx, &vdr.NumIDInput{ID: 7})
```

```
DELETE /v1/access/grants/7 HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`204 No Content`, no body.

Errors: see [errors and limits](api-errors.md).

<a id="ListSubnets"></a>

## ListSubnets

The organisation's subnets.

### Request

```
GET https://api.vdrtech.ai/v1/access/subnets
```

### Examples

```
# Command line
vdr access list-subnets

// Go SDK
out, err := c.Access.ListSubnets(ctx)
```

```
GET /v1/access/subnets HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [SubnetList](#obj-SubnetList) object:

```
{
  "items": [
    {
      "id": 7,
      "name": "web-1",
      "purpose": "example",
      "cidr": "10.145.0.0/20",
      "region": "fr1",
      "subscription_id": 1,
      "default": true,
      "used": 12
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="objects"></a>

## Objects

<a id="obj-SiteList"></a>

### SiteList

| Field | Type | Description |
|---|---|---|
| `items` | array of [Site](#obj-Site) |  |

<a id="obj-AccessResourceList"></a>

### AccessResourceList

| Field | Type | Description |
|---|---|---|
| `items` | array of [AccessResource](#obj-AccessResource) |  |

<a id="obj-AccessGrantList"></a>

### AccessGrantList

| Field | Type | Description |
|---|---|---|
| `items` | array of [AccessGrant](#obj-AccessGrant) |  |

<a id="obj-SubnetList"></a>

### SubnetList

| Field | Type | Description |
|---|---|---|
| `items` | array of [Subnet](#obj-Subnet) |  |

<a id="obj-Site"></a>

### Site

| Field | Type | Description |
|---|---|---|
| `id` | integer |  |
| `name` | string |  |
| `kind` | string | cloud (a region) or server (a connector you run). |
| `region` | string |  |
| `block` | string | The site's address block. |
| `relay` | boolean |  |
| `seen_at` | time or null | The connector's last contact. |
| `version` | string |  |

<a id="obj-AccessResource"></a>

### AccessResource

| Field | Type | Description |
|---|---|---|
| `id` | string |  |
| `name` | string |  |
| `type` | string | service/type |
| `subscription_id` | integer or null |  |

<a id="obj-AccessGrant"></a>

### AccessGrant

| Field | Type | Description |
|---|---|---|
| `id` | integer |  |
| `subject_type` | string | user, group, role, tag or resource: who may connect. |
| `subject_id` | string |  |
| `subject` | string |  |
| `target_type` | string | resource or tag: what they may reach. |
| `target_id` | string |  |
| `target` | string |  |
| `protocol` | string | tcp, udp, icmp or any. |
| `ports` | string | Empty: every port; 22; 80,443; 8000-8100. |
| `created_by` | string |  |

<a id="obj-Subnet"></a>

### Subnet

| Field | Type | Description |
|---|---|---|
| `id` | integer |  |
| `name` | string |  |
| `purpose` | string | cloud, site or devices. |
| `cidr` | string |  |
| `region` | string |  |
| `subscription_id` | integer or null |  |
| `default` | boolean |  |
| `used` | integer | Addresses in use. |

---

Generated from the API model of the VDR Tech platform. The same pages are at https://vdrtech.ai/docs/api-access/.
