# Resources and tags API

The operations of this service, with their parameters, examples and answers. Read the [authentication guide](api-authentication.md) first.

<a id="operations"></a>

## Operations

Every resource's ID, TRN, subscription and tags. SDK: `c.Resources` · CLI: `vdr resources` · HTTP: `https://api.vdrtech.ai/v1/resources/`

| Operation | Request | Description |
|---|---|---|
| [`ListResources`](#ListResources) | `GET /v1/resources` | Resources, with filters. |
| [`GetResource`](#GetResource) | `GET /v1/resources/{id}` | One resource. |
| [`TagResource`](#TagResource) | `POST /v1/resources/{id}/tags` | Add or change tags on a resource (at most 50 tags). |
| [`UntagResource`](#UntagResource) | `POST /v1/resources/{id}/untag` | Remove tags from a resource. |
| [`ListTagKeys`](#ListTagKeys) | `GET /v1/resources/tag-keys` | The tag keys: defined ones and the ones in use, with their values. |
| [`CreateTagKey`](#CreateTagKey) | `POST /v1/resources/tag-keys` | Define a tag key, with an optional list of allowed values. |
| [`UpdateTagKey`](#UpdateTagKey) | `POST /v1/resources/tag-keys/update` | Rename a tag key on every resource (and in access rules), or change its description and allowed values. |
| [`DeleteTagKey`](#DeleteTagKey) | `POST /v1/resources/tag-keys/delete` | Take a tag key off every resource and delete it. Refused while access rules use it. |
| [`RenameTagValue`](#RenameTagValue) | `POST /v1/resources/tag-keys/rename-value` | Rename one value of a key on every resource (and in access rules). |
| [`ApplyTag`](#ApplyTag) | `POST /v1/resources/tag-keys/apply` | Put key=value on many resources, or take the key off them. |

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
| `subscription` | query | integer | no |  |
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
      "subscription_id": 1,
      "subscription": "example",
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
  "subscription_id": 1,
  "subscription": "example",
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
  "subscription_id": 1,
  "subscription": "example",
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
  "subscription_id": 1,
  "subscription": "example",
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

<a id="ListTagKeys"></a>

## ListTagKeys

The tag keys: defined ones and the ones in use, with their values.

### Request

```
GET https://api.vdrtech.ai/v1/resources/tag-keys
```

### Examples

```
# Command line
vdr resources list-tag-keys

// Go SDK
out, err := c.Resources.ListTagKeys(ctx)
```

```
GET /v1/resources/tag-keys HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [TagKeyList](#obj-TagKeyList) object:

```
{
  "items": [
    {
      "key": "micro",
      "description": "Production workloads",
      "allowed_values": [
        "203.0.113.0/24"
      ],
      "defined": true,
      "resources": 9,
      "values": [
        {
          "value": null,
          "resources": null
        }
      ],
      "access_rules": 1
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="CreateTagKey"></a>

## CreateTagKey

Define a tag key, with an optional list of allowed values.

### Request

```
POST https://api.vdrtech.ai/v1/resources/tag-keys
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `key` | body | string | yes | Up to 128 characters. |
| `description` | body | string | no |  |
| `allowed_values` | body | array of string | no | Empty: any value. At most 100. |

### Examples

```
# Command line
vdr resources create-tag-key --key micro

// Go SDK
out, err := c.Resources.CreateTagKey(ctx, &vdr.CreateTagKeyInput{Key: "micro"})
```

```
POST /v1/resources/tag-keys HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
Content-Type: application/json

{
  "key": "micro",
  "description": "Production workloads",
  "allowed_values": [
    "203.0.113.0/24"
  ]
}
```

### Answer

`201 Created`, a [TagKey](#obj-TagKey) object:

```
{
  "key": "micro",
  "description": "Production workloads",
  "allowed_values": [
    "203.0.113.0/24"
  ],
  "defined": true,
  "resources": 9,
  "values": [
    {
      "value": "example",
      "resources": 9
    }
  ],
  "access_rules": 1
}
```

Errors: see [errors and limits](api-errors.md).

<a id="UpdateTagKey"></a>

## UpdateTagKey

Rename a tag key on every resource (and in access rules), or change its description and allowed values.

### Request

```
POST https://api.vdrtech.ai/v1/resources/tag-keys/update
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `key` | body | string | yes |  |
| `new_key` | body | string | no | Empty: keep the name. |
| `description` | body | string or null | no | Left out: keep. |
| `allowed_values` | body | array of string or null | no | Left out: keep. |

### Examples

```
# Command line
vdr resources update-tag-key --key micro

// Go SDK
out, err := c.Resources.UpdateTagKey(ctx, &vdr.UpdateTagKeyInput{Key: "micro"})
```

```
POST /v1/resources/tag-keys/update HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
Content-Type: application/json

{
  "key": "micro",
  "new_key": "example",
  "description": "Production workloads",
  "allowed_values": [
    "203.0.113.0/24"
  ]
}
```

### Answer

`200 OK`, a [TagKey](#obj-TagKey) object:

```
{
  "key": "micro",
  "description": "Production workloads",
  "allowed_values": [
    "203.0.113.0/24"
  ],
  "defined": true,
  "resources": 9,
  "values": [
    {
      "value": "example",
      "resources": 9
    }
  ],
  "access_rules": 1
}
```

Errors: see [errors and limits](api-errors.md).

<a id="DeleteTagKey"></a>

## DeleteTagKey

Take a tag key off every resource and delete it. Refused while access rules use it.

### Request

```
POST https://api.vdrtech.ai/v1/resources/tag-keys/delete
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `key` | body | string | yes |  |

### Examples

```
# Command line
vdr resources delete-tag-key --key micro

// Go SDK
err := c.Resources.DeleteTagKey(ctx, &vdr.TagKeyInput{Key: "micro"})
```

```
POST /v1/resources/tag-keys/delete HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
Content-Type: application/json

{
  "key": "micro"
}
```

### Answer

`204 No Content`, no body.

Errors: see [errors and limits](api-errors.md).

<a id="RenameTagValue"></a>

## RenameTagValue

Rename one value of a key on every resource (and in access rules).

### Request

```
POST https://api.vdrtech.ai/v1/resources/tag-keys/rename-value
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `key` | body | string | yes |  |
| `old_value` | body | string | no |  |
| `new_value` | body | string | no |  |

### Examples

```
# Command line
vdr resources rename-tag-value --key micro

// Go SDK
out, err := c.Resources.RenameTagValue(ctx, &vdr.RenameTagValueInput{Key: "micro"})
```

```
POST /v1/resources/tag-keys/rename-value HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
Content-Type: application/json

{
  "key": "micro",
  "old_value": "example",
  "new_value": "example"
}
```

### Answer

`200 OK`, a [TagKey](#obj-TagKey) object:

```
{
  "key": "micro",
  "description": "Production workloads",
  "allowed_values": [
    "203.0.113.0/24"
  ],
  "defined": true,
  "resources": 9,
  "values": [
    {
      "value": "example",
      "resources": 9
    }
  ],
  "access_rules": 1
}
```

Errors: see [errors and limits](api-errors.md).

<a id="ApplyTag"></a>

## ApplyTag

Put key=value on many resources, or take the key off them.

### Request

```
POST https://api.vdrtech.ai/v1/resources/tag-keys/apply
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `key` | body | string | yes |  |
| `value` | body | string | no |  |
| `resource_ids` | body | array of string | yes | At most 500. |
| `remove` | body | boolean | no | true: take the key off these resources. |

### Examples

```
# Command line
vdr resources apply-tag --key micro --resource-ids '["203.0.113.0/24"]'

// Go SDK
out, err := c.Resources.ApplyTag(ctx, &vdr.ApplyTagInput{Key: "micro", ResourceIDs: []string{"env"}})
```

```
POST /v1/resources/tag-keys/apply HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
Content-Type: application/json

{
  "key": "micro",
  "value": "example",
  "resource_ids": [
    "203.0.113.0/24"
  ],
  "remove": true
}
```

### Answer

`200 OK`, an [ApplyTagResult](#obj-ApplyTagResult) object:

```
{
  "changed": 1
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
| `subscription_id` | integer or null |  |
| `subscription` | string |  |
| `created_at` | time |  |
| `deleted_at` | time or null |  |
| `tags` | array of [Tag](#obj-Tag) |  |

<a id="obj-TagKeyList"></a>

### TagKeyList

| Field | Type | Description |
|---|---|---|
| `items` | array of [TagKey](#obj-TagKey) |  |

<a id="obj-TagKey"></a>

### TagKey

| Field | Type | Description |
|---|---|---|
| `key` | string |  |
| `description` | string |  |
| `allowed_values` | array of string | Empty: any value. |
| `defined` | boolean | false: only in use on resources. |
| `resources` | integer |  |
| `values` | array of [TagValue](#obj-TagValue) |  |
| `access_rules` | integer |  |

<a id="obj-ApplyTagResult"></a>

### ApplyTagResult

| Field | Type | Description |
|---|---|---|
| `changed` | integer |  |

<a id="obj-Tag"></a>

### Tag

| Field | Type | Description |
|---|---|---|
| `key` | string |  |
| `value` | string |  |

<a id="obj-TagValue"></a>

### TagValue

| Field | Type | Description |
|---|---|---|
| `value` | string |  |
| `resources` | integer |  |

---

Generated from the API model of the VDR Tech platform. The same pages are at https://vdrtech.ai/docs/api-resources/.
