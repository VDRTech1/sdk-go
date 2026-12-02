# DNS API

The operations of this service, with their parameters, examples and answers. Read the [authentication guide](api-authentication.md) first.

<a id="operations"></a>

## Operations

Domains hosted on VDR Tech's name servers and their records. SDK: `c.Dns` · CLI: `vdr dns` · HTTP: `https://api.vdrtech.ai/v1/dns/`

| Operation | Request | Description |
|---|---|---|
| [`ListDNSZones`](#ListDNSZones) | `GET /v1/dns/zones` | The hosted domains. |
| [`GetDNSZone`](#GetDNSZone) | `GET /v1/dns/zones/{id}` | One domain. |
| [`CreateDNSZone`](#CreateDNSZone) | `POST /v1/dns/zones` | Host a domain. It is active when the registrar points to ns1.vdrtech.ai and ns2.vdrtech.ai. |
| [`DeleteDNSZone`](#DeleteDNSZone) | `DELETE /v1/dns/zones/{id}` | Stop hosting a domain. Its records are deleted. |
| [`EnableDNSSEC`](#EnableDNSSEC) | `POST /v1/dns/zones/{id}/dnssec` | Sign the domain. Then put the DS record at the registrar. |
| [`DisableDNSSEC`](#DisableDNSSEC) | `DELETE /v1/dns/zones/{id}/dnssec` | Stop signing. Refused while the registrar has a DS record for the domain. |
| [`CheckDNSZone`](#CheckDNSZone) | `POST /v1/dns/zones/{id}/check` | Check the delegation now. |
| [`ListDNSRecords`](#ListDNSRecords) | `GET /v1/dns/zones/{id}/records` | A domain's records (without the SOA and NS that VDR Tech makes). |
| [`CreateDNSRecord`](#CreateDNSRecord) | `POST /v1/dns/zones/{id}/records` | Add a record. The name servers answer it within a minute. |
| [`UpdateDNSRecord`](#UpdateDNSRecord) | `PUT /v1/dns/zones/{id}/records/{record}` | Change a record. |
| [`DeleteDNSRecord`](#DeleteDNSRecord) | `DELETE /v1/dns/zones/{id}/records/{record}` | Delete a record. |
| [`ImportDNSZone`](#ImportDNSZone) | `POST /v1/dns/zones/{id}/import` | Add the records of a zone file. |
| [`ExportDNSZone`](#ExportDNSZone) | `GET /v1/dns/zones/{id}/export` | The domain as a zone file. |

<a id="ListDNSZones"></a>

## ListDNSZones

The hosted domains.

### Request

```
GET https://api.vdrtech.ai/v1/dns/zones
```

### Examples

```
# Command line
vdr dns list-dns-zones

// Go SDK
out, err := c.Dns.ListDNSZones(ctx)
```

```
GET /v1/dns/zones HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [DNSZoneList](#obj-DNSZoneList) object:

```
{
  "items": [
    {
      "id": "001",
      "name": "web-1",
      "status": "running",
      "note": "example",
      "name_servers": [
        "203.0.113.0/24"
      ],
      "serial": 1,
      "records": 1,
      "subscription_id": 1,
      "checked_at": "2026-11-27T10:15:00Z",
      "active_at": "2026-11-27T10:15:00Z",
      "created_at": "2026-11-27T10:15:00Z",
      "dnssec": "example",
      "ds": "example",
      "dnskey": "example"
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="GetDNSZone"></a>

## GetDNSZone

One domain.

### Request

```
GET https://api.vdrtech.ai/v1/dns/zones/{id}
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The resource ID or the numeric ID. |

### Examples

```
# Command line
vdr dns get-dns-zone --id 001

// Go SDK
out, err := c.Dns.GetDNSZone(ctx, &vdr.IDInput{ID: "001"})
```

```
GET /v1/dns/zones/001 HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [DNSZone](#obj-DNSZone) object:

```
{
  "id": "001",
  "name": "web-1",
  "status": "running",
  "note": "example",
  "name_servers": [
    "203.0.113.0/24"
  ],
  "serial": 1,
  "records": 1,
  "subscription_id": 1,
  "checked_at": "2026-11-27T10:15:00Z",
  "active_at": "2026-11-27T10:15:00Z",
  "created_at": "2026-11-27T10:15:00Z",
  "dnssec": "example",
  "ds": "example",
  "dnskey": "example"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="CreateDNSZone"></a>

## CreateDNSZone

Host a domain. It is active when the registrar points to ns1.vdrtech.ai and ns2.vdrtech.ai.

### Request

```
POST https://api.vdrtech.ai/v1/dns/zones
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `name` | body | string | yes | The domain, for example example.com. |
| `subscription_id` | body | integer | no |  |

### Examples

```
# Command line
vdr dns create-dns-zone --name web-1

// Go SDK
out, err := c.Dns.CreateDNSZone(ctx, &vdr.CreateDNSZoneInput{Name: "web-1"})
```

```
POST /v1/dns/zones HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
Content-Type: application/json

{
  "name": "web-1",
  "subscription_id": 1
}
```

### Answer

`201 Created`, a [DNSZone](#obj-DNSZone) object:

```
{
  "id": "001",
  "name": "web-1",
  "status": "running",
  "note": "example",
  "name_servers": [
    "203.0.113.0/24"
  ],
  "serial": 1,
  "records": 1,
  "subscription_id": 1,
  "checked_at": "2026-11-27T10:15:00Z",
  "active_at": "2026-11-27T10:15:00Z",
  "created_at": "2026-11-27T10:15:00Z",
  "dnssec": "example",
  "ds": "example",
  "dnskey": "example"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="DeleteDNSZone"></a>

## DeleteDNSZone

Stop hosting a domain. Its records are deleted.

### Request

```
DELETE https://api.vdrtech.ai/v1/dns/zones/{id}
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The resource ID or the numeric ID. |

### Examples

```
# Command line
vdr dns delete-dns-zone --id 001

// Go SDK
err := c.Dns.DeleteDNSZone(ctx, &vdr.IDInput{ID: "001"})
```

```
DELETE /v1/dns/zones/001 HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`204 No Content`, no body.

Errors: see [errors and limits](api-errors.md).

<a id="EnableDNSSEC"></a>

## EnableDNSSEC

Sign the domain. Then put the DS record at the registrar.

### Request

```
POST https://api.vdrtech.ai/v1/dns/zones/{id}/dnssec
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The resource ID or the numeric ID. |

### Examples

```
# Command line
vdr dns enable-dnssec --id 001

// Go SDK
out, err := c.Dns.EnableDNSSEC(ctx, &vdr.IDInput{ID: "001"})
```

```
POST /v1/dns/zones/001/dnssec HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [DNSZone](#obj-DNSZone) object:

```
{
  "id": "001",
  "name": "web-1",
  "status": "running",
  "note": "example",
  "name_servers": [
    "203.0.113.0/24"
  ],
  "serial": 1,
  "records": 1,
  "subscription_id": 1,
  "checked_at": "2026-11-27T10:15:00Z",
  "active_at": "2026-11-27T10:15:00Z",
  "created_at": "2026-11-27T10:15:00Z",
  "dnssec": "example",
  "ds": "example",
  "dnskey": "example"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="DisableDNSSEC"></a>

## DisableDNSSEC

Stop signing. Refused while the registrar has a DS record for the domain.

### Request

```
DELETE https://api.vdrtech.ai/v1/dns/zones/{id}/dnssec
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The resource ID or the numeric ID. |

### Examples

```
# Command line
vdr dns disable-dnssec --id 001

// Go SDK
out, err := c.Dns.DisableDNSSEC(ctx, &vdr.IDInput{ID: "001"})
```

```
DELETE /v1/dns/zones/001/dnssec HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [DNSZone](#obj-DNSZone) object:

```
{
  "id": "001",
  "name": "web-1",
  "status": "running",
  "note": "example",
  "name_servers": [
    "203.0.113.0/24"
  ],
  "serial": 1,
  "records": 1,
  "subscription_id": 1,
  "checked_at": "2026-11-27T10:15:00Z",
  "active_at": "2026-11-27T10:15:00Z",
  "created_at": "2026-11-27T10:15:00Z",
  "dnssec": "example",
  "ds": "example",
  "dnskey": "example"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="CheckDNSZone"></a>

## CheckDNSZone

Check the delegation now.

### Request

```
POST https://api.vdrtech.ai/v1/dns/zones/{id}/check
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The resource ID or the numeric ID. |

### Examples

```
# Command line
vdr dns check-dns-zone --id 001

// Go SDK
out, err := c.Dns.CheckDNSZone(ctx, &vdr.IDInput{ID: "001"})
```

```
POST /v1/dns/zones/001/check HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [DNSZone](#obj-DNSZone) object:

```
{
  "id": "001",
  "name": "web-1",
  "status": "running",
  "note": "example",
  "name_servers": [
    "203.0.113.0/24"
  ],
  "serial": 1,
  "records": 1,
  "subscription_id": 1,
  "checked_at": "2026-11-27T10:15:00Z",
  "active_at": "2026-11-27T10:15:00Z",
  "created_at": "2026-11-27T10:15:00Z",
  "dnssec": "example",
  "ds": "example",
  "dnskey": "example"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="ListDNSRecords"></a>

## ListDNSRecords

A domain's records (without the SOA and NS that VDR Tech makes).

### Request

```
GET https://api.vdrtech.ai/v1/dns/zones/{id}/records
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The resource ID or the numeric ID. |

### Examples

```
# Command line
vdr dns list-dns-records --id 001

// Go SDK
out, err := c.Dns.ListDNSRecords(ctx, &vdr.IDInput{ID: "001"})
```

```
GET /v1/dns/zones/001/records HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [DNSRecordList](#obj-DNSRecordList) object:

```
{
  "items": [
    {
      "id": 7,
      "name": "web-1",
      "fqdn": "example",
      "type": "micro",
      "value": "example",
      "ttl": 1,
      "priority": 1,
      "managed": "example"
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="CreateDNSRecord"></a>

## CreateDNSRecord

Add a record. The name servers answer it within a minute.

### Request

```
POST https://api.vdrtech.ai/v1/dns/zones/{id}/records
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The domain's resource ID or numeric ID. |
| `name` | body | string | yes |  |
| `type` | body | string | yes |  |
| `value` | body | string | yes |  |
| `ttl` | body | integer | no | Default 300. |
| `priority` | body | integer | no |  |

### Examples

```
# Command line
vdr dns create-dns-record --id 001 --name web-1 --type micro --value example

// Go SDK
out, err := c.Dns.CreateDNSRecord(ctx, &vdr.DNSRecordInput{ID: "001", Name: "web-1", Type: "micro", Value: "example"})
```

```
POST /v1/dns/zones/001/records HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
Content-Type: application/json

{
  "name": "web-1",
  "type": "micro",
  "value": "example",
  "ttl": 1,
  "priority": 1
}
```

### Answer

`201 Created`, a [DNSRecord](#obj-DNSRecord) object:

```
{
  "id": 7,
  "name": "web-1",
  "fqdn": "example",
  "type": "micro",
  "value": "example",
  "ttl": 1,
  "priority": 1,
  "managed": "example"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="UpdateDNSRecord"></a>

## UpdateDNSRecord

Change a record.

### Request

```
PUT https://api.vdrtech.ai/v1/dns/zones/{id}/records/{record}
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes |  |
| `record` | path | integer | yes |  |
| `name` | body | string | yes |  |
| `type` | body | string | yes |  |
| `value` | body | string | yes |  |
| `ttl` | body | integer | no |  |
| `priority` | body | integer | no |  |

### Examples

```
# Command line
vdr dns update-dns-record --id 001 --record 1 --name web-1 --type micro --value example

// Go SDK
out, err := c.Dns.UpdateDNSRecord(ctx, &vdr.UpdateDNSRecordInput{ID: "001", RecordID: 1, Name: "web-1", Type: "micro", Value: "example"})
```

```
PUT /v1/dns/zones/001/records/1 HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
Content-Type: application/json

{
  "name": "web-1",
  "type": "micro",
  "value": "example",
  "ttl": 1,
  "priority": 1
}
```

### Answer

`200 OK`, a [DNSRecord](#obj-DNSRecord) object:

```
{
  "id": 7,
  "name": "web-1",
  "fqdn": "example",
  "type": "micro",
  "value": "example",
  "ttl": 1,
  "priority": 1,
  "managed": "example"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="DeleteDNSRecord"></a>

## DeleteDNSRecord

Delete a record.

### Request

```
DELETE https://api.vdrtech.ai/v1/dns/zones/{id}/records/{record}
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes |  |
| `record` | path | integer | yes |  |

### Examples

```
# Command line
vdr dns delete-dns-record --id 001 --record 1

// Go SDK
err := c.Dns.DeleteDNSRecord(ctx, &vdr.DNSRecordRef{ID: "001", RecordID: 1})
```

```
DELETE /v1/dns/zones/001/records/1 HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`204 No Content`, no body.

Errors: see [errors and limits](api-errors.md).

<a id="ImportDNSZone"></a>

## ImportDNSZone

Add the records of a zone file.

### Request

```
POST https://api.vdrtech.ai/v1/dns/zones/{id}/import
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes |  |
| `zone_file` | body | string | yes | Records in BIND form, as other DNS providers export them. |

### Examples

```
# Command line
vdr dns import-dns-zone --id 001 --zone-file example

// Go SDK
out, err := c.Dns.ImportDNSZone(ctx, &vdr.ImportDNSZoneInput{ID: "001", ZoneFile: "example"})
```

```
POST /v1/dns/zones/001/import HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
Content-Type: application/json

{
  "zone_file": "example"
}
```

### Answer

`200 OK`, a [DNSImportResult](#obj-DNSImportResult) object:

```
{
  "added": 1,
  "skipped": [
    "203.0.113.0/24"
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="ExportDNSZone"></a>

## ExportDNSZone

The domain as a zone file.

### Request

```
GET https://api.vdrtech.ai/v1/dns/zones/{id}/export
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The resource ID or the numeric ID. |

### Examples

```
# Command line
vdr dns export-dns-zone --id 001

// Go SDK
out, err := c.Dns.ExportDNSZone(ctx, &vdr.IDInput{ID: "001"})
```

```
GET /v1/dns/zones/001/export HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [DNSZoneFile](#obj-DNSZoneFile) object:

```
{
  "zone_file": "example"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="objects"></a>

## Objects

<a id="obj-DNSZoneList"></a>

### DNSZoneList

| Field | Type | Description |
|---|---|---|
| `items` | array of [DNSZone](#obj-DNSZone) |  |

<a id="obj-DNSZone"></a>

### DNSZone

| Field | Type | Description |
|---|---|---|
| `id` | string | The resource ID (dnsz-…). |
| `name` | string |  |
| `status` | string | pending (the registrar does not point to the name servers yet) or active. |
| `note` | string | What the last check found, when there is something to do. |
| `name_servers` | array of string | Set these at your registrar. |
| `serial` | integer | The SOA serial. It goes up with every change. |
| `records` | integer |  |
| `subscription_id` | integer or null |  |
| `checked_at` | time or null |  |
| `active_at` | time or null |  |
| `created_at` | time |  |
| `dnssec` | string | off, waiting (add the DS at the registrar), secure, or wrong (the registrar has another DS). |
| `ds` | string | The DS record for the registrar: key tag, algorithm (13), digest type (2), digest. |
| `dnskey` | string | The zone's key, for registrars that ask for it instead of the DS. |

<a id="obj-DNSRecordList"></a>

### DNSRecordList

| Field | Type | Description |
|---|---|---|
| `items` | array of [DNSRecord](#obj-DNSRecord) |  |

<a id="obj-DNSRecord"></a>

### DNSRecord

| Field | Type | Description |
|---|---|---|
| `id` | integer |  |
| `name` | string | Relative to the domain; @ is the domain itself, * a wildcard. |
| `fqdn` | string |  |
| `type` | string | A, AAAA, CNAME, MX, TXT, SRV, CAA or NS. |
| `value` | string | SRV: weight port target. CAA: flags tag "value". |
| `ttl` | integer | 60 to 86400 seconds. |
| `priority` | integer | MX and SRV. |
| `managed` | string | public_access or container_apps: the platform keeps this record; it cannot be changed here. |

<a id="obj-DNSImportResult"></a>

### DNSImportResult

| Field | Type | Description |
|---|---|---|
| `added` | integer |  |
| `skipped` | array of string | Each skipped line and why. |

<a id="obj-DNSZoneFile"></a>

### DNSZoneFile

| Field | Type | Description |
|---|---|---|
| `zone_file` | string |  |

---

Generated from the API model of the VDR Tech platform. The same pages are at https://vdrtech.ai/docs/api-dns/.
