# Resources and tags API

The operations of this service, with their parameters, examples and answers. Read the [authentication guide](api-authentication.md) first.

<a id="operations"></a>

## Operations

Every resource's ID, TRN, project and tags. SDK: `c.Resources` · CLI: `vdr resources` · HTTP: `https://api.vdrtech.ai/v1/resources/`

| Operation | Request | Description |
|---|---|---|
| [`ListResources`](#ListResources) | `GET /v1/resources` | Resources, with filters. |
| [`GetResource`](#GetResource) | `GET /v1/resources/{id}` | One resource. |
| [`TagResource`](#TagResource) | `POST /v1/resources/{id}/tags` | Add or change tags on a resource (at most 50 tags). |
| [`UntagResource`](#UntagResource) | `POST /v1/resources/{id}/untag` | Remove tags from a resource. |

<a id="ListResources"></a>

## ListResources

Resources, with filters.

### Request

```
GET https://api.vdrtech.ai/v1/resources
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `type` | query | string | no | service/type, for example compute/instance. |
| `project` | query | integer | no |  |
| `tag` | query | string | no | key or key=value. |
| `q` | query | string | no | Part of the name or the ID. |

### Examples

```
# Command line
vdr resources list-resources

// Go SDK
out, err := c.Resources.ListResources(ctx, &vdr.ListResourcesInput{})
```

```
GET /v1/resources HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [ResourceList](#obj-ResourceList) object:

```
{
  "items": [
    {
      "id": "vm-3f9a2c7d1e04",
      "trn": "trn:td:compute:fr1:483920174625:instance/vm-3f9a2c7d1e04",
      "service": "compute",
      "type": "micro",
      "name": "web-1",
      "region": "fr1",
      "project_id": 7,
      "project": "default",
      "created_at": "2026-11-27T10:15:00Z",
      "deleted_at": "2026-11-27T10:15:00Z",
      "tags": [
        {
          "key": "env",
          "value": "prod"
        }
      ]
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="GetResource"></a>

## GetResource

One resource.

### Request

```
GET https://api.vdrtech.ai/v1/resources/{id}
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The resource ID or the numeric ID. |

### Examples

```
# Command line
vdr resources get-resource --id vm-3f9a2c7d1e04

// Go SDK
out, err := c.Resources.GetResource(ctx, &vdr.IDInput{ID: "vm-3f9a2c7d1e04"})
```

```
GET /v1/resources/vm-3f9a2c7d1e04 HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [Resource](#obj-Resource) object:

```
{
  "id": "vm-3f9a2c7d1e04",
  "trn": "trn:td:compute:fr1:483920174625:instance/vm-3f9a2c7d1e04",
  "service": "compute",
  "type": "micro",
  "name": "web-1",
  "region": "fr1",
  "project_id": 7,
  "project": "default",
  "created_at": "2026-11-27T10:15:00Z",
  "deleted_at": "2026-11-27T10:15:00Z",
  "tags": [
    {
      "key": "env",
      "value": "prod"
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="TagResource"></a>

## TagResource

Add or change tags on a resource (at most 50 tags).

### Request

```
POST https://api.vdrtech.ai/v1/resources/{id}/tags
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes |  |
| `tags` | body | object of string | yes | Tags to add or change. Other tags stay. |

### Examples

```
# Command line
vdr resources tag-resource --id vm-3f9a2c7d1e04 --tags '{"env":"prod","team":"web"}'

// Go SDK
out, err := c.Resources.TagResource(ctx, &vdr.TagResourceInput{ID: "vm-3f9a2c7d1e04", Tags: map[string]string{"env": "prod"}})
```

```
POST /v1/resources/vm-3f9a2c7d1e04/tags HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
Content-Type: application/json

{
  "tags": {
    "env": "prod",
    "team": "web"
  }
}
```

### Answer

`200 OK`, a [Resource](#obj-Resource) object:

```
{
  "id": "vm-3f9a2c7d1e04",
  "trn": "trn:td:compute:fr1:483920174625:instance/vm-3f9a2c7d1e04",
  "service": "compute",
  "type": "micro",
  "name": "web-1",
  "region": "fr1",
  "project_id": 7,
  "project": "default",
  "created_at": "2026-11-27T10:15:00Z",
  "deleted_at": "2026-11-27T10:15:00Z",
  "tags": [
    {
      "key": "env",
      "value": "prod"
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="UntagResource"></a>

## UntagResource

Remove tags from a resource.

### Request

```
POST https://api.vdrtech.ai/v1/resources/{id}/untag
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes |  |
| `keys` | body | array of string | yes | The tag keys to remove. |

### Examples

```
# Command line
vdr resources untag-resource --id vm-3f9a2c7d1e04 --keys '["env"]'

// Go SDK
out, err := c.Resources.UntagResource(ctx, &vdr.UntagResourceInput{ID: "vm-3f9a2c7d1e04", Keys: []string{"env"}})
```

```
POST /v1/resources/vm-3f9a2c7d1e04/untag HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
Content-Type: application/json

{
  "keys": [
    "env"
  ]
}
```

### Answer

`200 OK`, a [Resource](#obj-Resource) object:

```
{
  "id": "vm-3f9a2c7d1e04",
  "trn": "trn:td:compute:fr1:483920174625:instance/vm-3f9a2c7d1e04",
  "service": "compute",
  "type": "micro",
  "name": "web-1",
  "region": "fr1",
  "project_id": 7,
  "project": "default",
  "created_at": "2026-11-27T10:15:00Z",
  "deleted_at": "2026-11-27T10:15:00Z",
  "tags": [
    {
      "key": "env",
      "value": "prod"
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="objects"></a>

## Objects

<a id="obj-ResourceList"></a>

### ResourceList

| Field | Type | Description |
|---|---|---|
| `items` | array of [Resource](#obj-Resource) |  |

<a id="obj-Resource"></a>

### Resource

| Field | Type | Description |
|---|---|---|
| `id` | string | vm-3f9a2c7d1e04 |
| `trn` | string |  |
| `service` | string |  |
| `type` | string |  |
| `name` | string |  |
| `region` | string |  |
| `project_id` | integer or null |  |
| `project` | string |  |
| `created_at` | time |  |
| `deleted_at` | time or null |  |
| `tags` | array of [Tag](#obj-Tag) |  |

<a id="obj-Tag"></a>

### Tag

| Field | Type | Description |
|---|---|---|
| `key` | string |  |
| `value` | string |  |

---

Generated from the API model of the VDR Tech platform. The same pages are at https://vdrtech.ai/docs/api-resources/.
