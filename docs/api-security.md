# Security API

The operations of this service, with their parameters, examples and answers. Read the [authentication guide](api-authentication.md) first.

<a id="operations"></a>

## Operations

Server Monitoring: the sensors and the last 24 hours. SDK: `c.Security` · CLI: `vdr security` · HTTP: `https://api.vdrtech.ai/v1/security/`

| Operation | Request | Description |
|---|---|---|
| [`GetSecuritySummary`](#GetSecuritySummary) | `GET /v1/security/summary` | The last 24 hours in numbers. |
| [`ListSensors`](#ListSensors) | `GET /v1/security/sensors` | The sensors on your servers. |

<a id="GetSecuritySummary"></a>

## GetSecuritySummary

The last 24 hours in numbers.

### Request

```
GET https://api.vdrtech.ai/v1/security/summary
```

### Examples

```
# Command line
vdr security get-security-summary

// Go SDK
out, err := c.Security.GetSecuritySummary(ctx)
```

```
GET /v1/security/summary HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [SecuritySummary](#obj-SecuritySummary) object:

```
{
  "servers": 5,
  "reporting": 5,
  "silent": 0,
  "events": 18342,
  "critical_high": 3,
  "auth_failures": 41,
  "blocked": 12,
  "attackers": 6
}
```

Errors: see [errors and limits](api-errors.md).

<a id="ListSensors"></a>

## ListSensors

The sensors on your servers.

### Request

```
GET https://api.vdrtech.ai/v1/security/sensors
```

### Examples

```
# Command line
vdr security list-sensors

// Go SDK
out, err := c.Security.ListSensors(ctx)
```

```
GET /v1/security/sensors HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [SensorList](#obj-SensorList) object:

```
{
  "items": [
    {
      "id": "001",
      "name": "web-1",
      "ip": "10.145.0.12",
      "status": "running",
      "os": "Linux",
      "version": "1.9.1",
      "last_keepalive": "2026-11-27T10:14:58Z",
      "added": "2026-11-20T09:00:00Z"
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="objects"></a>

## Objects

<a id="obj-SecuritySummary"></a>

### SecuritySummary

| Field | Type | Description |
|---|---|---|
| `servers` | integer | Sensors registered. |
| `reporting` | integer | Sensors that reported recently. |
| `silent` | integer |  |
| `events` | integer | Events in the last 24 hours. |
| `critical_high` | integer |  |
| `auth_failures` | integer |  |
| `blocked` | integer |  |
| `attackers` | integer |  |

<a id="obj-SensorList"></a>

### SensorList

| Field | Type | Description |
|---|---|---|
| `items` | array of [Sensor](#obj-Sensor) |  |

<a id="obj-Sensor"></a>

### Sensor

| Field | Type | Description |
|---|---|---|
| `id` | string |  |
| `name` | string |  |
| `ip` | string |  |
| `status` | string | active, disconnected, never_connected, pending |
| `os` | string |  |
| `version` | string |  |
| `last_keepalive` | string |  |
| `added` | string |  |

---

Generated from the API model of the VDR Tech platform. The same pages are at https://vdrtech.ai/docs/api-security/.
