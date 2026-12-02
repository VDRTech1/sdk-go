# Billing API

The operations of this service, with their parameters, examples and answers. Read the [authentication guide](api-authentication.md) first.

<a id="operations"></a>

## Operations

Usage and costs. SDK: `c.Billing` · CLI: `vdr billing` · HTTP: `https://api.vdrtech.ai/v1/billing/`

| Operation | Request | Description |
|---|---|---|
| [`GetUsage`](#GetUsage) | `GET /v1/billing/usage` | A month's usage and costs, line by line. |

<a id="GetUsage"></a>

## GetUsage

A month's usage and costs, line by line.

### Request

```
GET https://api.vdrtech.ai/v1/billing/usage
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `month` | query | string | no | YYYY-MM; default: this month. At most 24 months back. |

### Examples

```
# Command line
vdr billing get-usage

// Go SDK
out, err := c.Billing.GetUsage(ctx, &vdr.GetUsageInput{})
```

```
GET /v1/billing/usage HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, an [Usage](#obj-Usage) object:

```
{
  "month": "2026-11",
  "current": true,
  "eur": 12.44,
  "list_eur": 12.44,
  "lines": [
    {
      "resource_id": "vm-3f9a2c7d1e04",
      "subscription_id": 1,
      "service": "compute",
      "name": "web-1",
      "sku": "vm.micro",
      "label": "Sovereign Micro",
      "unit": "hour",
      "hours": 648,
      "quantity": 12.44,
      "price": 0.0192,
      "approved": true,
      "eur": 12.44,
      "list_eur": 12.44
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="objects"></a>

## Objects

<a id="obj-Usage"></a>

### Usage

| Field | Type | Description |
|---|---|---|
| `month` | string |  |
| `current` | boolean |  |
| `eur` | number | Billed so far. |
| `list_eur` | number |  |
| `lines` | array of [UsageLine](#obj-UsageLine) |  |

<a id="obj-UsageLine"></a>

### UsageLine

| Field | Type | Description |
|---|---|---|
| `resource_id` | string |  |
| `subscription_id` | integer |  |
| `service` | string |  |
| `name` | string |  |
| `sku` | string |  |
| `label` | string |  |
| `unit` | string |  |
| `hours` | number |  |
| `quantity` | number |  |
| `price` | number | € per unit. |
| `approved` | boolean | false: a draft price, not billed yet. |
| `eur` | number |  |
| `list_eur` | number | At the draft price. |

---

Generated from the API model of the VDR Tech platform. The same pages are at https://vdrtech.ai/docs/api-billing/.
