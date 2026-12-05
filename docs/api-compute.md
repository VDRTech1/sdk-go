# Virtual machines API

The operations of this service, with their parameters, examples and answers. Read the [authentication guide](api-authentication.md) first.

<a id="operations"></a>

## Operations

Instances, instance types, images and regions. SDK: `c.Compute` · CLI: `vdr compute` · HTTP: `https://api.vdrtech.ai/v1/compute/`

| Operation | Request | Description |
|---|---|---|
| [`ListRegions`](#ListRegions) | `GET /v1/compute/regions` | The regions. |
| [`ListInstanceTypes`](#ListInstanceTypes) | `GET /v1/compute/instance-types` | The instance types and their prices. |
| [`ListImages`](#ListImages) | `GET /v1/compute/images` | The images of a region. |
| [`ListInstances`](#ListInstances) | `GET /v1/compute/instances` | The instances. |
| [`GetInstance`](#GetInstance) | `GET /v1/compute/instances/{id}` | One instance. |
| [`CreateInstance`](#CreateInstance) | `POST /v1/compute/instances` | Make an instance. It answers at once with status provisioning; poll GetInstance until running. |
| [`StartInstance`](#StartInstance) | `POST /v1/compute/instances/{id}/start` | Start an instance. |
| [`StopInstance`](#StopInstance) | `POST /v1/compute/instances/{id}/stop` | Shut an instance down. |
| [`RebootInstance`](#RebootInstance) | `POST /v1/compute/instances/{id}/reboot` | Restart an instance. |
| [`DeleteInstance`](#DeleteInstance) | `DELETE /v1/compute/instances/{id}` | Delete an instance and its disk. |

<a id="ListRegions"></a>

## ListRegions

The regions.

### Request

```
GET https://api.vdrtech.ai/v1/compute/regions
```

### Examples

```
# Command line
vdr compute list-regions

// Go SDK
out, err := c.Compute.ListRegions(ctx)
```

```
GET /v1/compute/regions HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [RegionList](#obj-RegionList) object:

```
{
  "items": [
    {
      "code": "fr1",
      "name": "web-1"
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="ListInstanceTypes"></a>

## ListInstanceTypes

The instance types and their prices.

### Request

```
GET https://api.vdrtech.ai/v1/compute/instance-types
```

### Examples

```
# Command line
vdr compute list-instance-types

// Go SDK
out, err := c.Compute.ListInstanceTypes(ctx)
```

```
GET /v1/compute/instance-types HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, an [InstanceTypeList](#obj-InstanceTypeList) object:

```
{
  "items": [
    {
      "key": "micro",
      "vcpus": 2,
      "memory_mb": 4096,
      "disk_gb": 60,
      "disk_sizes_gb": [
        24,
        31
      ],
      "eur_month": 14
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="ListImages"></a>

## ListImages

The images of a region.

### Request

```
GET https://api.vdrtech.ai/v1/compute/images
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `region` | query | string | yes |  |

### Examples

```
# Command line
vdr compute list-images --region fr1

// Go SDK
out, err := c.Compute.ListImages(ctx, &vdr.ListImagesInput{Region: "fr1"})
```

```
GET /v1/compute/images?region=fr1 HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, an [ImageList](#obj-ImageList) object:

```
{
  "items": [
    {
      "key": "micro",
      "name": "web-1",
      "ready": true
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="ListInstances"></a>

## ListInstances

The instances.

### Request

```
GET https://api.vdrtech.ai/v1/compute/instances
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `subscription` | query | integer | no | 0: every subscription the caller can see. |

### Examples

```
# Command line
vdr compute list-instances

// Go SDK
out, err := c.Compute.ListInstances(ctx, &vdr.ListInstancesInput{})
```

```
GET /v1/compute/instances HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, an [InstanceList](#obj-InstanceList) object:

```
{
  "items": [
    {
      "id": "vm-3f9a2c7d1e04",
      "name": "web-1",
      "region": "fr1",
      "subscription_id": 1,
      "type": "micro",
      "vcpus": 2,
      "memory_mb": 4096,
      "disk_gb": 60,
      "ipv4": "10.145.0.10",
      "status": "running",
      "created_at": "2026-11-27T10:15:00Z",
      "private_key": "example"
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="GetInstance"></a>

## GetInstance

One instance.

### Request

```
GET https://api.vdrtech.ai/v1/compute/instances/{id}
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The resource ID or the numeric ID. |

### Examples

```
# Command line
vdr compute get-instance --id vm-3f9a2c7d1e04

// Go SDK
out, err := c.Compute.GetInstance(ctx, &vdr.IDInput{ID: "vm-3f9a2c7d1e04"})
```

```
GET /v1/compute/instances/vm-3f9a2c7d1e04 HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, an [Instance](#obj-Instance) object:

```
{
  "id": "vm-3f9a2c7d1e04",
  "name": "web-1",
  "region": "fr1",
  "subscription_id": 1,
  "type": "micro",
  "vcpus": 2,
  "memory_mb": 4096,
  "disk_gb": 60,
  "ipv4": "10.145.0.10",
  "status": "running",
  "created_at": "2026-11-27T10:15:00Z",
  "private_key": "example"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="CreateInstance"></a>

## CreateInstance

Make an instance. It answers at once with status provisioning; poll GetInstance until running.

The work continues after the answer. Read the resource until its status changes, or use `--wait` in the command line and the waiters of the SDK.

### Request

```
POST https://api.vdrtech.ai/v1/compute/instances
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `name` | body | string | yes | 2 to 31 lowercase letters, digits and hyphens. |
| `type` | body | string | yes | An instance type's key. |
| `image` | body | string | no | An image key from ListImages. Default: the platform's default image. |
| `region` | body | string | no | Default: the organisation's region. |
| `subscription_id` | body | integer | no | Default: the organisation's first subscription. |
| `ssh_key` | body | string | no | Ed25519, ECDSA or RSA public keys, one on each line. |
| `generate_key` | body | boolean | no | Make a key pair: the private key is in this answer only. |
| `username` | body | string | no | The sign-in user. Default: the image's own user. |
| `password` | body | string | no | The user's password, 12 to 128 characters. Never kept. Give at least one of ssh_key, generate_key, password. |
| `subnet_id` | body | integer | no | A cloud subnet; 0: the default. |
| `disk_gb` | body | integer | no | A larger disk from the type's disk_sizes_gb; 0: the type's own disk. |

### Examples

```
# Command line
vdr compute create-instance --name web-1 --type micro --wait

// Go SDK
out, err := c.Compute.CreateInstance(ctx, &vdr.CreateInstanceInput{Name: "web-1", Type: "micro"})
```

```
POST /v1/compute/instances HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
Content-Type: application/json

{
  "name": "web-1",
  "type": "micro",
  "image": "ubuntu-24.04",
  "region": "fr1",
  "subscription_id": 1,
  "ssh_key": "ssh-ed25519 AAAAC3Nz… ana@laptop",
  "generate_key": true,
  "username": "c42_shop__app",
  "password": "Yq8…(shown once)",
  "subnet_id": 1,
  "disk_gb": 60
}
```

### Answer

`202 Accepted`, an [Instance](#obj-Instance) object:

```
{
  "id": "vm-3f9a2c7d1e04",
  "name": "web-1",
  "region": "fr1",
  "subscription_id": 1,
  "type": "micro",
  "vcpus": 2,
  "memory_mb": 4096,
  "disk_gb": 60,
  "ipv4": "10.145.0.10",
  "status": "running",
  "created_at": "2026-11-27T10:15:00Z",
  "private_key": "example"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="StartInstance"></a>

## StartInstance

Start an instance.

### Request

```
POST https://api.vdrtech.ai/v1/compute/instances/{id}/start
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The resource ID or the numeric ID. |

### Examples

```
# Command line
vdr compute start-instance --id vm-3f9a2c7d1e04

// Go SDK
out, err := c.Compute.StartInstance(ctx, &vdr.IDInput{ID: "vm-3f9a2c7d1e04"})
```

```
POST /v1/compute/instances/vm-3f9a2c7d1e04/start HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, an [Instance](#obj-Instance) object:

```
{
  "id": "vm-3f9a2c7d1e04",
  "name": "web-1",
  "region": "fr1",
  "subscription_id": 1,
  "type": "micro",
  "vcpus": 2,
  "memory_mb": 4096,
  "disk_gb": 60,
  "ipv4": "10.145.0.10",
  "status": "running",
  "created_at": "2026-11-27T10:15:00Z",
  "private_key": "example"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="StopInstance"></a>

## StopInstance

Shut an instance down.

### Request

```
POST https://api.vdrtech.ai/v1/compute/instances/{id}/stop
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The resource ID or the numeric ID. |

### Examples

```
# Command line
vdr compute stop-instance --id vm-3f9a2c7d1e04

// Go SDK
out, err := c.Compute.StopInstance(ctx, &vdr.IDInput{ID: "vm-3f9a2c7d1e04"})
```

```
POST /v1/compute/instances/vm-3f9a2c7d1e04/stop HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, an [Instance](#obj-Instance) object:

```
{
  "id": "vm-3f9a2c7d1e04",
  "name": "web-1",
  "region": "fr1",
  "subscription_id": 1,
  "type": "micro",
  "vcpus": 2,
  "memory_mb": 4096,
  "disk_gb": 60,
  "ipv4": "10.145.0.10",
  "status": "running",
  "created_at": "2026-11-27T10:15:00Z",
  "private_key": "example"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="RebootInstance"></a>

## RebootInstance

Restart an instance.

### Request

```
POST https://api.vdrtech.ai/v1/compute/instances/{id}/reboot
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The resource ID or the numeric ID. |

### Examples

```
# Command line
vdr compute reboot-instance --id vm-3f9a2c7d1e04

// Go SDK
out, err := c.Compute.RebootInstance(ctx, &vdr.IDInput{ID: "vm-3f9a2c7d1e04"})
```

```
POST /v1/compute/instances/vm-3f9a2c7d1e04/reboot HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, an [Instance](#obj-Instance) object:

```
{
  "id": "vm-3f9a2c7d1e04",
  "name": "web-1",
  "region": "fr1",
  "subscription_id": 1,
  "type": "micro",
  "vcpus": 2,
  "memory_mb": 4096,
  "disk_gb": 60,
  "ipv4": "10.145.0.10",
  "status": "running",
  "created_at": "2026-11-27T10:15:00Z",
  "private_key": "example"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="DeleteInstance"></a>

## DeleteInstance

Delete an instance and its disk.

The work continues after the answer. Read the resource until its status changes, or use `--wait` in the command line and the waiters of the SDK.

### Request

```
DELETE https://api.vdrtech.ai/v1/compute/instances/{id}
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The resource ID or the numeric ID. |

### Examples

```
# Command line
vdr compute delete-instance --id vm-3f9a2c7d1e04 --wait

// Go SDK
err := c.Compute.DeleteInstance(ctx, &vdr.IDInput{ID: "vm-3f9a2c7d1e04"})
```

```
DELETE /v1/compute/instances/vm-3f9a2c7d1e04 HTTP/1.1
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

<a id="obj-RegionList"></a>

### RegionList

| Field | Type | Description |
|---|---|---|
| `items` | array of [Region](#obj-Region) |  |

<a id="obj-InstanceTypeList"></a>

### InstanceTypeList

| Field | Type | Description |
|---|---|---|
| `items` | array of [InstanceType](#obj-InstanceType) |  |

<a id="obj-ImageList"></a>

### ImageList

| Field | Type | Description |
|---|---|---|
| `items` | array of [Image](#obj-Image) |  |

<a id="obj-InstanceList"></a>

### InstanceList

| Field | Type | Description |
|---|---|---|
| `items` | array of [Instance](#obj-Instance) |  |

<a id="obj-Instance"></a>

### Instance

| Field | Type | Description |
|---|---|---|
| `id` | string | vm-3f9a2c7d1e04 |
| `name` | string | The hostname. |
| `region` | string |  |
| `subscription_id` | integer |  |
| `type` | string | The instance type's key. |
| `vcpus` | integer |  |
| `memory_mb` | integer |  |
| `disk_gb` | integer |  |
| `ipv4` | string | The address in the organisation's network (devices and other resources reach it here). |
| `status` | string | provisioning, running, stopped, suspended |
| `created_at` | time |  |
| `private_key` | string | Only in the CreateInstance answer, with generate_key. |

<a id="obj-Region"></a>

### Region

| Field | Type | Description |
|---|---|---|
| `code` | string | fr1, pt1 |
| `name` | string |  |

<a id="obj-InstanceType"></a>

### InstanceType

| Field | Type | Description |
|---|---|---|
| `key` | string | micro, standard, business, scale |
| `vcpus` | integer |  |
| `memory_mb` | integer |  |
| `disk_gb` | integer |  |
| `disk_sizes_gb` | array of integer | The larger disks this type may have (CreateInstance disk_gb). Disks are billed by the GB-hour. |
| `eur_month` | number |  |

<a id="obj-Image"></a>

### Image

| Field | Type | Description |
|---|---|---|
| `key` | string | An image key, as ListImages shows it; img-&lt;n&gt; is one of the organisation's own images. |
| `name` | string |  |
| `ready` | boolean | false: not built in this region yet. |

---

Generated from the API model of the VDR Tech platform. The same pages are at https://vdrtech.ai/docs/api-compute/.
