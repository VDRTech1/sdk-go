# AI gateway API

The operations of this service, with their parameters, examples and answers. Read the [authentication guide](api-authentication.md) first.

<a id="operations"></a>

## Operations

Gateways that replace personal data in prompts to AI sites, their settings and events. SDK: `c.AIGateway` · CLI: `vdr aigateway` · HTTP: `https://api.vdrtech.ai/v1/aigateway/`

| Operation | Request | Description |
|---|---|---|
| [`ListAIGateways`](#ListAIGateways) | `GET /v1/aigateway/gateways` | The gateways. |
| [`GetAIGateway`](#GetAIGateway) | `GET /v1/aigateway/gateways/{id}` | One gateway. |
| [`ListAIGatewayClients`](#ListAIGatewayClients) | `GET /v1/aigateway/gateways/{id}/clients` | What the gateway saw from each client since it started: connections inspected, tunnelled and refused, requests seen and recorded, events dropped. Gateway 1.11.0 and later. |
| [`CreateAIGateway`](#CreateAIGateway) | `POST /v1/aigateway/gateways` | Add a gateway. Its server is made in your network; it is ready in about 5 minutes. |
| [`DeleteAIGateway`](#DeleteAIGateway) | `DELETE /v1/aigateway/gateways/{id}` | Delete a gateway and its server. |
| [`GetAIGatewayCA`](#GetAIGatewayCA) | `GET /v1/aigateway/gateways/{id}/ca` | The gateway's CA certificate. |
| [`GetAISettings`](#GetAISettings) | `GET /v1/aigateway/settings` | The organisation's gateway settings. |
| [`UpdateAISettings`](#UpdateAISettings) | `PATCH /v1/aigateway/settings` | Change the settings (fields left out stay). The gateways take the change within a minute. |
| [`ListAIEvents`](#ListAIEvents) | `GET /v1/aigateway/events` | The newest events of the gateways. All the filters given apply together; next_cursor gets the next page. |
| [`GetAIEventFacets`](#GetAIEventFacets) | `GET /v1/aigateway/event-facets` | The values of each filter dimension, with how many events have each one, for the events the same filters let through (commas and exclude_ filters as in ListAIEvents; limit and cursor do not apply). |
| [`GetAIEventHistogram`](#GetAIEventHistogram) | `GET /v1/aigateway/event-histogram` | The events the filters let through, counted by decision in equal time slots over the filter's window (the same filters as ListAIEvents; limit and cursor do not apply). |
| [`GetAIEventGroups`](#GetAIEventGroups) | `GET /v1/aigateway/event-groups` | The events the filters let through, counted by decision for each value of one dimension (by), the largest first (the same filters as ListAIEvents). |
| [`GetAIEvent`](#GetAIEvent) | `GET /v1/aigateway/events/{id}` | One event with each value acted on (type, action, token, where) and its timing. Values are never recorded. |
| [`ListAIClientLabels`](#ListAIClientLabels) | `GET /v1/aigateway/client-labels` | Your labels for client addresses. |
| [`SetAIClientLabel`](#SetAIClientLabel) | `PUT /v1/aigateway/client-labels` | Label a client address. Events that arrive later carry the label, unless the address is a Zero Trust Access device or a cloud resource (the platform names those). |
| [`DeleteAIClientLabel`](#DeleteAIClientLabel) | `DELETE /v1/aigateway/client-labels/{address}` | Remove the label of an address. |
| [`ListAIClientPolicies`](#ListAIClientPolicies) | `GET /v1/aigateway/client-policies` | Data protection rules for chosen people, groups, devices, resources and addresses. |
| [`SetAIClientPolicy`](#SetAIClientPolicy) | `PUT /v1/aigateway/client-policies` | Add or change the rule of one subject. It wins over the organisation's settings; the strictest of several matching rules wins. The gateways take it within a minute. |
| [`DeleteAIClientPolicy`](#DeleteAIClientPolicy) | `DELETE /v1/aigateway/client-policies/{id}` | Remove a rule. |
| [`ListAIDestinations`](#ListAIDestinations) | `GET /v1/aigateway/destinations` | The platform's AI destination catalogue: each provider, its host names, whether you inspect or block it, and how often it was seen (30 days), with the providers seen but not chosen. |
| [`SetAIDestinations`](#SetAIDestinations) | `PUT /v1/aigateway/destinations` | Choose the catalogue providers to inspect and to block (each a whole list; left out: unchanged). Your own host names stay. Each change is in the audit trail. |
| [`GetAIEventStats`](#GetAIEventStats) | `GET /v1/aigateway/event-stats` | Event totals grouped by day, decision, type, site or client (agent report #17). |
| [`GetAIInventory`](#GetAIInventory) | `GET /v1/aigateway/inventory` | The organisation's AI assets: gateways, model servers, clients seen, labels, rules and API keys used by agents, with their owners (agent report #17). |
| [`ListAIAuditTrail`](#ListAIAuditTrail) | `GET /v1/aigateway/audit` | Changes to the AI gateways, their settings, rules and labels: who, when, what. Each entry carries the hash of the platform's audit chain. |
| [`GetAIFrameworkMapping`](#GetAIFrameworkMapping) | `GET /v1/aigateway/frameworks` | The organisation's AI controls judged against OWASP Top 10 for LLM Applications 2025, MITRE ATLAS and ISO/IEC 42001 Annex A, from the platform's own records, with the evidence behind each finding (agent report #17). |
| [`GetAIReportSchedule`](#GetAIReportSchedule) | `GET /v1/aigateway/report-schedule` | The monthly AI compliance report: recipients, state and the last period sent. It needs Security (Server Monitoring). |
| [`SetAIReportSchedule`](#SetAIReportSchedule) | `PUT /v1/aigateway/report-schedule` | Turn the monthly AI compliance report on or off and set its recipients. Security emails it, signed, after 06:00 UTC on the 1st of each month. |
| [`ListAIModelServers`](#ListAIModelServers) | `GET /v1/aigateway/model-servers` | The platform's model servers (AI access): address, models and state. Your resources call them directly; no gateway is needed. |

<a id="ListAIGateways"></a>

## ListAIGateways

The gateways.

### Request

```
GET https://api.vdrtech.ai/v1/aigateway/gateways
```

### Examples

```
# Command line
vdr aigateway list-ai-gateways

// Go SDK
out, err := c.AIGateway.ListAIGateways(ctx)
```

```
GET /v1/aigateway/gateways HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, an [AIGatewayList](#obj-AIGatewayList) object:

```
{
  "items": [
    {
      "id": "aig-3f9a2c7d1e04",
      "name": "web-1",
      "status": "running",
      "error": "",
      "region": "fr1",
      "address": "10.145.0.10",
      "proxy_file": "example",
      "version": "1.9.1",
      "ocr": "example",
      "seen_at": "2026-11-27T10:15:00Z",
      "created_at": "2026-11-27T10:15:00Z"
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="GetAIGateway"></a>

## GetAIGateway

One gateway.

### Request

```
GET https://api.vdrtech.ai/v1/aigateway/gateways/{id}
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The resource ID or the numeric ID. |

### Examples

```
# Command line
vdr aigateway get-ai-gateway --id aig-3f9a2c7d1e04

// Go SDK
out, err := c.AIGateway.GetAIGateway(ctx, &vdr.IDInput{ID: "aig-3f9a2c7d1e04"})
```

```
GET /v1/aigateway/gateways/aig-3f9a2c7d1e04 HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, an [AIGateway](#obj-AIGateway) object:

```
{
  "id": "aig-3f9a2c7d1e04",
  "name": "web-1",
  "status": "running",
  "error": "",
  "region": "fr1",
  "address": "10.145.0.10",
  "proxy_file": "example",
  "version": "1.9.1",
  "ocr": "example",
  "seen_at": "2026-11-27T10:15:00Z",
  "created_at": "2026-11-27T10:15:00Z"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="ListAIGatewayClients"></a>

## ListAIGatewayClients

What the gateway saw from each client since it started: connections inspected, tunnelled and refused, requests seen and recorded, events dropped. Gateway 1.11.0 and later.

### Request

```
GET https://api.vdrtech.ai/v1/aigateway/gateways/{id}/clients
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The resource ID or the numeric ID. |

### Examples

```
# Command line
vdr aigateway list-ai-gateway-clients --id aig-3f9a2c7d1e04

// Go SDK
out, err := c.AIGateway.ListAIGatewayClients(ctx, &vdr.IDInput{ID: "aig-3f9a2c7d1e04"})
```

```
GET /v1/aigateway/gateways/aig-3f9a2c7d1e04/clients HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, an [AIGatewayClientList](#obj-AIGatewayClientList) object:

```
{
  "items": [
    {
      "client": "example",
      "started_at": "2026-11-27T10:15:00Z",
      "connects_inspected": 1,
      "connects_tunnelled": 1,
      "connects_refused": 1,
      "plain_http": 1,
      "requests_seen": 1,
      "requests_recorded": 1,
      "events_dropped": 1,
      "last_seen": "2026-11-27T10:15:00Z",
      "reported_at": "2026-11-27T10:15:00Z"
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="CreateAIGateway"></a>

## CreateAIGateway

Add a gateway. Its server is made in your network; it is ready in about 5 minutes.

The work continues after the answer. Read the resource until its status changes, or use `--wait` in the command line and the waiters of the SDK.

### Request

```
POST https://api.vdrtech.ai/v1/aigateway/gateways
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `name` | body | string | yes | 2 to 60 characters, unique in the organisation. |

### Examples

```
# Command line
vdr aigateway create-ai-gateway --name web-1 --wait

// Go SDK
out, err := c.AIGateway.CreateAIGateway(ctx, &vdr.CreateAIGatewayInput{Name: "web-1"})
```

```
POST /v1/aigateway/gateways HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
Content-Type: application/json

{
  "name": "web-1"
}
```

### Answer

`202 Accepted`, an [AIGateway](#obj-AIGateway) object:

```
{
  "id": "aig-3f9a2c7d1e04",
  "name": "web-1",
  "status": "running",
  "error": "",
  "region": "fr1",
  "address": "10.145.0.10",
  "proxy_file": "example",
  "version": "1.9.1",
  "ocr": "example",
  "seen_at": "2026-11-27T10:15:00Z",
  "created_at": "2026-11-27T10:15:00Z"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="DeleteAIGateway"></a>

## DeleteAIGateway

Delete a gateway and its server.

### Request

```
DELETE https://api.vdrtech.ai/v1/aigateway/gateways/{id}
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The resource ID or the numeric ID. |

### Examples

```
# Command line
vdr aigateway delete-ai-gateway --id aig-3f9a2c7d1e04

// Go SDK
err := c.AIGateway.DeleteAIGateway(ctx, &vdr.IDInput{ID: "aig-3f9a2c7d1e04"})
```

```
DELETE /v1/aigateway/gateways/aig-3f9a2c7d1e04 HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`204 No Content`, no body.

Errors: see [errors and limits](api-errors.md).

<a id="GetAIGatewayCA"></a>

## GetAIGatewayCA

The gateway's CA certificate.

### Request

```
GET https://api.vdrtech.ai/v1/aigateway/gateways/{id}/ca
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The resource ID or the numeric ID. |

### Examples

```
# Command line
vdr aigateway get-ai-gateway-ca --id aig-3f9a2c7d1e04

// Go SDK
out, err := c.AIGateway.GetAIGatewayCA(ctx, &vdr.IDInput{ID: "aig-3f9a2c7d1e04"})
```

```
GET /v1/aigateway/gateways/aig-3f9a2c7d1e04/ca HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, an [AIGatewayCA](#obj-AIGatewayCA) object:

```
{
  "pem": "example"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="GetAISettings"></a>

## GetAISettings

The organisation's gateway settings.

### Request

```
GET https://api.vdrtech.ai/v1/aigateway/settings
```

### Examples

```
# Command line
vdr aigateway get-ai-settings

// Go SDK
out, err := c.AIGateway.GetAISettings(ctx)
```

```
GET /v1/aigateway/settings HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, an [AISettings](#obj-AISettings) object:

```
{
  "destinations": [
    "203.0.113.0/24"
  ],
  "blocked": [
    "203.0.113.0/24"
  ],
  "detectors": [
    "203.0.113.0/24"
  ],
  "terms": [
    "203.0.113.0/24"
  ],
  "patterns": [
    {
      "kind": "cloud",
      "pattern": "example"
    }
  ],
  "detector_kinds": [
    "203.0.113.0/24"
  ],
  "categories": [
    {
      "key": "micro",
      "label": "Sovereign Micro",
      "description": "Production workloads",
      "action": "example"
    }
  ],
  "types": [
    {
      "kind": "cloud",
      "label": "Sovereign Micro",
      "category": "example",
      "on": true,
      "action": "example",
      "needs_context": true,
      "context_optional": true
    }
  ],
  "exceptions": [
    "203.0.113.0/24"
  ],
  "exclusions": [
    {
      "host": "www.example.com",
      "field": "example",
      "kind": "cloud"
    }
  ],
  "require_context": [
    "203.0.113.0/24"
  ],
  "answer_scan": "example",
  "documents": "example",
  "unreadable_files": "example",
  "unreadable_hosts": [
    "203.0.113.0/24"
  ],
  "images": "example",
  "enforcement": "example"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="UpdateAISettings"></a>

## UpdateAISettings

Change the settings (fields left out stay). The gateways take the change within a minute.

### Request

```
PATCH https://api.vdrtech.ai/v1/aigateway/settings
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `destinations` | body | array of string or null | no | At most 200. |
| `blocked` | body | array of string or null | no | At most 200. |
| `detectors` | body | array of string or null | no |  |
| `terms` | body | array of string or null | no | At most 1,000. |
| `patterns` | body | array of AIPattern or null | no | At most 50. |
| `types_on` | body | object of boolean or null | no | Types to turn on or off, by kind (types left out stay). |
| `actions` | body | object of string or null | no | The whole action list: category key or kind → action. An empty value is the default. |
| `exceptions` | body | array of string or null | no | At most 500. |
| `exclusions` | body | array of AIExclusion or null | no | The whole list; at most 100. |
| `answer_scan` | body | string or null | no | default, log, redact or off. |
| `require_context` | body | array of string or null | no | The whole list of types that count only near their context words. Only types with context_optional true. |
| `documents` | body | string or null | no | block, tokenise or log. |
| `unreadable_files` | body | string or null | no | log or block. |
| `unreadable_hosts` | body | array of string or null | no | At most 200. |
| `images` | body | string or null | no | block, tokenise or log. |
| `enforcement` | body | string or null | no | off, log or block. |

### Examples

```
# Command line
vdr aigateway update-ai-settings

// Go SDK
out, err := c.AIGateway.UpdateAISettings(ctx, &vdr.UpdateAISettingsInput{})
```

```
PATCH /v1/aigateway/settings HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
Content-Type: application/json

{
  "destinations": [
    "203.0.113.0/24"
  ],
  "blocked": [
    "203.0.113.0/24"
  ],
  "detectors": [
    "203.0.113.0/24"
  ],
  "terms": [
    "203.0.113.0/24"
  ],
  "patterns": [
    {
      "kind": "cloud",
      "pattern": "example"
    }
  ],
  "types_on": {
    "key": "value"
  },
  "actions": {
    "key": "value"
  },
  "exceptions": [
    "203.0.113.0/24"
  ],
  "exclusions": [
    {
      "host": "www.example.com",
      "field": "example",
      "kind": "cloud"
    }
  ],
  "answer_scan": "example",
  "require_context": [
    "203.0.113.0/24"
  ],
  "documents": "example",
  "unreadable_files": "example",
  "unreadable_hosts": [
    "203.0.113.0/24"
  ],
  "images": "example",
  "enforcement": "example"
}
```

### Answer

`200 OK`, an [AISettings](#obj-AISettings) object:

```
{
  "destinations": [
    "203.0.113.0/24"
  ],
  "blocked": [
    "203.0.113.0/24"
  ],
  "detectors": [
    "203.0.113.0/24"
  ],
  "terms": [
    "203.0.113.0/24"
  ],
  "patterns": [
    {
      "kind": "cloud",
      "pattern": "example"
    }
  ],
  "detector_kinds": [
    "203.0.113.0/24"
  ],
  "categories": [
    {
      "key": "micro",
      "label": "Sovereign Micro",
      "description": "Production workloads",
      "action": "example"
    }
  ],
  "types": [
    {
      "kind": "cloud",
      "label": "Sovereign Micro",
      "category": "example",
      "on": true,
      "action": "example",
      "needs_context": true,
      "context_optional": true
    }
  ],
  "exceptions": [
    "203.0.113.0/24"
  ],
  "exclusions": [
    {
      "host": "www.example.com",
      "field": "example",
      "kind": "cloud"
    }
  ],
  "require_context": [
    "203.0.113.0/24"
  ],
  "answer_scan": "example",
  "documents": "example",
  "unreadable_files": "example",
  "unreadable_hosts": [
    "203.0.113.0/24"
  ],
  "images": "example",
  "enforcement": "example"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="ListAIEvents"></a>

## ListAIEvents

The newest events of the gateways. All the filters given apply together; next_cursor gets the next page.

### Request

```
GET https://api.vdrtech.ai/v1/aigateway/events
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `limit` | query | integer | no | 1 to 1,000; default 200. The newest first. |
| `cursor` | query | string | no | next_cursor of the previous page: the events older than that page. |
| `q` | query | string | no | The filter as text, as the console's query bar writes it: name:value for each filter, a minus to exclude, commas for several values, double quotes around a value with spaces. For example: site:api.openai.com decision:refused -type:EMAIL time:24h. It adds to the other parameters. |
| `sort` | query | string | no | The column to sort on: time (default), host, client, device, person, decision, tokenised, status, req_type or path. Sorts other than time page with next_cursor too, up to 10,000 events. |
| `order` | query | string | no | asc or desc. Default: desc for time and tokenised, asc for the others. |
| `by` | query | string | no | GetAIEventGroups only: the dimension to group on: host, client, person, device, decision, kind, category, req_type, req_encoding, answer_type or path. |
| `host` | query | string | no | Only these AI sites: one name, or several separated by commas. |
| `exclude_host` | query | string | no | Not these AI sites (commas). |
| `client` | query | string | no | Only these device addresses (commas). |
| `exclude_client` | query | string | no | Not these device addresses (commas). |
| `person` | query | string | no | Only clients whose person contains one of these texts (commas, any case). |
| `exclude_person` | query | string | no | Not clients whose person contains one of these texts (commas, any case). |
| `device` | query | string | no | Only clients whose name contains one of these texts (commas, any case). |
| `exclude_device` | query | string | no | Not clients whose name contains one of these texts (commas, any case). |
| `kind` | query | string | no | Only events that found one of these types (commas): CARD, EMAIL… |
| `exclude_kind` | query | string | no | Not events that found one of these types (commas). |
| `category` | query | string | no | Only events that found a type of one of these categories (commas). |
| `exclude_category` | query | string | no | Not events that found a type of one of these categories (commas). |
| `decision` | query | string | no | Only these decisions (commas): tokenised, passed, blocked. |
| `exclude_decision` | query | string | no | Not these decisions (commas). |
| `path` | query | string | no | Only requests whose path starts with this text (for example /v1/chat). |
| `day` | query | string | no | Only this day, YYYY-MM-DD (UTC). |
| `since` | query | string | no | Only the last 1h, 24h, 1d, 7d, 14d or 30d. |
| `from` | query | string | no | Only events at or after this time: RFC 3339, YYYY-MM-DDTHH:MM (UTC) or YYYY-MM-DD. |
| `to` | query | string | no | Only events before this time, in the same forms as from. |
| `found` | query | string | no | found: the request or the answer had a value of a detected type; clean: neither had one. |
| `with_data` | query | boolean | no | true: only events that replaced values. |
| `req_type` | query | string | no | Only these request body types (commas), for example application/json. Gateway 1.11.0 and later. |
| `exclude_req_type` | query | string | no | Not these request body types (commas). Gateway 1.11.0 and later. |
| `req_encoding` | query | string | no | Only these request content encodings (commas), for example gzip. Gateway 1.11.0 and later. |
| `exclude_req_encoding` | query | string | no | Not these request content encodings (commas). Gateway 1.11.0 and later. |
| `answer_type` | query | string | no | Only these answer body types (commas), for example text/event-stream. Gateway 1.11.0 and later. |
| `exclude_answer_type` | query | string | no | Not these answer body types (commas). Gateway 1.11.0 and later. |

### Examples

```
# Command line
vdr aigateway list-ai-events

// Go SDK
out, err := c.AIGateway.ListAIEvents(ctx, &vdr.ListAIEventsInput{})
```

```
GET /v1/aigateway/events HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, an [AIEventList](#obj-AIEventList) object:

```
{
  "items": [
    {
      "id": 7,
      "at": "2026-11-27T10:15:00Z",
      "gateway": "example",
      "client": "example",
      "client_kind": "example",
      "client_name": "example",
      "client_person": "example",
      "host": "www.example.com",
      "method": "example",
      "path": "/",
      "decision": "example",
      "monitor": true,
      "found": {
        "key": "value"
      },
      "hidden": {
        "key": "value"
      },
      "tokenised": 1,
      "status": 1,
      "req_bytes": 1,
      "ms": 1,
      "inspect_ms": 1,
      "upstream_ms": 1,
      "matches": [
        {
          "kind": null,
          "category": null,
          "action": null,
          "token": null,
          "excluded": null,
          "file": null,
          "unreadable": null,
          "ocr": null,
          "words": null,
          "field": null,
          "start": null,
          "end": null
        }
      ],
      "matches_cut": true,
      "detail_recorded": true,
      "answer": {
        "mode": "terminate",
        "found": {
          "key": "value"
        },
        "redacted": 1,
        "matches": [
          null
        ],
        "cut": true
      },
      "req_type": "example",
      "req_encoding": "example",
      "answer_type": "example"
    }
  ],
  "next_cursor": "example"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="GetAIEventFacets"></a>

## GetAIEventFacets

The values of each filter dimension, with how many events have each one, for the events the same filters let through (commas and exclude_ filters as in ListAIEvents; limit and cursor do not apply).

### Request

```
GET https://api.vdrtech.ai/v1/aigateway/event-facets
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `limit` | query | integer | no | 1 to 1,000; default 200. The newest first. |
| `cursor` | query | string | no | next_cursor of the previous page: the events older than that page. |
| `q` | query | string | no | The filter as text, as the console's query bar writes it: name:value for each filter, a minus to exclude, commas for several values, double quotes around a value with spaces. For example: site:api.openai.com decision:refused -type:EMAIL time:24h. It adds to the other parameters. |
| `sort` | query | string | no | The column to sort on: time (default), host, client, device, person, decision, tokenised, status, req_type or path. Sorts other than time page with next_cursor too, up to 10,000 events. |
| `order` | query | string | no | asc or desc. Default: desc for time and tokenised, asc for the others. |
| `by` | query | string | no | GetAIEventGroups only: the dimension to group on: host, client, person, device, decision, kind, category, req_type, req_encoding, answer_type or path. |
| `host` | query | string | no | Only these AI sites: one name, or several separated by commas. |
| `exclude_host` | query | string | no | Not these AI sites (commas). |
| `client` | query | string | no | Only these device addresses (commas). |
| `exclude_client` | query | string | no | Not these device addresses (commas). |
| `person` | query | string | no | Only clients whose person contains one of these texts (commas, any case). |
| `exclude_person` | query | string | no | Not clients whose person contains one of these texts (commas, any case). |
| `device` | query | string | no | Only clients whose name contains one of these texts (commas, any case). |
| `exclude_device` | query | string | no | Not clients whose name contains one of these texts (commas, any case). |
| `kind` | query | string | no | Only events that found one of these types (commas): CARD, EMAIL… |
| `exclude_kind` | query | string | no | Not events that found one of these types (commas). |
| `category` | query | string | no | Only events that found a type of one of these categories (commas). |
| `exclude_category` | query | string | no | Not events that found a type of one of these categories (commas). |
| `decision` | query | string | no | Only these decisions (commas): tokenised, passed, blocked. |
| `exclude_decision` | query | string | no | Not these decisions (commas). |
| `path` | query | string | no | Only requests whose path starts with this text (for example /v1/chat). |
| `day` | query | string | no | Only this day, YYYY-MM-DD (UTC). |
| `since` | query | string | no | Only the last 1h, 24h, 1d, 7d, 14d or 30d. |
| `from` | query | string | no | Only events at or after this time: RFC 3339, YYYY-MM-DDTHH:MM (UTC) or YYYY-MM-DD. |
| `to` | query | string | no | Only events before this time, in the same forms as from. |
| `found` | query | string | no | found: the request or the answer had a value of a detected type; clean: neither had one. |
| `with_data` | query | boolean | no | true: only events that replaced values. |
| `req_type` | query | string | no | Only these request body types (commas), for example application/json. Gateway 1.11.0 and later. |
| `exclude_req_type` | query | string | no | Not these request body types (commas). Gateway 1.11.0 and later. |
| `req_encoding` | query | string | no | Only these request content encodings (commas), for example gzip. Gateway 1.11.0 and later. |
| `exclude_req_encoding` | query | string | no | Not these request content encodings (commas). Gateway 1.11.0 and later. |
| `answer_type` | query | string | no | Only these answer body types (commas), for example text/event-stream. Gateway 1.11.0 and later. |
| `exclude_answer_type` | query | string | no | Not these answer body types (commas). Gateway 1.11.0 and later. |

### Examples

```
# Command line
vdr aigateway get-ai-event-facets

// Go SDK
out, err := c.AIGateway.GetAIEventFacets(ctx, &vdr.ListAIEventsInput{})
```

```
GET /v1/aigateway/event-facets HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, an [AIEventFacets](#obj-AIEventFacets) object:

```
{
  "host": [
    {
      "value": "example",
      "count": 1
    }
  ],
  "client": [
    {
      "value": "example",
      "count": 1
    }
  ],
  "person": [
    {
      "value": "example",
      "count": 1
    }
  ],
  "device": [
    {
      "value": "example",
      "count": 1
    }
  ],
  "kind": [
    {
      "value": "example",
      "count": 1
    }
  ],
  "category": [
    {
      "value": "example",
      "count": 1
    }
  ],
  "decision": [
    {
      "value": "example",
      "count": 1
    }
  ],
  "req_type": [
    {
      "value": "example",
      "count": 1
    }
  ],
  "req_encoding": [
    {
      "value": "example",
      "count": 1
    }
  ],
  "answer_type": [
    {
      "value": "example",
      "count": 1
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="GetAIEventHistogram"></a>

## GetAIEventHistogram

The events the filters let through, counted by decision in equal time slots over the filter's window (the same filters as ListAIEvents; limit and cursor do not apply).

### Request

```
GET https://api.vdrtech.ai/v1/aigateway/event-histogram
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `limit` | query | integer | no | 1 to 1,000; default 200. The newest first. |
| `cursor` | query | string | no | next_cursor of the previous page: the events older than that page. |
| `q` | query | string | no | The filter as text, as the console's query bar writes it: name:value for each filter, a minus to exclude, commas for several values, double quotes around a value with spaces. For example: site:api.openai.com decision:refused -type:EMAIL time:24h. It adds to the other parameters. |
| `sort` | query | string | no | The column to sort on: time (default), host, client, device, person, decision, tokenised, status, req_type or path. Sorts other than time page with next_cursor too, up to 10,000 events. |
| `order` | query | string | no | asc or desc. Default: desc for time and tokenised, asc for the others. |
| `by` | query | string | no | GetAIEventGroups only: the dimension to group on: host, client, person, device, decision, kind, category, req_type, req_encoding, answer_type or path. |
| `host` | query | string | no | Only these AI sites: one name, or several separated by commas. |
| `exclude_host` | query | string | no | Not these AI sites (commas). |
| `client` | query | string | no | Only these device addresses (commas). |
| `exclude_client` | query | string | no | Not these device addresses (commas). |
| `person` | query | string | no | Only clients whose person contains one of these texts (commas, any case). |
| `exclude_person` | query | string | no | Not clients whose person contains one of these texts (commas, any case). |
| `device` | query | string | no | Only clients whose name contains one of these texts (commas, any case). |
| `exclude_device` | query | string | no | Not clients whose name contains one of these texts (commas, any case). |
| `kind` | query | string | no | Only events that found one of these types (commas): CARD, EMAIL… |
| `exclude_kind` | query | string | no | Not events that found one of these types (commas). |
| `category` | query | string | no | Only events that found a type of one of these categories (commas). |
| `exclude_category` | query | string | no | Not events that found a type of one of these categories (commas). |
| `decision` | query | string | no | Only these decisions (commas): tokenised, passed, blocked. |
| `exclude_decision` | query | string | no | Not these decisions (commas). |
| `path` | query | string | no | Only requests whose path starts with this text (for example /v1/chat). |
| `day` | query | string | no | Only this day, YYYY-MM-DD (UTC). |
| `since` | query | string | no | Only the last 1h, 24h, 1d, 7d, 14d or 30d. |
| `from` | query | string | no | Only events at or after this time: RFC 3339, YYYY-MM-DDTHH:MM (UTC) or YYYY-MM-DD. |
| `to` | query | string | no | Only events before this time, in the same forms as from. |
| `found` | query | string | no | found: the request or the answer had a value of a detected type; clean: neither had one. |
| `with_data` | query | boolean | no | true: only events that replaced values. |
| `req_type` | query | string | no | Only these request body types (commas), for example application/json. Gateway 1.11.0 and later. |
| `exclude_req_type` | query | string | no | Not these request body types (commas). Gateway 1.11.0 and later. |
| `req_encoding` | query | string | no | Only these request content encodings (commas), for example gzip. Gateway 1.11.0 and later. |
| `exclude_req_encoding` | query | string | no | Not these request content encodings (commas). Gateway 1.11.0 and later. |
| `answer_type` | query | string | no | Only these answer body types (commas), for example text/event-stream. Gateway 1.11.0 and later. |
| `exclude_answer_type` | query | string | no | Not these answer body types (commas). Gateway 1.11.0 and later. |

### Examples

```
# Command line
vdr aigateway get-ai-event-histogram

// Go SDK
out, err := c.AIGateway.GetAIEventHistogram(ctx, &vdr.ListAIEventsInput{})
```

```
GET /v1/aigateway/event-histogram HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, an [AIEventHistogram](#obj-AIEventHistogram) object:

```
{
  "from": "2026-11-27T10:15:00Z",
  "to": "2026-11-27T10:15:00Z",
  "bucket_seconds": 1,
  "buckets": [
    {
      "start": "2026-11-27T10:15:00Z",
      "passed": 1,
      "tokenised": 1,
      "blocked": 12,
      "other": 1
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="GetAIEventGroups"></a>

## GetAIEventGroups

The events the filters let through, counted by decision for each value of one dimension (by), the largest first (the same filters as ListAIEvents).

### Request

```
GET https://api.vdrtech.ai/v1/aigateway/event-groups
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `limit` | query | integer | no | 1 to 1,000; default 200. The newest first. |
| `cursor` | query | string | no | next_cursor of the previous page: the events older than that page. |
| `q` | query | string | no | The filter as text, as the console's query bar writes it: name:value for each filter, a minus to exclude, commas for several values, double quotes around a value with spaces. For example: site:api.openai.com decision:refused -type:EMAIL time:24h. It adds to the other parameters. |
| `sort` | query | string | no | The column to sort on: time (default), host, client, device, person, decision, tokenised, status, req_type or path. Sorts other than time page with next_cursor too, up to 10,000 events. |
| `order` | query | string | no | asc or desc. Default: desc for time and tokenised, asc for the others. |
| `by` | query | string | no | GetAIEventGroups only: the dimension to group on: host, client, person, device, decision, kind, category, req_type, req_encoding, answer_type or path. |
| `host` | query | string | no | Only these AI sites: one name, or several separated by commas. |
| `exclude_host` | query | string | no | Not these AI sites (commas). |
| `client` | query | string | no | Only these device addresses (commas). |
| `exclude_client` | query | string | no | Not these device addresses (commas). |
| `person` | query | string | no | Only clients whose person contains one of these texts (commas, any case). |
| `exclude_person` | query | string | no | Not clients whose person contains one of these texts (commas, any case). |
| `device` | query | string | no | Only clients whose name contains one of these texts (commas, any case). |
| `exclude_device` | query | string | no | Not clients whose name contains one of these texts (commas, any case). |
| `kind` | query | string | no | Only events that found one of these types (commas): CARD, EMAIL… |
| `exclude_kind` | query | string | no | Not events that found one of these types (commas). |
| `category` | query | string | no | Only events that found a type of one of these categories (commas). |
| `exclude_category` | query | string | no | Not events that found a type of one of these categories (commas). |
| `decision` | query | string | no | Only these decisions (commas): tokenised, passed, blocked. |
| `exclude_decision` | query | string | no | Not these decisions (commas). |
| `path` | query | string | no | Only requests whose path starts with this text (for example /v1/chat). |
| `day` | query | string | no | Only this day, YYYY-MM-DD (UTC). |
| `since` | query | string | no | Only the last 1h, 24h, 1d, 7d, 14d or 30d. |
| `from` | query | string | no | Only events at or after this time: RFC 3339, YYYY-MM-DDTHH:MM (UTC) or YYYY-MM-DD. |
| `to` | query | string | no | Only events before this time, in the same forms as from. |
| `found` | query | string | no | found: the request or the answer had a value of a detected type; clean: neither had one. |
| `with_data` | query | boolean | no | true: only events that replaced values. |
| `req_type` | query | string | no | Only these request body types (commas), for example application/json. Gateway 1.11.0 and later. |
| `exclude_req_type` | query | string | no | Not these request body types (commas). Gateway 1.11.0 and later. |
| `req_encoding` | query | string | no | Only these request content encodings (commas), for example gzip. Gateway 1.11.0 and later. |
| `exclude_req_encoding` | query | string | no | Not these request content encodings (commas). Gateway 1.11.0 and later. |
| `answer_type` | query | string | no | Only these answer body types (commas), for example text/event-stream. Gateway 1.11.0 and later. |
| `exclude_answer_type` | query | string | no | Not these answer body types (commas). Gateway 1.11.0 and later. |

### Examples

```
# Command line
vdr aigateway get-ai-event-groups

// Go SDK
out, err := c.AIGateway.GetAIEventGroups(ctx, &vdr.ListAIEventsInput{})
```

```
GET /v1/aigateway/event-groups HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, an [AIEventGroups](#obj-AIEventGroups) object:

```
{
  "by": "example",
  "items": [
    {
      "value": "example",
      "total": 1,
      "passed": 1,
      "tokenised": 1,
      "blocked": 12,
      "other": 1
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="GetAIEvent"></a>

## GetAIEvent

One event with each value acted on (type, action, token, where) and its timing. Values are never recorded.

### Request

```
GET https://api.vdrtech.ai/v1/aigateway/events/{id}
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | integer | yes | The event's number. |

### Examples

```
# Command line
vdr aigateway get-ai-event --id aig-3f9a2c7d1e04

// Go SDK
out, err := c.AIGateway.GetAIEvent(ctx, &vdr.AIEventInput{ID: 7})
```

```
GET /v1/aigateway/events/7 HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, an [AIEvent](#obj-AIEvent) object:

```
{
  "id": 7,
  "at": "2026-11-27T10:15:00Z",
  "gateway": "example",
  "client": "example",
  "client_kind": "example",
  "client_name": "example",
  "client_person": "example",
  "host": "www.example.com",
  "method": "example",
  "path": "/",
  "decision": "example",
  "monitor": true,
  "found": {
    "key": "value"
  },
  "hidden": {
    "key": "value"
  },
  "tokenised": 1,
  "status": 1,
  "req_bytes": 1,
  "ms": 1,
  "inspect_ms": 1,
  "upstream_ms": 1,
  "matches": [
    {
      "kind": "cloud",
      "category": "example",
      "action": "example",
      "token": "example",
      "excluded": true,
      "file": "example",
      "unreadable": true,
      "ocr": true,
      "words": 1,
      "field": "example",
      "start": 1,
      "end": 1
    }
  ],
  "matches_cut": true,
  "detail_recorded": true,
  "answer": {
    "mode": "terminate",
    "found": {
      "key": "value"
    },
    "redacted": 1,
    "matches": [
      {
        "kind": "cloud",
        "category": "example",
        "action": "example",
        "token": "example",
        "excluded": true,
        "file": "example",
        "unreadable": true,
        "ocr": true,
        "words": 1,
        "field": "example",
        "start": 1,
        "end": 1
      }
    ],
    "cut": true
  },
  "req_type": "example",
  "req_encoding": "example",
  "answer_type": "example"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="ListAIClientLabels"></a>

## ListAIClientLabels

Your labels for client addresses.

### Request

```
GET https://api.vdrtech.ai/v1/aigateway/client-labels
```

### Examples

```
# Command line
vdr aigateway list-ai-client-labels

// Go SDK
out, err := c.AIGateway.ListAIClientLabels(ctx)
```

```
GET /v1/aigateway/client-labels HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, an [AIClientLabelList](#obj-AIClientLabelList) object:

```
{
  "items": [
    {
      "address": "10.145.0.10",
      "label": "Sovereign Micro",
      "updated_by": "example",
      "updated_at": "2026-11-27T10:15:00Z"
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="SetAIClientLabel"></a>

## SetAIClientLabel

Label a client address. Events that arrive later carry the label, unless the address is a Zero Trust Access device or a cloud resource (the platform names those).

### Request

```
PUT https://api.vdrtech.ai/v1/aigateway/client-labels
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `address` | body | string | yes | An IPv4 or IPv6 address. |
| `label` | body | string | yes | 1 to 80 characters. |

### Examples

```
# Command line
vdr aigateway set-ai-client-label --address 10.145.0.10 --label Sovereign Micro

// Go SDK
out, err := c.AIGateway.SetAIClientLabel(ctx, &vdr.SetAIClientLabelInput{Address: "10.145.0.10", Label: "Sovereign Micro"})
```

```
PUT /v1/aigateway/client-labels HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
Content-Type: application/json

{
  "address": "10.145.0.10",
  "label": "Sovereign Micro"
}
```

### Answer

`200 OK`, an [AIClientLabel](#obj-AIClientLabel) object:

```
{
  "address": "10.145.0.10",
  "label": "Sovereign Micro",
  "updated_by": "example",
  "updated_at": "2026-11-27T10:15:00Z"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="DeleteAIClientLabel"></a>

## DeleteAIClientLabel

Remove the label of an address.

### Request

```
DELETE https://api.vdrtech.ai/v1/aigateway/client-labels/{address}
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `address` | path | string | yes | The labelled address. |

### Examples

```
# Command line
vdr aigateway delete-ai-client-label --address 10.145.0.10

// Go SDK
err := c.AIGateway.DeleteAIClientLabel(ctx, &vdr.AIClientLabelInput{Address: "10.145.0.10"})
```

```
DELETE /v1/aigateway/client-labels/10.145.0.10 HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`204 No Content`, no body.

Errors: see [errors and limits](api-errors.md).

<a id="ListAIClientPolicies"></a>

## ListAIClientPolicies

Data protection rules for chosen people, groups, devices, resources and addresses.

### Request

```
GET https://api.vdrtech.ai/v1/aigateway/client-policies
```

### Examples

```
# Command line
vdr aigateway list-ai-client-policies

// Go SDK
out, err := c.AIGateway.ListAIClientPolicies(ctx)
```

```
GET /v1/aigateway/client-policies HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, an [AIClientPolicyList](#obj-AIClientPolicyList) object:

```
{
  "items": [
    {
      "id": 7,
      "subject_kind": "example",
      "subject": "ana@example.com",
      "subject_ref": "example",
      "mode": "terminate",
      "documents": "example",
      "unreadable_files": "example",
      "images": "example",
      "providers": [
        "203.0.113.0/24"
      ],
      "updated_by": "example",
      "updated_at": "2026-11-27T10:15:00Z"
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="SetAIClientPolicy"></a>

## SetAIClientPolicy

Add or change the rule of one subject. It wins over the organisation's settings; the strictest of several matching rules wins. The gateways take it within a minute.

### Request

```
PUT https://api.vdrtech.ai/v1/aigateway/client-policies
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `subject_kind` | body | string | yes | person, group, device, resource or address. |
| `subject` | body | string | yes | An email or usr- ID (person), a name or grp- ID (group), a device name, a vm- or cth- resource ID, or an IP address. |
| `mode` | body | string | no | monitor (monitor only) or empty. With monitor, leave documents, unreadable_files and images empty. |
| `documents` | body | string | no | block, tokenise or log; empty: the organisation's setting. |
| `unreadable_files` | body | string | no | block or log; empty: the organisation's setting. |
| `images` | body | string | no | block, tokenise or log; empty: the organisation's setting. |
| `providers` | body | array of string | no | Catalogue keys (ListAIDestinations) of the AI providers the subject may use. Empty: no limit. |

### Examples

```
# Command line
vdr aigateway set-ai-client-policy --subject-kind example --subject ana@example.com

// Go SDK
out, err := c.AIGateway.SetAIClientPolicy(ctx, &vdr.SetAIClientPolicyInput{SubjectKind: "example", Subject: "ana@example.com"})
```

```
PUT /v1/aigateway/client-policies HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
Content-Type: application/json

{
  "subject_kind": "example",
  "subject": "ana@example.com",
  "mode": "terminate",
  "documents": "example",
  "unreadable_files": "example",
  "images": "example",
  "providers": [
    "203.0.113.0/24"
  ]
}
```

### Answer

`200 OK`, an [AIClientPolicy](#obj-AIClientPolicy) object:

```
{
  "id": 7,
  "subject_kind": "example",
  "subject": "ana@example.com",
  "subject_ref": "example",
  "mode": "terminate",
  "documents": "example",
  "unreadable_files": "example",
  "images": "example",
  "providers": [
    "203.0.113.0/24"
  ],
  "updated_by": "example",
  "updated_at": "2026-11-27T10:15:00Z"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="DeleteAIClientPolicy"></a>

## DeleteAIClientPolicy

Remove a rule.

### Request

```
DELETE https://api.vdrtech.ai/v1/aigateway/client-policies/{id}
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | integer | yes |  |

### Examples

```
# Command line
vdr aigateway delete-ai-client-policy --id aig-3f9a2c7d1e04

// Go SDK
err := c.AIGateway.DeleteAIClientPolicy(ctx, &vdr.AIClientPolicyInput{ID: 7})
```

```
DELETE /v1/aigateway/client-policies/7 HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`204 No Content`, no body.

Errors: see [errors and limits](api-errors.md).

<a id="ListAIDestinations"></a>

## ListAIDestinations

The platform's AI destination catalogue: each provider, its host names, whether you inspect or block it, and how often it was seen (30 days), with the providers seen but not chosen.

### Request

```
GET https://api.vdrtech.ai/v1/aigateway/destinations
```

### Examples

```
# Command line
vdr aigateway list-ai-destinations

// Go SDK
out, err := c.AIGateway.ListAIDestinations(ctx)
```

```
GET /v1/aigateway/destinations HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, an [AIDestinations](#obj-AIDestinations) object:

```
{
  "catalog_version": "example",
  "catalog_refreshed_at": "2026-11-27T10:15:00Z",
  "catalog_rule": "example",
  "enforcement": "example",
  "items": [
    {
      "key": "micro",
      "name": "web-1",
      "kind": "cloud",
      "hosts": [
        "203.0.113.0/24"
      ],
      "inspected": true,
      "partial": true,
      "blocked": true,
      "requests_30d": 1,
      "bypassed_30d": 1,
      "last_seen": "2026-11-27T10:15:00Z"
    }
  ],
  "custom": [
    "203.0.113.0/24"
  ],
  "seen_not_chosen": [
    "203.0.113.0/24"
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="SetAIDestinations"></a>

## SetAIDestinations

Choose the catalogue providers to inspect and to block (each a whole list; left out: unchanged). Your own host names stay. Each change is in the audit trail.

### Request

```
PUT https://api.vdrtech.ai/v1/aigateway/destinations
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `inspect` | body | array of string or null | no | Catalogue keys to inspect (the whole list). |
| `block` | body | array of string or null | no | Catalogue keys to block (the whole list). |

### Examples

```
# Command line
vdr aigateway set-ai-destinations

// Go SDK
out, err := c.AIGateway.SetAIDestinations(ctx, &vdr.SetAIDestinationsInput{})
```

```
PUT /v1/aigateway/destinations HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
Content-Type: application/json

{
  "inspect": [
    "203.0.113.0/24"
  ],
  "block": [
    "203.0.113.0/24"
  ]
}
```

### Answer

`200 OK`, an [AIDestinations](#obj-AIDestinations) object:

```
{
  "catalog_version": "example",
  "catalog_refreshed_at": "2026-11-27T10:15:00Z",
  "catalog_rule": "example",
  "enforcement": "example",
  "items": [
    {
      "key": "micro",
      "name": "web-1",
      "kind": "cloud",
      "hosts": [
        "203.0.113.0/24"
      ],
      "inspected": true,
      "partial": true,
      "blocked": true,
      "requests_30d": 1,
      "bypassed_30d": 1,
      "last_seen": "2026-11-27T10:15:00Z"
    }
  ],
  "custom": [
    "203.0.113.0/24"
  ],
  "seen_not_chosen": [
    "203.0.113.0/24"
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="GetAIEventStats"></a>

## GetAIEventStats

Event totals grouped by day, decision, type, site or client (agent report #17).

### Request

```
GET https://api.vdrtech.ai/v1/aigateway/event-stats
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `since` | query | string | no | 1d, 7d, 14d, 30d or 90d; default 30d. |
| `group` | query | string | no | Comma list of day, decision, kind, host, client; default day,decision. |

### Examples

```
# Command line
vdr aigateway get-ai-event-stats

// Go SDK
out, err := c.AIGateway.GetAIEventStats(ctx, &vdr.AIEventStatsInput{})
```

```
GET /v1/aigateway/event-stats HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, an [AIEventStats](#obj-AIEventStats) object:

```
{
  "since": "example",
  "group": [
    "203.0.113.0/24"
  ],
  "totals": {
    "events": 18342,
    "with_data": 1,
    "blocked": 12,
    "values": 1,
    "clients": 1
  },
  "rows": [
    {
      "day": "example",
      "decision": "example",
      "kind": "cloud",
      "host": "www.example.com",
      "client": "example",
      "events": 18342,
      "values": 1
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="GetAIInventory"></a>

## GetAIInventory

The organisation's AI assets: gateways, model servers, clients seen, labels, rules and API keys used by agents, with their owners (agent report #17).

### Request

```
GET https://api.vdrtech.ai/v1/aigateway/inventory
```

### Examples

```
# Command line
vdr aigateway get-ai-inventory

// Go SDK
out, err := c.AIGateway.GetAIInventory(ctx)
```

```
GET /v1/aigateway/inventory HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, an [AIInventory](#obj-AIInventory) object:

```
{
  "gateways": [
    {
      "id": "aig-3f9a2c7d1e04",
      "name": "web-1",
      "status": "running",
      "version": "1.9.1",
      "ocr": "example",
      "region": "fr1",
      "owner": "example",
      "created_at": "2026-11-27T10:15:00Z",
      "seen_at": "2026-11-27T10:15:00Z"
    }
  ],
  "model_servers": [
    {
      "name": "web-1",
      "hardware": "example",
      "address": "10.145.0.10",
      "apis": [
        "203.0.113.0/24"
      ],
      "owner": "example"
    }
  ],
  "clients": [
    {
      "address": "10.145.0.10",
      "kind": "cloud",
      "name": "web-1",
      "person": "example",
      "events": 18342,
      "blocked": 12,
      "values": 1,
      "last_seen": "2026-11-27T10:15:00Z"
    }
  ],
  "client_labels": [
    {
      "address": "10.145.0.10",
      "label": "Sovereign Micro",
      "updated_by": "example",
      "updated_at": "2026-11-27T10:15:00Z"
    }
  ],
  "client_policies": [
    {
      "id": 7,
      "subject_kind": "example",
      "subject": "ana@example.com",
      "subject_ref": "example",
      "mode": "terminate",
      "documents": "example",
      "unreadable_files": "example",
      "images": "example",
      "providers": [
        "203.0.113.0/24"
      ],
      "updated_by": "example",
      "updated_at": "2026-11-27T10:15:00Z"
    }
  ],
  "agent_keys": [
    {
      "id": "aig-3f9a2c7d1e04",
      "name": "web-1",
      "owner": "example",
      "created_at": "2026-11-27T10:15:00Z",
      "expires_at": "2026-11-27T10:15:00Z",
      "last_used_at": "2026-11-27T10:15:00Z"
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="ListAIAuditTrail"></a>

## ListAIAuditTrail

Changes to the AI gateways, their settings, rules and labels: who, when, what. Each entry carries the hash of the platform's audit chain.

### Request

```
GET https://api.vdrtech.ai/v1/aigateway/audit
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `since` | query | string | no | 1d, 7d, 30d, 90d or 365d; default 90d. |
| `limit` | query | integer | no | 1 to 1,000; default 500. The newest first. |

### Examples

```
# Command line
vdr aigateway list-ai-audit-trail

// Go SDK
out, err := c.AIGateway.ListAIAuditTrail(ctx, &vdr.AIAuditInput{})
```

```
GET /v1/aigateway/audit HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, an [AIAuditTrail](#obj-AIAuditTrail) object:

```
{
  "items": [
    {
      "at": "2026-11-27T10:15:00Z",
      "actor": "example",
      "action": "example",
      "target": "web-1",
      "detail": {
        "key": "value"
      },
      "hash": "example"
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="GetAIFrameworkMapping"></a>

## GetAIFrameworkMapping

The organisation's AI controls judged against OWASP Top 10 for LLM Applications 2025, MITRE ATLAS and ISO/IEC 42001 Annex A, from the platform's own records, with the evidence behind each finding (agent report #17).

### Request

```
GET https://api.vdrtech.ai/v1/aigateway/frameworks
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `framework` | query | string | no | owasp-llm, mitre-atlas or iso-42001; empty: all three. |
| `since` | query | string | no | The window of the event evidence: 7d, 30d or 90d; default 30d. |

### Examples

```
# Command line
vdr aigateway get-ai-framework-mapping

// Go SDK
out, err := c.AIGateway.GetAIFrameworkMapping(ctx, &vdr.AIFrameworksInput{})
```

```
GET /v1/aigateway/frameworks HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, an [AIFrameworkMapping](#obj-AIFrameworkMapping) object:

```
{
  "generated_at": "2026-11-27T10:15:00Z",
  "since": "example",
  "frameworks": [
    {
      "id": "aig-3f9a2c7d1e04",
      "name": "web-1",
      "summary": {
        "controls": 1,
        "met": 1,
        "partial": 1,
        "gap": 1,
        "outside": 1,
        "score": 1
      },
      "controls": [
        {
          "id": null,
          "name": null,
          "status": null,
          "finding": null,
          "evidence": null
        }
      ]
    }
  ],
  "note": "example"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="GetAIReportSchedule"></a>

## GetAIReportSchedule

The monthly AI compliance report: recipients, state and the last period sent. It needs Security (Server Monitoring).

### Request

```
GET https://api.vdrtech.ai/v1/aigateway/report-schedule
```

### Examples

```
# Command line
vdr aigateway get-ai-report-schedule

// Go SDK
out, err := c.AIGateway.GetAIReportSchedule(ctx)
```

```
GET /v1/aigateway/report-schedule HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, an [AIReportSchedule](#obj-AIReportSchedule) object:

```
{
  "available": true,
  "mail_ready": true,
  "enabled": true,
  "recipients": [
    "203.0.113.0/24"
  ],
  "last_period": "example",
  "last_sent_at": "2026-11-27T10:15:00Z",
  "contents": "example"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="SetAIReportSchedule"></a>

## SetAIReportSchedule

Turn the monthly AI compliance report on or off and set its recipients. Security emails it, signed, after 06:00 UTC on the 1st of each month.

### Request

```
PUT https://api.vdrtech.ai/v1/aigateway/report-schedule
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `enabled` | body | boolean | no |  |
| `recipients` | body | array of string | no | 1 to 20 email addresses when enabled. |

### Examples

```
# Command line
vdr aigateway set-ai-report-schedule

// Go SDK
out, err := c.AIGateway.SetAIReportSchedule(ctx, &vdr.SetAIReportScheduleInput{})
```

```
PUT /v1/aigateway/report-schedule HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
Content-Type: application/json

{
  "enabled": true,
  "recipients": [
    "203.0.113.0/24"
  ]
}
```

### Answer

`200 OK`, an [AIReportSchedule](#obj-AIReportSchedule) object:

```
{
  "available": true,
  "mail_ready": true,
  "enabled": true,
  "recipients": [
    "203.0.113.0/24"
  ],
  "last_period": "example",
  "last_sent_at": "2026-11-27T10:15:00Z",
  "contents": "example"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="ListAIModelServers"></a>

## ListAIModelServers

The platform's model servers (AI access): address, models and state. Your resources call them directly; no gateway is needed.

### Request

```
GET https://api.vdrtech.ai/v1/aigateway/model-servers
```

### Examples

```
# Command line
vdr aigateway list-ai-model-servers

// Go SDK
out, err := c.AIGateway.ListAIModelServers(ctx)
```

```
GET /v1/aigateway/model-servers HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, an [AIModelServerList](#obj-AIModelServerList) object:

```
{
  "items": [
    {
      "name": "web-1",
      "hardware": "example",
      "base_url": "example",
      "address": "10.145.0.10",
      "port": 443,
      "state": "example",
      "api": [
        "203.0.113.0/24"
      ],
      "models": [
        "203.0.113.0/24"
      ],
      "embedding_models": [
        "203.0.113.0/24"
      ],
      "speech_to_text": true,
      "key_needed": true,
      "reachable_from": [
        "203.0.113.0/24"
      ]
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="objects"></a>

## Objects

<a id="obj-AIGatewayList"></a>

### AIGatewayList

| Field | Type | Description |
|---|---|---|
| `items` | array of [AIGateway](#obj-AIGateway) |  |

<a id="obj-AIGateway"></a>

### AIGateway

| Field | Type | Description |
|---|---|---|
| `id` | string | The resource ID (aig-…). |
| `name` | string |  |
| `status` | string | creating, installing, ready, failed |
| `error` | string |  |
| `region` | string |  |
| `address` | string | Where devices send AI traffic: address:3128, in your network. |
| `proxy_file` | string | The proxy file (PAC) for Group Policy or MDM. |
| `version` | string |  |
| `ocr` | string | ready (images and PDF pages are read), images (images only), missing (images and scans follow unreadable_files), or empty: a gateway older than 1.9.0. |
| `seen_at` | time or null | The last call of the gateway to the platform. |
| `created_at` | time |  |

<a id="obj-AIGatewayClientList"></a>

### AIGatewayClientList

| Field | Type | Description |
|---|---|---|
| `items` | array of [AIGatewayClient](#obj-AIGatewayClient) |  |

<a id="obj-AIGatewayCA"></a>

### AIGatewayCA

| Field | Type | Description |
|---|---|---|
| `pem` | string | The organisation's CA certificate. Put it in the devices' trusted root store. |

<a id="obj-AISettings"></a>

### AISettings

| Field | Type | Description |
|---|---|---|
| `destinations` | array of string | AI sites whose traffic the gateway inspects (a name covers its subdomains). |
| `blocked` | array of string | Sites the gateway refuses (403). |
| `detectors` | array of string | The detectors that are on. |
| `terms` | array of string | The organisation's own words to replace (client and case names). |
| `patterns` | array of [AIPattern](#obj-AIPattern) | The organisation's own detectors (case numbers and the like). |
| `detector_kinds` | array of string | Every detector there is. USERNAME (first.last) is off unless chosen. |
| `categories` | array of [AICategory](#obj-AICategory) | Data protection categories with their actions. |
| `types` | array of [AIType](#obj-AIType) | Every sensitive information type: on or off, and its own action. |
| `exceptions` | array of string | Values and domains that are never replaced. |
| `exclusions` | array of [AIExclusion](#obj-AIExclusion) | Narrow exceptions: a type in a field of requests to one AI site is only counted (action log), never replaced. Secrets are never excluded. |
| `require_context` | array of string | Types that count only when one of their context words stands within 80 characters of the value, or in its field path (e.g. a JSON key nif). Only types with context_optional true. |
| `answer_scan` | string | Personal data that the AI site writes in its answer: default (secrets redacted, the rest logged), log, redact or off. |
| `documents` | string | A document (PDF, DOCX, XLSX, PPTX) that holds a value whose action is not log: block (refuse the request, the default), tokenise (Office files: the values are replaced inside the file, which is checked again; a PDF is refused until it can be rebuilt) or log. Text files are replaced like text. |
| `unreadable_files` | string | Content that cannot be read (an image, a scan without text, an archive, an encrypted or broken document, a WebSocket, a request over 32 MB): block (refused, the default) or log (passes, counted). Plain HTTP to an AI site is always refused. |
| `unreadable_hosts` | array of string | With unreadable_files block: refuse only on these sites (empty: every site inspected). |
| `images` | string | An image (PNG, JPEG, GIF, WebP) whose text, read by OCR on the gateway, holds a value to replace: block (refuse, the default), tokenise (a box with the token over each value; PNG and JPEG) or log. Images without such values pass. |
| `enforcement` | string | Traffic from the organisation's cloud resources (virtual machines, container environments, database servers) straight to an AI site of the catalogue, not through a gateway: off, log (recorded as a bypass event) or block (refused, and recorded). Laptops and phones are outside the platform's network: use device management for them. |

<a id="obj-AIEventList"></a>

### AIEventList

| Field | Type | Description |
|---|---|---|
| `items` | array of [AIEvent](#obj-AIEvent) |  |
| `next_cursor` | string | Present when there may be older events: send it as cursor for the next page. |

<a id="obj-AIEventFacets"></a>

### AIEventFacets

| Field | Type | Description |
|---|---|---|
| `host` | array of [AIFacet](#obj-AIFacet) |  |
| `client` | array of [AIFacet](#obj-AIFacet) |  |
| `person` | array of [AIFacet](#obj-AIFacet) |  |
| `device` | array of [AIFacet](#obj-AIFacet) |  |
| `kind` | array of [AIFacet](#obj-AIFacet) |  |
| `category` | array of [AIFacet](#obj-AIFacet) |  |
| `decision` | array of [AIFacet](#obj-AIFacet) |  |
| `req_type` | array of [AIFacet](#obj-AIFacet) |  |
| `req_encoding` | array of [AIFacet](#obj-AIFacet) |  |
| `answer_type` | array of [AIFacet](#obj-AIFacet) |  |

<a id="obj-AIEventHistogram"></a>

### AIEventHistogram

| Field | Type | Description |
|---|---|---|
| `from` | time | Start of the first slot. |
| `to` | time | End of the window. |
| `bucket_seconds` | integer | The length of a slot: 1 minute to 7 days, at most 90 slots. |
| `buckets` | array of [AIHistBucket](#obj-AIHistBucket) | Every slot of the window, the empty ones too. None when no event matches and the filter has no time. |

<a id="obj-AIEventGroups"></a>

### AIEventGroups

| Field | Type | Description |
|---|---|---|
| `by` | string |  |
| `items` | array of [AIEventGroup](#obj-AIEventGroup) |  |

<a id="obj-AIEvent"></a>

### AIEvent

| Field | Type | Description |
|---|---|---|
| `id` | integer | The event's number (GetAIEvent). |
| `at` | time |  |
| `gateway` | string | The gateway's resource ID. |
| `client` | string | The device's address. |
| `client_kind` | string | device (Zero Trust Access), resource (a cloud resource), label (your label for the address), or empty: unknown. |
| `client_name` | string | The device's or resource's name, or your label, when the event arrived. |
| `client_person` | string | The person the device belongs to (devices only). |
| `host` | string |  |
| `method` | string |  |
| `path` | string |  |
| `decision` | string | tokenised, passed, blocked |
| `monitor` | boolean | true: the client's rule was monitor only, so every find was only recorded and the original bytes went to the AI site (gateway 1.12.0). |
| `found` | object of integer | Values found, by detector. The text itself is never recorded. |
| `hidden` | object of integer | Monitor only (gateway 1.15.0): types that also matched a value that an earlier type hid, because enforcement would have replaced it, by type. These values are not in found. Empty: no overlap, or not monitor. |
| `tokenised` | integer |  |
| `status` | integer | The AI site's HTTP status. |
| `req_bytes` | integer |  |
| `ms` | integer | The whole request, in milliseconds. |
| `inspect_ms` | integer or null | Reading and replacing the request. null: gateway older than 1.5.0. |
| `upstream_ms` | integer or null | The AI site, until its answer starts. null: gateway older than 1.5.0. |
| `matches` | array of [AIMatch](#obj-AIMatch) | GetAIEvent only: each value acted on, without the value. Empty for gateways older than 1.5.0. |
| `matches_cut` | boolean | true: more than 200 values; the first 200 are listed. |
| `detail_recorded` | boolean | false: the gateway was older than 1.5.0, so matches and timing were not recorded for this event. |
| `answer` | [AIAnswer](#obj-AIAnswer) or null | What the gateway found in the AI site's answer. null: the answer was not read (gateway older than 1.6.0, answers off, a telemetry path, or a type the gateway does not read). |
| `req_type` | string | The request's media type, e.g. application/json, application/connect+proto. Empty: no type, or a gateway older than 1.11.0. |
| `req_encoding` | string | The request's Content-Encoding (gzip, deflate, br, zstd), decoded before it was read. Empty: not encoded. |
| `answer_type` | string | The answer's media type. Empty: no answer type, or a gateway older than 1.11.0. |

<a id="obj-AIClientLabelList"></a>

### AIClientLabelList

| Field | Type | Description |
|---|---|---|
| `items` | array of [AIClientLabel](#obj-AIClientLabel) |  |

<a id="obj-AIClientLabel"></a>

### AIClientLabel

| Field | Type | Description |
|---|---|---|
| `address` | string | An IPv4 or IPv6 address. |
| `label` | string | 1 to 80 characters. |
| `updated_by` | string |  |
| `updated_at` | time |  |

<a id="obj-AIClientPolicyList"></a>

### AIClientPolicyList

| Field | Type | Description |
|---|---|---|
| `items` | array of [AIClientPolicy](#obj-AIClientPolicy) |  |

<a id="obj-AIClientPolicy"></a>

### AIClientPolicy

| Field | Type | Description |
|---|---|---|
| `id` | integer |  |
| `subject_kind` | string | person, group, device (Zero Trust Access), resource (a virtual machine or container environment) or address. |
| `subject` | string | The person's email, the group's or device's name, the resource's name, or the address. |
| `subject_ref` | string | The stored reference: the person's, group's or device's number, the resource ID, or the address. |
| `mode` | string | monitor: every type that is on is found and recorded with action log; nothing is replaced, redacted or refused for its content, answers are only read, and the original bytes go to the AI site. It wins over other matching rules for content; provider limits still apply. Empty: the organisation's settings and this rule's choices. |
| `documents` | string | block, tokenise or log; empty: the organisation's setting. |
| `unreadable_files` | string | block or log; empty: the organisation's setting. |
| `images` | string | block, tokenise or log; empty: the organisation's setting. |
| `providers` | array of string | Catalogue keys of the AI providers the subject may use; others are refused. Empty: no limit. With several matching rules, only providers that every rule allows. |
| `updated_by` | string |  |
| `updated_at` | time |  |

<a id="obj-AIDestinations"></a>

### AIDestinations

| Field | Type | Description |
|---|---|---|
| `catalog_version` | string | The catalogue's version: the date of its last change (a second change the same day adds .2). The platform refreshes the catalogue each day at 03:00 UTC. |
| `catalog_refreshed_at` | time or null | The time of the last daily refresh. null: not refreshed yet. |
| `catalog_rule` | string | When a provider enters your inspected list. |
| `enforcement` | string |  |
| `items` | array of [AIDestination](#obj-AIDestination) |  |
| `custom` | array of string | Your inspected host names that are not in the catalogue. |
| `seen_not_chosen` | array of string | Providers seen in the last 30 days (through a gateway or as a bypass) that you neither inspect nor block. |

<a id="obj-AIEventStats"></a>

### AIEventStats

| Field | Type | Description |
|---|---|---|
| `since` | string |  |
| `group` | array of string |  |
| `totals` | [AIEventTotals](#obj-AIEventTotals) |  |
| `rows` | array of [AIEventStatsRow](#obj-AIEventStatsRow) |  |

<a id="obj-AIInventory"></a>

### AIInventory

| Field | Type | Description |
|---|---|---|
| `gateways` | array of [AIInventoryGateway](#obj-AIInventoryGateway) |  |
| `model_servers` | array of [AIInventoryModel](#obj-AIInventoryModel) |  |
| `clients` | array of [AIInventoryClient](#obj-AIInventoryClient) | Clients seen in the last 30 days. |
| `client_labels` | array of [AIClientLabel](#obj-AIClientLabel) |  |
| `client_policies` | array of [AIClientPolicy](#obj-AIClientPolicy) |  |
| `agent_keys` | array of [AIInventoryKey](#obj-AIInventoryKey) | API keys of the organisation (the identities of its tools and AI agents), with their owners and last use. |

<a id="obj-AIAuditTrail"></a>

### AIAuditTrail

| Field | Type | Description |
|---|---|---|
| `items` | array of [AIAuditEntry](#obj-AIAuditEntry) |  |

<a id="obj-AIFrameworkMapping"></a>

### AIFrameworkMapping

| Field | Type | Description |
|---|---|---|
| `generated_at` | time |  |
| `since` | string |  |
| `frameworks` | array of [AIFramework](#obj-AIFramework) |  |
| `note` | string |  |

<a id="obj-AIReportSchedule"></a>

### AIReportSchedule

| Field | Type | Description |
|---|---|---|
| `available` | boolean | false: the organisation has no Security (Server Monitoring), which sends the report. |
| `mail_ready` | boolean | false: set the mail service in Security, Settings, Delivery channels first. |
| `enabled` | boolean |  |
| `recipients` | array of string |  |
| `last_period` | string | The last month sent, YYYY-MM. |
| `last_sent_at` | time or null |  |
| `contents` | string |  |

<a id="obj-AIModelServerList"></a>

### AIModelServerList

| Field | Type | Description |
|---|---|---|
| `items` | array of [AIModelServer](#obj-AIModelServer) |  |

<a id="obj-AIGatewayClient"></a>

### AIGatewayClient

| Field | Type | Description |
|---|---|---|
| `client` | string | The client's address. |
| `started_at` | time | The gateway program's start: the counts are since then. |
| `connects_inspected` | integer | Connections to AI sites, opened and read. |
| `connects_tunnelled` | integer | Connections to other sites, passed unread. |
| `connects_refused` | integer | Connections refused by the AI policy. |
| `plain_http` | integer | Requests without CONNECT (plain HTTP). |
| `requests_seen` | integer | HTTP requests read in inspected connections (every method). |
| `requests_recorded` | integer | Events made: POST, PUT and PATCH, refusals and WebSockets. GET, HEAD and OPTIONS make no event. |
| `events_dropped` | integer | Events lost because the gateway's queue was full. |
| `last_seen` | time or null | The client's last connection or request. |
| `reported_at` | time | The gateway's last report (every minute). |

<a id="obj-AIPattern"></a>

### AIPattern

| Field | Type | Description |
|---|---|---|
| `kind` | string | 2 to 16 capital letters and digits, for example CASE. Values become [CASE_1]. |
| `pattern` | string | A regular expression (RE2), for example CASE-\d{4,8}. |

<a id="obj-AICategory"></a>

### AICategory

| Field | Type | Description |
|---|---|---|
| `key` | string |  |
| `label` | string |  |
| `description` | string |  |
| `action` | string | tokenise (replace and restore in the answer), redact (remove), block (refuse the request) or log (only count). |

<a id="obj-AIType"></a>

### AIType

| Field | Type | Description |
|---|---|---|
| `kind` | string |  |
| `label` | string |  |
| `category` | string |  |
| `on` | boolean |  |
| `action` | string | Its own action; empty: the category's. |
| `needs_context` | boolean | Counted only when context words stand near the value (built in, or chosen in require_context). |
| `context_optional` | boolean | The type has context words that you may require (require_context), for example CARD, NIF, NISS, DNI, NIE and CNP. |

<a id="obj-AIExclusion"></a>

### AIExclusion

| Field | Type | Description |
|---|---|---|
| `host` | string | An AI site; it also covers its subdomains. Required. |
| `field` | string | A field path as events show it; * stands for one key or index, e.g. personalizations[*].to[*].email. Required. |
| `kind` | string | A type, e.g. EMAIL, or a pattern of yours. Types of the secrets category are refused. |

<a id="obj-AIFacet"></a>

### AIFacet

| Field | Type | Description |
|---|---|---|
| `value` | string |  |
| `count` | integer |  |

<a id="obj-AIHistBucket"></a>

### AIHistBucket

| Field | Type | Description |
|---|---|---|
| `start` | time |  |
| `passed` | integer |  |
| `tokenised` | integer |  |
| `blocked` | integer |  |
| `other` | integer | Other decisions, for example bypass (AI use outside the gateway). |

<a id="obj-AIEventGroup"></a>

### AIEventGroup

| Field | Type | Description |
|---|---|---|
| `value` | string | Empty: events with no value in this dimension. |
| `total` | integer |  |
| `passed` | integer |  |
| `tokenised` | integer |  |
| `blocked` | integer |  |
| `other` | integer |  |

<a id="obj-AIMatch"></a>

### AIMatch

| Field | Type | Description |
|---|---|---|
| `kind` | string | The type, e.g. CARD, EMAIL, CNP; your patterns and word list by their name or TERM. |
| `category` | string | identity, contact, financial, secrets, health, special, vehicles, custom, files |
| `action` | string | tokenise, redact, block, log |
| `token` | string | The token that replaced the value, e.g. [CARD_1] (tokenise only). |
| `excluded` | boolean | true: an exclusion made the action log. |
| `file` | string | Kind FILE: the file's type (for example application/pdf). Its name and content are never recorded. |
| `unreadable` | boolean | Kind FILE: the file could not be read (image, scan, archive, encrypted). |
| `ocr` | boolean | Found or acted on by OCR (an image or a PDF page). |
| `words` | integer | Kind FILE: how many words OCR read in the file (never the words). |
| `field` | string | Where: a JSON path (messages[0].content), form:name, body; '&gt;' enters JSON inside a string. |
| `start` | integer | Byte offset in the field's text as the gateway received it, before any replacement. Gateway 1.5.0 recorded some offsets after an earlier replacement in the same field (fixed in 1.5.1). |
| `end` | integer | Byte offset of the end of the value, in the same text as start. |

<a id="obj-AIAnswer"></a>

### AIAnswer

| Field | Type | Description |
|---|---|---|
| `mode` | string | default (secrets redacted, the rest logged), log or redact. |
| `found` | object of integer | Values found in the answer, by type. |
| `redacted` | integer | Values removed from the answer. |
| `matches` | array of [AIMatch](#obj-AIMatch) | GetAIEvent only: each value, without the value. Fields start with answer:. |
| `cut` | boolean |  |

<a id="obj-AIDestination"></a>

### AIDestination

| Field | Type | Description |
|---|---|---|
| `key` | string |  |
| `name` | string |  |
| `kind` | string | chat, api, agent, code, image, voice, writing. |
| `hosts` | array of string | Host names; each covers its subdomains. |
| `inspected` | boolean | Every host name of the provider is inspected. |
| `partial` | boolean | Some, not all, of its host names are inspected: the others go around the gateway. |
| `blocked` | boolean |  |
| `requests_30d` | integer | Requests through your gateways. |
| `bypassed_30d` | integer | Connections from your cloud resources that did not go through a gateway (enforcement log or block). |
| `last_seen` | time or null |  |

<a id="obj-AIEventTotals"></a>

### AIEventTotals

| Field | Type | Description |
|---|---|---|
| `events` | integer |  |
| `with_data` | integer | Events that found values. |
| `blocked` | integer |  |
| `values` | integer | Values found, all types. |
| `clients` | integer |  |

<a id="obj-AIEventStatsRow"></a>

### AIEventStatsRow

| Field | Type | Description |
|---|---|---|
| `day` | string | YYYY-MM-DD (UTC). |
| `decision` | string |  |
| `kind` | string |  |
| `host` | string |  |
| `client` | string | The client's name when the platform knows it, else its address. |
| `events` | integer |  |
| `values` | integer |  |

<a id="obj-AIInventoryGateway"></a>

### AIInventoryGateway

| Field | Type | Description |
|---|---|---|
| `id` | string |  |
| `name` | string |  |
| `status` | string |  |
| `version` | string |  |
| `ocr` | string |  |
| `region` | string |  |
| `owner` | string | Who added it. |
| `created_at` | time |  |
| `seen_at` | time or null |  |

<a id="obj-AIInventoryModel"></a>

### AIInventoryModel

| Field | Type | Description |
|---|---|---|
| `name` | string |  |
| `hardware` | string |  |
| `address` | string |  |
| `apis` | array of string |  |
| `owner` | string | VDR Tech: the platform's model servers. |

<a id="obj-AIInventoryClient"></a>

### AIInventoryClient

| Field | Type | Description |
|---|---|---|
| `address` | string |  |
| `kind` | string | device, resource, label or empty. |
| `name` | string |  |
| `person` | string |  |
| `events` | integer |  |
| `blocked` | integer |  |
| `values` | integer |  |
| `last_seen` | time |  |

<a id="obj-AIInventoryKey"></a>

### AIInventoryKey

| Field | Type | Description |
|---|---|---|
| `id` | string |  |
| `name` | string |  |
| `owner` | string |  |
| `created_at` | time |  |
| `expires_at` | time or null |  |
| `last_used_at` | time or null |  |

<a id="obj-AIAuditEntry"></a>

### AIAuditEntry

| Field | Type | Description |
|---|---|---|
| `at` | time |  |
| `actor` | string |  |
| `action` | string | For example aigw.protection, aigw.client_policy.set. |
| `target` | string |  |
| `detail` | object of value |  |
| `hash` | string | The entry's hash in the platform's audit chain (each entry includes the hash of the one before). |

<a id="obj-AIFramework"></a>

### AIFramework

| Field | Type | Description |
|---|---|---|
| `id` | string | owasp-llm, mitre-atlas or iso-42001. |
| `name` | string |  |
| `summary` | [AIFrameworkSummary](#obj-AIFrameworkSummary) |  |
| `controls` | array of [AIControl](#obj-AIControl) |  |

<a id="obj-AIModelServer"></a>

### AIModelServer

| Field | Type | Description |
|---|---|---|
| `name` | string |  |
| `hardware` | string |  |
| `base_url` | string | The OpenAI API base URL, e.g. http://198.18.0.10/v1. Plain HTTP on port 80 only. |
| `address` | string | The IPv4 address. It answers only on TCP port 80. |
| `port` | integer |  |
| `state` | string | available or not_reachable (read in the last minute). |
| `api` | array of string | The calls it answers: chat_completions, completions, embeddings, models (OpenAI, under /v1); ollama_embed (POST /api/embed, /api/embeddings, GET /api/tags); audio_transcriptions (speech to text: POST /v1/audio/transcriptions or /inference, multipart field file). |
| `models` | array of string | The models for chat and completions, as the server reports them. Empty when not reachable. |
| `embedding_models` | array of string | The models for /v1/embeddings and /api/embed. Empty when the server has no embeddings. |
| `speech_to_text` | boolean | true: Whisper answers POST {base_url}/audio/transcriptions (multipart: file, response_format json or text). |
| `key_needed` | boolean | false: send any API key value. |
| `reachable_from` | array of string | virtual_machines, container_apps, databases: in every region, from your cloud networks. |

<a id="obj-AIFrameworkSummary"></a>

### AIFrameworkSummary

| Field | Type | Description |
|---|---|---|
| `controls` | integer |  |
| `met` | integer |  |
| `partial` | integer |  |
| `gap` | integer |  |
| `outside` | integer |  |
| `score` | integer or null | Per cent of the controls in the gateway's scope: met counts 1, partial 0.5. null when none is in scope. |

<a id="obj-AIControl"></a>

### AIControl

| Field | Type | Description |
|---|---|---|
| `id` | string | The framework's own reference, e.g. LLM02:2025, AML.T0057, A.7. |
| `name` | string |  |
| `status` | string | met, partial, gap, or outside (the platform holds no evidence for it; the organisation proves it with its own records). |
| `finding` | string |  |
| `evidence` | array of [AIEvidence](#obj-AIEvidence) |  |

<a id="obj-AIEvidence"></a>

### AIEvidence

| Field | Type | Description |
|---|---|---|
| `label` | string |  |
| `value` | string |  |
| `console` | string | A page on console.vdrtech.ai. |
| `api` | string | The API call that returns the record, e.g. GET /v1/aigateway/settings. |

---

Generated from the API model of the VDR Tech platform. The same pages are at https://vdrtech.ai/docs/api-aigateway/.
