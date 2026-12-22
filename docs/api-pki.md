# PKI API

The operations of this service, with their parameters, examples and answers. Read the [authentication guide](api-authentication.md) first.

<a id="operations"></a>

## Operations

Your own post-quantum PKI: CAs (ML-DSA and ECDSA chains), certificates, revocation, CRLs and the hash-chained audit log. SDK: `c.PKI` · CLI: `vdr pki` · HTTP: `https://api.vdrtech.ai/v1/pki/`

| Operation | Request | Description |
|---|---|---|
| [`ListPKIProfiles`](#ListPKIProfiles) | `GET /v1/pki/profiles` | The CA profiles: algorithms, maximum lifetimes and renewal windows. |
| [`GetPKIServer`](#GetPKIServer) | `GET /v1/pki/server` | The state of the organisation's CA server. |
| [`UpdatePKIServer`](#UpdatePKIServer) | `PATCH /v1/pki/server` | Change the CA server's settings: FIPS 140-3 mode, two-person control. pki.admin. |
| [`ListCertificateAuthorities`](#ListCertificateAuthorities) | `GET /v1/pki/cas` | The CAs. |
| [`CreateCertificateAuthority`](#CreateCertificateAuthority) | `POST /v1/pki/cas` | Make a CA: a root for each chain of the profile and an intermediate for each purpose. The keys are made on the CA server and never leave it in plain form. pki.admin. |
| [`GetCertificateAuthority`](#GetCertificateAuthority) | `GET /v1/pki/cas/{id}` | One CA with its root and intermediate certificates. |
| [`UpdateCertificateAuthorityScope`](#UpdateCertificateAuthorityScope) | `PUT /v1/pki/cas/{id}/scope` | Replace what the CA may issue to. It takes effect at once. pki.admin. |
| [`DisableCertificateAuthority`](#DisableCertificateAuthority) | `POST /v1/pki/cas/{id}/disable` | Stop issuing from the CA. Its certificates stay valid and its CRLs stay published. pki.admin. |
| [`EnableCertificateAuthority`](#EnableCertificateAuthority) | `POST /v1/pki/cas/{id}/enable` | Issue from the CA again. pki.admin. |
| [`IssuePKICertificate`](#IssuePKICertificate) | `POST /v1/pki/cas/{id}/certificates` | Issue a certificate from a CSR. Its names must be in the CA's scope. pki.issuer. |
| [`GetPKIRevocationList`](#GetPKIRevocationList) | `GET /v1/pki/cas/{id}/crl` | The current CRL of one intermediate (made again when older than an hour or after a revocation). |
| [`ListPKICertificates`](#ListPKICertificates) | `GET /v1/pki/certificates` | The certificates, the newest first. Filters apply together. |
| [`GetPKICertificate`](#GetPKICertificate) | `GET /v1/pki/certificates/{id}` | One certificate with its PEM and chain. |
| [`RenewPKICertificate`](#RenewPKICertificate) | `POST /v1/pki/certificates/{id}/renew` | Issue the successor of a certificate from a new CSR with the same names, on the same chain and purpose. pki.issuer. |
| [`RevokePKICertificate`](#RevokePKICertificate) | `POST /v1/pki/certificates/{id}/revoke` | Revoke a certificate. Its CRL is made again at once. pki.issuer. |
| [`ListACMEBindingKeys`](#ListACMEBindingKeys) | `GET /v1/pki/cas/{id}/acme-keys` | The ACME binding keys of a CA. |
| [`CreateACMEBindingKey`](#CreateACMEBindingKey) | `POST /v1/pki/cas/{id}/acme-keys` | Make an ACME external account binding key for a CA. An ACME client registers with it and then gets server certificates for names in the CA's scope, after a challenge that the CA server checks inside your network. pki.issuer. |
| [`DeleteACMEBindingKey`](#DeleteACMEBindingKey) | `DELETE /v1/pki/acme-keys/{kid}` | Delete a binding key. The ACME accounts made with it stop at once. pki.issuer. |
| [`ListESTEnrollmentCredentials`](#ListESTEnrollmentCredentials) | `GET /v1/pki/cas/{id}/est-credentials` | The EST enrollment credentials of a CA. |
| [`CreateESTEnrollmentCredential`](#CreateESTEnrollmentCredential) | `POST /v1/pki/cas/{id}/est-credentials` | Make an EST (RFC 7030) enrollment credential for devices: HTTP Basic on https://pki.vdrtech.ai/.well-known/est/&lt;ca&gt;/simpleenroll. Names in the CSR must be in the CA's scope; a re-enroll must name exactly the names of a valid certificate. pki.issuer. |
| [`DeleteESTEnrollmentCredential`](#DeleteESTEnrollmentCredential) | `DELETE /v1/pki/est-credentials/{username}` | Delete an enrollment credential. It stops at once. pki.issuer. |
| [`ListSCEPChallenges`](#ListSCEPChallenges) | `GET /v1/pki/cas/{id}/scep-challenges` | The SCEP challenge passwords of a CA. |
| [`CreateSCEPChallenge`](#CreateSCEPChallenge) | `POST /v1/pki/cas/{id}/scep-challenges` | Make a static SCEP (RFC 8894) challenge for an MDM profile. The first one turns SCEP on: the CA server makes an RSA key for SCEP only (the RA). SCEP issues client certificates on the classical chain to RSA device keys (SCEP encrypts the reply to the device key). pki.issuer. |
| [`DeleteSCEPChallenge`](#DeleteSCEPChallenge) | `DELETE /v1/pki/scep-challenges/{challenge_id}` | Delete a challenge. It stops at once; renewals signed by a valid certificate go on. pki.issuer. |
| [`ListPKIBindServices`](#ListPKIBindServices) | `GET /v1/pki/bind-services` | The services that can take certificates from your PKI through a binding, and which are available now. |
| [`ListPKIBindings`](#ListPKIBindings) | `GET /v1/pki/bindings` | The service bindings. |
| [`GetPKIBinding`](#GetPKIBinding) | `GET /v1/pki/bindings/{id}` | One binding with its newest certificates and when they are due. |
| [`CreatePKIBinding`](#CreatePKIBinding) | `POST /v1/pki/bindings` | Bind a service to a CA: its names, purpose and chains. The service gets its certificates with the binding token (no challenge), renews them before they are due and reloads them without a restart (vdr-pki-bind). pki.admin. |
| [`DeletePKIBinding`](#DeletePKIBinding) | `DELETE /v1/pki/bindings/{id}` | Delete a binding: its token stops at once. With revoke, its valid certificates are revoked too. pki.admin. |
| [`ListPKICeremonies`](#ListPKICeremonies) | `GET /v1/pki/ceremonies` | The root actions under two-person control, the newest first. |
| [`GetPKICeremony`](#GetPKICeremony) | `GET /v1/pki/ceremonies/{id}` | One ceremony. |
| [`ApprovePKICeremony`](#ApprovePKICeremony) | `POST /v1/pki/ceremonies/{id}/approve` | Approve a pending ceremony and run its operation. A different person from the requester, within 24 hours. pki.issuer. |
| [`RejectPKICeremony`](#RejectPKICeremony) | `POST /v1/pki/ceremonies/{id}/reject` | Reject or withdraw a pending ceremony. pki.issuer. |
| [`ListPKIAudit`](#ListPKIAudit) | `GET /v1/pki/audit` | The hash-chained audit log: every CA, scope, issue, renewal and revocation, with the actor and the role. The oldest first. |

<a id="ListPKIProfiles"></a>

## ListPKIProfiles

The CA profiles: algorithms, maximum lifetimes and renewal windows.

### Request

```
GET https://api.vdrtech.ai/v1/pki/profiles
```

### Examples

```
# Command line
vdr pki list-pki-profiles

// Go SDK
out, err := c.PKI.ListPKIProfiles(ctx)
```

```
GET /v1/pki/profiles HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [PKIProfileList](#obj-PKIProfileList) object:

```
{
  "items": [
    {
      "id": "001",
      "chains": [
        {
          "name": null,
          "root": null,
          "intermediate": null,
          "leaf": null
        }
      ],
      "root_days": 1,
      "intermediate_days": 1,
      "max_days": {
        "key": "value"
      },
      "renew_before_days": {
        "key": "value"
      }
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="GetPKIServer"></a>

## GetPKIServer

The state of the organisation's CA server.

### Request

```
GET https://api.vdrtech.ai/v1/pki/server
```

### Examples

```
# Command line
vdr pki get-pki-server

// Go SDK
out, err := c.PKI.GetPKIServer(ctx)
```

```
GET /v1/pki/server HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [PKIServer](#obj-PKIServer) object:

```
{
  "status": "running",
  "registered_domains": [
    "203.0.113.0/24"
  ],
  "address_ranges": [
    "203.0.113.0/24"
  ],
  "fips": true,
  "dual_control": true,
  "ceremony": {
    "id": "001",
    "action": "example",
    "object": "example",
    "request": "example",
    "status": "running",
    "requested_by": "example",
    "approved_by": "example",
    "result": "example",
    "expires_at": "2026-11-27T10:15:00Z",
    "decided_at": "2026-11-27T10:15:00Z",
    "created_at": "2026-11-27T10:15:00Z"
  },
  "rng": "example",
  "rng_mode": "example",
  "region": "fr1",
  "version": "1.9.1",
  "error": "",
  "seen_at": "2026-11-27T10:15:00Z"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="UpdatePKIServer"></a>

## UpdatePKIServer

Change the CA server's settings: FIPS 140-3 mode, two-person control. pki.admin.

### Request

```
PATCH https://api.vdrtech.ai/v1/pki/server
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `fips` | body | boolean or null | no | true: the CA server runs in Go's FIPS 140-3 mode (SP 800-90A DRBG); the change restarts its service and takes about a minute. |
| `dual_control` | body | boolean or null | no | true: two-person control for root actions (on at once); false: off, after a second person approves. |

### Examples

```
# Command line
vdr pki update-pki-server

// Go SDK
out, err := c.PKI.UpdatePKIServer(ctx, &vdr.UpdatePKIServerInput{})
```

```
PATCH /v1/pki/server HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
Content-Type: application/json

{
  "fips": true,
  "dual_control": true
}
```

### Answer

`200 OK`, a [PKIServer](#obj-PKIServer) object:

```
{
  "status": "running",
  "registered_domains": [
    "203.0.113.0/24"
  ],
  "address_ranges": [
    "203.0.113.0/24"
  ],
  "fips": true,
  "dual_control": true,
  "ceremony": {
    "id": "001",
    "action": "example",
    "object": "example",
    "request": "example",
    "status": "running",
    "requested_by": "example",
    "approved_by": "example",
    "result": "example",
    "expires_at": "2026-11-27T10:15:00Z",
    "decided_at": "2026-11-27T10:15:00Z",
    "created_at": "2026-11-27T10:15:00Z"
  },
  "rng": "example",
  "rng_mode": "example",
  "region": "fr1",
  "version": "1.9.1",
  "error": "",
  "seen_at": "2026-11-27T10:15:00Z"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="ListCertificateAuthorities"></a>

## ListCertificateAuthorities

The CAs.

### Request

```
GET https://api.vdrtech.ai/v1/pki/cas
```

### Examples

```
# Command line
vdr pki list-certificate-authorities

// Go SDK
out, err := c.PKI.ListCertificateAuthorities(ctx)
```

```
GET /v1/pki/cas HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [PKICAList](#obj-PKICAList) object:

```
{
  "items": [
    {
      "id": "001",
      "name": "web-1",
      "profile": "example",
      "purposes": [
        "203.0.113.0/24"
      ],
      "scope": {
        "dns": [
          "203.0.113.0/24"
        ],
        "ips": [
          "203.0.113.0/24"
        ],
        "emails": [
          "203.0.113.0/24"
        ],
        "uris": [
          "203.0.113.0/24"
        ]
      },
      "status": "running",
      "crl_base": "example",
      "key_source": "example",
      "scep": "example",
      "est": "example",
      "acme_directory": "example",
      "roots": [
        {
          "chain": null,
          "purpose": null,
          "algorithm": null,
          "serial": null,
          "not_after": null,
          "pem": null
        }
      ],
      "intermediates": [
        {
          "chain": null,
          "purpose": null,
          "algorithm": null,
          "serial": null,
          "not_after": null,
          "pem": null
        }
      ],
      "created_by": "ana@example.com",
      "created_at": "2026-11-27T10:15:00Z",
      "ceremony": {
        "id": "001",
        "action": "example",
        "object": "example",
        "request": "example",
        "status": "running",
        "requested_by": "example",
        "approved_by": "example",
        "result": "example",
        "expires_at": "2026-11-27T10:15:00Z",
        "decided_at": "2026-11-27T10:15:00Z",
        "created_at": "2026-11-27T10:15:00Z"
      }
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="CreateCertificateAuthority"></a>

## CreateCertificateAuthority

Make a CA: a root for each chain of the profile and an intermediate for each purpose. The keys are made on the CA server and never leave it in plain form. pki.admin.

### Request

```
POST https://api.vdrtech.ai/v1/pki/cas
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `name` | body | string | yes | 2 to 60 characters, unique in the organisation. |
| `profile` | body | string | yes | dual/v1, pq/v1 or classical/v1. |
| `purposes` | body | array of string | yes | One or more of server, client, smime, codesign: one intermediate for each, under each root. |
| `algorithms` | body | PKIAlgorithms or null | no | Optional: the CA's own root and intermediate algorithms. |
| `scope` | body | PKIScope | no | What the CA may issue to. Domains and mail domains must be under your registered domains (GetPKIServer). With no domains and no mail domains, the CA gets every registered domain. |

### Examples

```
# Command line
vdr pki create-certificate-authority --name web-1 --profile example --purposes '["203.0.113.0/24"]'

// Go SDK
out, err := c.PKI.CreateCertificateAuthority(ctx, &vdr.CreatePKICAInput{Name: "web-1", Profile: "example", Purposes: []string{"env"}})
```

```
POST /v1/pki/cas HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
Content-Type: application/json

{
  "name": "web-1",
  "profile": "example",
  "purposes": [
    "203.0.113.0/24"
  ],
  "algorithms": {
    "pq_root": "example",
    "pq_intermediate": "example",
    "classical_root": "example",
    "classical_intermediate": "example"
  },
  "scope": {
    "dns": [
      "203.0.113.0/24"
    ],
    "ips": [
      "203.0.113.0/24"
    ],
    "emails": [
      "203.0.113.0/24"
    ],
    "uris": [
      "203.0.113.0/24"
    ]
  }
}
```

### Answer

`201 Created`, a [PKICA](#obj-PKICA) object:

```
{
  "id": "001",
  "name": "web-1",
  "profile": "example",
  "purposes": [
    "203.0.113.0/24"
  ],
  "scope": {
    "dns": [
      "203.0.113.0/24"
    ],
    "ips": [
      "203.0.113.0/24"
    ],
    "emails": [
      "203.0.113.0/24"
    ],
    "uris": [
      "203.0.113.0/24"
    ]
  },
  "status": "running",
  "crl_base": "example",
  "key_source": "example",
  "scep": "example",
  "est": "example",
  "acme_directory": "example",
  "roots": [
    {
      "chain": "example",
      "purpose": "example",
      "algorithm": "example",
      "serial": "example",
      "not_after": "2026-11-27T10:15:00Z",
      "pem": "example"
    }
  ],
  "intermediates": [
    {
      "chain": "example",
      "purpose": "example",
      "algorithm": "example",
      "serial": "example",
      "not_after": "2026-11-27T10:15:00Z",
      "pem": "example"
    }
  ],
  "created_by": "ana@example.com",
  "created_at": "2026-11-27T10:15:00Z",
  "ceremony": {
    "id": "001",
    "action": "example",
    "object": "example",
    "request": "example",
    "status": "running",
    "requested_by": "example",
    "approved_by": "example",
    "result": "example",
    "expires_at": "2026-11-27T10:15:00Z",
    "decided_at": "2026-11-27T10:15:00Z",
    "created_at": "2026-11-27T10:15:00Z"
  }
}
```

Errors: see [errors and limits](api-errors.md).

<a id="GetCertificateAuthority"></a>

## GetCertificateAuthority

One CA with its root and intermediate certificates.

### Request

```
GET https://api.vdrtech.ai/v1/pki/cas/{id}
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The resource ID or the numeric ID. |

### Examples

```
# Command line
vdr pki get-certificate-authority --id 001

// Go SDK
out, err := c.PKI.GetCertificateAuthority(ctx, &vdr.IDInput{ID: "001"})
```

```
GET /v1/pki/cas/001 HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [PKICA](#obj-PKICA) object:

```
{
  "id": "001",
  "name": "web-1",
  "profile": "example",
  "purposes": [
    "203.0.113.0/24"
  ],
  "scope": {
    "dns": [
      "203.0.113.0/24"
    ],
    "ips": [
      "203.0.113.0/24"
    ],
    "emails": [
      "203.0.113.0/24"
    ],
    "uris": [
      "203.0.113.0/24"
    ]
  },
  "status": "running",
  "crl_base": "example",
  "key_source": "example",
  "scep": "example",
  "est": "example",
  "acme_directory": "example",
  "roots": [
    {
      "chain": "example",
      "purpose": "example",
      "algorithm": "example",
      "serial": "example",
      "not_after": "2026-11-27T10:15:00Z",
      "pem": "example"
    }
  ],
  "intermediates": [
    {
      "chain": "example",
      "purpose": "example",
      "algorithm": "example",
      "serial": "example",
      "not_after": "2026-11-27T10:15:00Z",
      "pem": "example"
    }
  ],
  "created_by": "ana@example.com",
  "created_at": "2026-11-27T10:15:00Z",
  "ceremony": {
    "id": "001",
    "action": "example",
    "object": "example",
    "request": "example",
    "status": "running",
    "requested_by": "example",
    "approved_by": "example",
    "result": "example",
    "expires_at": "2026-11-27T10:15:00Z",
    "decided_at": "2026-11-27T10:15:00Z",
    "created_at": "2026-11-27T10:15:00Z"
  }
}
```

Errors: see [errors and limits](api-errors.md).

<a id="UpdateCertificateAuthorityScope"></a>

## UpdateCertificateAuthorityScope

Replace what the CA may issue to. It takes effect at once. pki.admin.

### Request

```
PUT https://api.vdrtech.ai/v1/pki/cas/{id}/scope
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The CA ID. |
| `dns` | body | array of string | no |  |
| `ips` | body | array of string | no |  |
| `emails` | body | array of string | no |  |
| `uris` | body | array of string | no |  |

### Examples

```
# Command line
vdr pki update-certificate-authority-scope --id 001

// Go SDK
out, err := c.PKI.UpdateCertificateAuthorityScope(ctx, &vdr.UpdatePKIScopeInput{ID: "001"})
```

```
PUT /v1/pki/cas/001/scope HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
Content-Type: application/json

{
  "dns": [
    "203.0.113.0/24"
  ],
  "ips": [
    "203.0.113.0/24"
  ],
  "emails": [
    "203.0.113.0/24"
  ],
  "uris": [
    "203.0.113.0/24"
  ]
}
```

### Answer

`200 OK`, a [PKICA](#obj-PKICA) object:

```
{
  "id": "001",
  "name": "web-1",
  "profile": "example",
  "purposes": [
    "203.0.113.0/24"
  ],
  "scope": {
    "dns": [
      "203.0.113.0/24"
    ],
    "ips": [
      "203.0.113.0/24"
    ],
    "emails": [
      "203.0.113.0/24"
    ],
    "uris": [
      "203.0.113.0/24"
    ]
  },
  "status": "running",
  "crl_base": "example",
  "key_source": "example",
  "scep": "example",
  "est": "example",
  "acme_directory": "example",
  "roots": [
    {
      "chain": "example",
      "purpose": "example",
      "algorithm": "example",
      "serial": "example",
      "not_after": "2026-11-27T10:15:00Z",
      "pem": "example"
    }
  ],
  "intermediates": [
    {
      "chain": "example",
      "purpose": "example",
      "algorithm": "example",
      "serial": "example",
      "not_after": "2026-11-27T10:15:00Z",
      "pem": "example"
    }
  ],
  "created_by": "ana@example.com",
  "created_at": "2026-11-27T10:15:00Z",
  "ceremony": {
    "id": "001",
    "action": "example",
    "object": "example",
    "request": "example",
    "status": "running",
    "requested_by": "example",
    "approved_by": "example",
    "result": "example",
    "expires_at": "2026-11-27T10:15:00Z",
    "decided_at": "2026-11-27T10:15:00Z",
    "created_at": "2026-11-27T10:15:00Z"
  }
}
```

Errors: see [errors and limits](api-errors.md).

<a id="DisableCertificateAuthority"></a>

## DisableCertificateAuthority

Stop issuing from the CA. Its certificates stay valid and its CRLs stay published. pki.admin.

### Request

```
POST https://api.vdrtech.ai/v1/pki/cas/{id}/disable
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The resource ID or the numeric ID. |

### Examples

```
# Command line
vdr pki disable-certificate-authority --id 001

// Go SDK
out, err := c.PKI.DisableCertificateAuthority(ctx, &vdr.IDInput{ID: "001"})
```

```
POST /v1/pki/cas/001/disable HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [PKICA](#obj-PKICA) object:

```
{
  "id": "001",
  "name": "web-1",
  "profile": "example",
  "purposes": [
    "203.0.113.0/24"
  ],
  "scope": {
    "dns": [
      "203.0.113.0/24"
    ],
    "ips": [
      "203.0.113.0/24"
    ],
    "emails": [
      "203.0.113.0/24"
    ],
    "uris": [
      "203.0.113.0/24"
    ]
  },
  "status": "running",
  "crl_base": "example",
  "key_source": "example",
  "scep": "example",
  "est": "example",
  "acme_directory": "example",
  "roots": [
    {
      "chain": "example",
      "purpose": "example",
      "algorithm": "example",
      "serial": "example",
      "not_after": "2026-11-27T10:15:00Z",
      "pem": "example"
    }
  ],
  "intermediates": [
    {
      "chain": "example",
      "purpose": "example",
      "algorithm": "example",
      "serial": "example",
      "not_after": "2026-11-27T10:15:00Z",
      "pem": "example"
    }
  ],
  "created_by": "ana@example.com",
  "created_at": "2026-11-27T10:15:00Z",
  "ceremony": {
    "id": "001",
    "action": "example",
    "object": "example",
    "request": "example",
    "status": "running",
    "requested_by": "example",
    "approved_by": "example",
    "result": "example",
    "expires_at": "2026-11-27T10:15:00Z",
    "decided_at": "2026-11-27T10:15:00Z",
    "created_at": "2026-11-27T10:15:00Z"
  }
}
```

Errors: see [errors and limits](api-errors.md).

<a id="EnableCertificateAuthority"></a>

## EnableCertificateAuthority

Issue from the CA again. pki.admin.

### Request

```
POST https://api.vdrtech.ai/v1/pki/cas/{id}/enable
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The resource ID or the numeric ID. |

### Examples

```
# Command line
vdr pki enable-certificate-authority --id 001

// Go SDK
out, err := c.PKI.EnableCertificateAuthority(ctx, &vdr.IDInput{ID: "001"})
```

```
POST /v1/pki/cas/001/enable HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [PKICA](#obj-PKICA) object:

```
{
  "id": "001",
  "name": "web-1",
  "profile": "example",
  "purposes": [
    "203.0.113.0/24"
  ],
  "scope": {
    "dns": [
      "203.0.113.0/24"
    ],
    "ips": [
      "203.0.113.0/24"
    ],
    "emails": [
      "203.0.113.0/24"
    ],
    "uris": [
      "203.0.113.0/24"
    ]
  },
  "status": "running",
  "crl_base": "example",
  "key_source": "example",
  "scep": "example",
  "est": "example",
  "acme_directory": "example",
  "roots": [
    {
      "chain": "example",
      "purpose": "example",
      "algorithm": "example",
      "serial": "example",
      "not_after": "2026-11-27T10:15:00Z",
      "pem": "example"
    }
  ],
  "intermediates": [
    {
      "chain": "example",
      "purpose": "example",
      "algorithm": "example",
      "serial": "example",
      "not_after": "2026-11-27T10:15:00Z",
      "pem": "example"
    }
  ],
  "created_by": "ana@example.com",
  "created_at": "2026-11-27T10:15:00Z",
  "ceremony": {
    "id": "001",
    "action": "example",
    "object": "example",
    "request": "example",
    "status": "running",
    "requested_by": "example",
    "approved_by": "example",
    "result": "example",
    "expires_at": "2026-11-27T10:15:00Z",
    "decided_at": "2026-11-27T10:15:00Z",
    "created_at": "2026-11-27T10:15:00Z"
  }
}
```

Errors: see [errors and limits](api-errors.md).

<a id="IssuePKICertificate"></a>

## IssuePKICertificate

Issue a certificate from a CSR. Its names must be in the CA's scope. pki.issuer.

### Request

```
POST https://api.vdrtech.ai/v1/pki/cas/{id}/certificates
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The CA ID. |
| `csr` | body | string | yes | A PEM certificate request. Its key must be the leaf algorithm of a chain of the CA's profile (ML-DSA-65 or ECDSA P-256). |
| `purpose` | body | string | yes | server, client, smime or codesign. |
| `chain` | body | string | no | pq or classical; empty: the chain that matches the CSR's key. |
| `days` | body | integer | no | The lifetime; 0 is the longest the purpose allows. |

### Examples

```
# Command line
vdr pki issue-pki-certificate --id 001 --csr example --purpose example

// Go SDK
out, err := c.PKI.IssuePKICertificate(ctx, &vdr.IssuePKICertificateInput{ID: "001", CSR: "example", Purpose: "example"})
```

```
POST /v1/pki/cas/001/certificates HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
Content-Type: application/json

{
  "csr": "example",
  "purpose": "example",
  "chain": "example",
  "days": 1
}
```

### Answer

`200 OK`, a [PKICertificate](#obj-PKICertificate) object:

```
{
  "id": "001",
  "ca_id": "vm-3f9a2c7d1e04",
  "serial": "example",
  "chain": "example",
  "purpose": "example",
  "algorithm": "example",
  "subject": "ana@example.com",
  "dns": [
    "203.0.113.0/24"
  ],
  "ips": [
    "203.0.113.0/24"
  ],
  "emails": [
    "203.0.113.0/24"
  ],
  "uris": [
    "203.0.113.0/24"
  ],
  "not_before": "2026-11-27T10:15:00Z",
  "not_after": "2026-11-27T10:15:00Z",
  "renew_after": "2026-11-27T10:15:00Z",
  "status": "running",
  "revoked_at": "2026-11-27T10:15:00Z",
  "reason": "example",
  "replaces": "example",
  "created_by": "ana@example.com",
  "created_at": "2026-11-27T10:15:00Z",
  "cert_pem": "example",
  "chain_pem": "example"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="GetPKIRevocationList"></a>

## GetPKIRevocationList

The current CRL of one intermediate (made again when older than an hour or after a revocation).

### Request

```
GET https://api.vdrtech.ai/v1/pki/cas/{id}/crl
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The CA ID. |
| `chain` | query | string | yes | pq or classical. |
| `purpose` | query | string | yes | server, client, smime or codesign. |

### Examples

```
# Command line
vdr pki get-pki-revocation-list --id 001 --chain example --purpose example

// Go SDK
out, err := c.PKI.GetPKIRevocationList(ctx, &vdr.GetPKICRLInput{ID: "001", Chain: "example", Purpose: "example"})
```

```
GET /v1/pki/cas/001/crl?purpose=example HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [PKICRL](#obj-PKICRL) object:

```
{
  "ca_id": "vm-3f9a2c7d1e04",
  "chain": "example",
  "purpose": "example",
  "number": 1,
  "this_update": "2026-11-27T10:15:00Z",
  "url": "example",
  "pem": "example"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="ListPKICertificates"></a>

## ListPKICertificates

The certificates, the newest first. Filters apply together.

### Request

```
GET https://api.vdrtech.ai/v1/pki/certificates
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `ca_id` | query | string | no | Only this CA. |
| `status` | query | string | no | valid, revoked or expired. |
| `expiring_days` | query | integer | no | Only valid certificates that expire within this many days. |
| `due` | query | boolean | no | Only valid certificates past their renew_after time. |
| `limit` | query | integer | no | 1 to 1,000; default 200. The newest first. |
| `after` | query | string | no | next_after of the previous page. |

### Examples

```
# Command line
vdr pki list-pki-certificates

// Go SDK
out, err := c.PKI.ListPKICertificates(ctx, &vdr.ListPKICertificatesInput{})
```

```
GET /v1/pki/certificates HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [PKICertificateList](#obj-PKICertificateList) object:

```
{
  "items": [
    {
      "id": "001",
      "ca_id": "vm-3f9a2c7d1e04",
      "serial": "example",
      "chain": "example",
      "purpose": "example",
      "algorithm": "example",
      "subject": "ana@example.com",
      "dns": [
        "203.0.113.0/24"
      ],
      "ips": [
        "203.0.113.0/24"
      ],
      "emails": [
        "203.0.113.0/24"
      ],
      "uris": [
        "203.0.113.0/24"
      ],
      "not_before": "2026-11-27T10:15:00Z",
      "not_after": "2026-11-27T10:15:00Z",
      "renew_after": "2026-11-27T10:15:00Z",
      "status": "running",
      "revoked_at": "2026-11-27T10:15:00Z",
      "reason": "example",
      "replaces": "example",
      "created_by": "ana@example.com",
      "created_at": "2026-11-27T10:15:00Z",
      "cert_pem": "example",
      "chain_pem": "example"
    }
  ],
  "next_after": "example"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="GetPKICertificate"></a>

## GetPKICertificate

One certificate with its PEM and chain.

### Request

```
GET https://api.vdrtech.ai/v1/pki/certificates/{id}
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The resource ID or the numeric ID. |

### Examples

```
# Command line
vdr pki get-pki-certificate --id 001

// Go SDK
out, err := c.PKI.GetPKICertificate(ctx, &vdr.IDInput{ID: "001"})
```

```
GET /v1/pki/certificates/001 HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [PKICertificate](#obj-PKICertificate) object:

```
{
  "id": "001",
  "ca_id": "vm-3f9a2c7d1e04",
  "serial": "example",
  "chain": "example",
  "purpose": "example",
  "algorithm": "example",
  "subject": "ana@example.com",
  "dns": [
    "203.0.113.0/24"
  ],
  "ips": [
    "203.0.113.0/24"
  ],
  "emails": [
    "203.0.113.0/24"
  ],
  "uris": [
    "203.0.113.0/24"
  ],
  "not_before": "2026-11-27T10:15:00Z",
  "not_after": "2026-11-27T10:15:00Z",
  "renew_after": "2026-11-27T10:15:00Z",
  "status": "running",
  "revoked_at": "2026-11-27T10:15:00Z",
  "reason": "example",
  "replaces": "example",
  "created_by": "ana@example.com",
  "created_at": "2026-11-27T10:15:00Z",
  "cert_pem": "example",
  "chain_pem": "example"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="RenewPKICertificate"></a>

## RenewPKICertificate

Issue the successor of a certificate from a new CSR with the same names, on the same chain and purpose. pki.issuer.

### Request

```
POST https://api.vdrtech.ai/v1/pki/certificates/{id}/renew
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The certificate ID. |
| `csr` | body | string | yes | A PEM certificate request with a new key and the same names. |
| `days` | body | integer | no | 0 is the longest the purpose allows. |
| `revoke_old` | body | boolean | no | Revoke the old certificate (reason superseded) when the new one is issued. |

### Examples

```
# Command line
vdr pki renew-pki-certificate --id 001 --csr example

// Go SDK
out, err := c.PKI.RenewPKICertificate(ctx, &vdr.RenewPKICertificateInput{ID: "001", CSR: "example"})
```

```
POST /v1/pki/certificates/001/renew HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
Content-Type: application/json

{
  "csr": "example",
  "days": 1,
  "revoke_old": true
}
```

### Answer

`200 OK`, a [PKICertificate](#obj-PKICertificate) object:

```
{
  "id": "001",
  "ca_id": "vm-3f9a2c7d1e04",
  "serial": "example",
  "chain": "example",
  "purpose": "example",
  "algorithm": "example",
  "subject": "ana@example.com",
  "dns": [
    "203.0.113.0/24"
  ],
  "ips": [
    "203.0.113.0/24"
  ],
  "emails": [
    "203.0.113.0/24"
  ],
  "uris": [
    "203.0.113.0/24"
  ],
  "not_before": "2026-11-27T10:15:00Z",
  "not_after": "2026-11-27T10:15:00Z",
  "renew_after": "2026-11-27T10:15:00Z",
  "status": "running",
  "revoked_at": "2026-11-27T10:15:00Z",
  "reason": "example",
  "replaces": "example",
  "created_by": "ana@example.com",
  "created_at": "2026-11-27T10:15:00Z",
  "cert_pem": "example",
  "chain_pem": "example"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="RevokePKICertificate"></a>

## RevokePKICertificate

Revoke a certificate. Its CRL is made again at once. pki.issuer.

### Request

```
POST https://api.vdrtech.ai/v1/pki/certificates/{id}/revoke
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The certificate ID. |
| `reason` | body | string | no | unspecified (default), keyCompromise, affiliationChanged, superseded, cessationOfOperation or certificateHold is refused. |

### Examples

```
# Command line
vdr pki revoke-pki-certificate --id 001

// Go SDK
out, err := c.PKI.RevokePKICertificate(ctx, &vdr.RevokePKICertificateInput{ID: "001"})
```

```
POST /v1/pki/certificates/001/revoke HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
Content-Type: application/json

{
  "reason": "example"
}
```

### Answer

`200 OK`, a [PKICertificate](#obj-PKICertificate) object:

```
{
  "id": "001",
  "ca_id": "vm-3f9a2c7d1e04",
  "serial": "example",
  "chain": "example",
  "purpose": "example",
  "algorithm": "example",
  "subject": "ana@example.com",
  "dns": [
    "203.0.113.0/24"
  ],
  "ips": [
    "203.0.113.0/24"
  ],
  "emails": [
    "203.0.113.0/24"
  ],
  "uris": [
    "203.0.113.0/24"
  ],
  "not_before": "2026-11-27T10:15:00Z",
  "not_after": "2026-11-27T10:15:00Z",
  "renew_after": "2026-11-27T10:15:00Z",
  "status": "running",
  "revoked_at": "2026-11-27T10:15:00Z",
  "reason": "example",
  "replaces": "example",
  "created_by": "ana@example.com",
  "created_at": "2026-11-27T10:15:00Z",
  "cert_pem": "example",
  "chain_pem": "example"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="ListACMEBindingKeys"></a>

## ListACMEBindingKeys

The ACME binding keys of a CA.

### Request

```
GET https://api.vdrtech.ai/v1/pki/cas/{id}/acme-keys
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The resource ID or the numeric ID. |

### Examples

```
# Command line
vdr pki list-acme-binding-keys --id 001

// Go SDK
out, err := c.PKI.ListACMEBindingKeys(ctx, &vdr.IDInput{ID: "001"})
```

```
GET /v1/pki/cas/001/acme-keys HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, an [ACMEBindingKeyList](#obj-ACMEBindingKeyList) object:

```
{
  "items": [
    {
      "kid": "example",
      "ca_id": "vm-3f9a2c7d1e04",
      "note": "example",
      "directory": "example",
      "accounts": 1,
      "created_by": "ana@example.com",
      "created_at": "2026-11-27T10:15:00Z",
      "last_used": "2026-11-27T10:15:00Z"
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="CreateACMEBindingKey"></a>

## CreateACMEBindingKey

Make an ACME external account binding key for a CA. An ACME client registers with it and then gets server certificates for names in the CA's scope, after a challenge that the CA server checks inside your network. pki.issuer.

### Request

```
POST https://api.vdrtech.ai/v1/pki/cas/{id}/acme-keys
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The CA ID. |
| `note` | body | string | no | What the key is for, up to 200 characters. |

### Examples

```
# Command line
vdr pki create-acme-binding-key --id 001

// Go SDK
out, err := c.PKI.CreateACMEBindingKey(ctx, &vdr.CreateACMEBindingKeyInput{ID: "001"})
```

```
POST /v1/pki/cas/001/acme-keys HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
Content-Type: application/json

{
  "note": "example"
}
```

### Answer

`201 Created`, an [ACMEBindingKeySecret](#obj-ACMEBindingKeySecret) object:

```
{
  "kid": "example",
  "hmac_key": "example",
  "directory": "example"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="DeleteACMEBindingKey"></a>

## DeleteACMEBindingKey

Delete a binding key. The ACME accounts made with it stop at once. pki.issuer.

### Request

```
DELETE https://api.vdrtech.ai/v1/pki/acme-keys/{kid}
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `kid` | path | string | yes |  |

### Examples

```
# Command line
vdr pki delete-acme-binding-key --kid example

// Go SDK
err := c.PKI.DeleteACMEBindingKey(ctx, &vdr.ACMEBindingKeyInput{KID: "example"})
```

```
DELETE /v1/pki/acme-keys/example HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`204 No Content`, no body.

Errors: see [errors and limits](api-errors.md).

<a id="ListESTEnrollmentCredentials"></a>

## ListESTEnrollmentCredentials

The EST enrollment credentials of a CA.

### Request

```
GET https://api.vdrtech.ai/v1/pki/cas/{id}/est-credentials
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The resource ID or the numeric ID. |

### Examples

```
# Command line
vdr pki list-est-enrollment-credentials --id 001

// Go SDK
out, err := c.PKI.ListESTEnrollmentCredentials(ctx, &vdr.IDInput{ID: "001"})
```

```
GET /v1/pki/cas/001/est-credentials HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, an [ESTEnrollmentCredentialList](#obj-ESTEnrollmentCredentialList) object:

```
{
  "items": [
    {
      "username": "c42_shop__app",
      "ca_id": "vm-3f9a2c7d1e04",
      "purpose": "example",
      "url": "example",
      "note": "example",
      "created_by": "ana@example.com",
      "created_at": "2026-11-27T10:15:00Z",
      "last_used": "2026-11-27T10:15:00Z"
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="CreateESTEnrollmentCredential"></a>

## CreateESTEnrollmentCredential

Make an EST (RFC 7030) enrollment credential for devices: HTTP Basic on https://pki.vdrtech.ai/.well-known/est/&lt;ca&gt;/simpleenroll. Names in the CSR must be in the CA's scope; a re-enroll must name exactly the names of a valid certificate. pki.issuer.

### Request

```
POST https://api.vdrtech.ai/v1/pki/cas/{id}/est-credentials
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The CA ID. |
| `purpose` | body | string | yes | server or client. The CA must have this purpose. |
| `note` | body | string | no | What the credential is for, up to 200 characters. |

### Examples

```
# Command line
vdr pki create-est-enrollment-credential --id 001 --purpose example

// Go SDK
out, err := c.PKI.CreateESTEnrollmentCredential(ctx, &vdr.CreateESTEnrollmentCredentialInput{ID: "001", Purpose: "example"})
```

```
POST /v1/pki/cas/001/est-credentials HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
Content-Type: application/json

{
  "purpose": "example",
  "note": "example"
}
```

### Answer

`201 Created`, an [ESTEnrollmentCredentialSecret](#obj-ESTEnrollmentCredentialSecret) object:

```
{
  "username": "c42_shop__app",
  "password": "Yq8…(shown once)",
  "url": "example",
  "purpose": "example"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="DeleteESTEnrollmentCredential"></a>

## DeleteESTEnrollmentCredential

Delete an enrollment credential. It stops at once. pki.issuer.

### Request

```
DELETE https://api.vdrtech.ai/v1/pki/est-credentials/{username}
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `username` | path | string | yes |  |

### Examples

```
# Command line
vdr pki delete-est-enrollment-credential --username c42_shop__app

// Go SDK
err := c.PKI.DeleteESTEnrollmentCredential(ctx, &vdr.ESTEnrollmentCredentialInput{Username: "c42_shop__app"})
```

```
DELETE /v1/pki/est-credentials/c42_shop__app HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`204 No Content`, no body.

Errors: see [errors and limits](api-errors.md).

<a id="ListSCEPChallenges"></a>

## ListSCEPChallenges

The SCEP challenge passwords of a CA.

### Request

```
GET https://api.vdrtech.ai/v1/pki/cas/{id}/scep-challenges
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The resource ID or the numeric ID. |

### Examples

```
# Command line
vdr pki list-scep-challenges --id 001

// Go SDK
out, err := c.PKI.ListSCEPChallenges(ctx, &vdr.IDInput{ID: "001"})
```

```
GET /v1/pki/cas/001/scep-challenges HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [SCEPChallengeList](#obj-SCEPChallengeList) object:

```
{
  "items": [
    {
      "id": "001",
      "ca_id": "vm-3f9a2c7d1e04",
      "url": "example",
      "note": "example",
      "created_by": "ana@example.com",
      "created_at": "2026-11-27T10:15:00Z",
      "last_used": "2026-11-27T10:15:00Z"
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="CreateSCEPChallenge"></a>

## CreateSCEPChallenge

Make a static SCEP (RFC 8894) challenge for an MDM profile. The first one turns SCEP on: the CA server makes an RSA key for SCEP only (the RA). SCEP issues client certificates on the classical chain to RSA device keys (SCEP encrypts the reply to the device key). pki.issuer.

### Request

```
POST https://api.vdrtech.ai/v1/pki/cas/{id}/scep-challenges
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The CA ID. It needs the profile dual/v2 or classical/v2 and the purpose client. |
| `note` | body | string | no | What the challenge is for, up to 200 characters. |

### Examples

```
# Command line
vdr pki create-scep-challenge --id 001

// Go SDK
out, err := c.PKI.CreateSCEPChallenge(ctx, &vdr.CreateSCEPChallengeInput{ID: "001"})
```

```
POST /v1/pki/cas/001/scep-challenges HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
Content-Type: application/json

{
  "note": "example"
}
```

### Answer

`201 Created`, a [SCEPChallengeSecret](#obj-SCEPChallengeSecret) object:

```
{
  "id": "001",
  "challenge": "example",
  "url": "example",
  "root_thumbprint": "example",
  "ra_fingerprint": "example"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="DeleteSCEPChallenge"></a>

## DeleteSCEPChallenge

Delete a challenge. It stops at once; renewals signed by a valid certificate go on. pki.issuer.

### Request

```
DELETE https://api.vdrtech.ai/v1/pki/scep-challenges/{challenge_id}
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `challenge_id` | path | string | yes |  |

### Examples

```
# Command line
vdr pki delete-scep-challenge --challenge-id vm-3f9a2c7d1e04

// Go SDK
err := c.PKI.DeleteSCEPChallenge(ctx, &vdr.SCEPChallengeInput{ChallengeID: "vm-3f9a2c7d1e04"})
```

```
DELETE /v1/pki/scep-challenges/vm-3f9a2c7d1e04 HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`204 No Content`, no body.

Errors: see [errors and limits](api-errors.md).

<a id="ListPKIBindServices"></a>

## ListPKIBindServices

The services that can take certificates from your PKI through a binding, and which are available now.

### Request

```
GET https://api.vdrtech.ai/v1/pki/bind-services
```

### Examples

```
# Command line
vdr pki list-pki-bind-services

// Go SDK
out, err := c.PKI.ListPKIBindServices(ctx)
```

```
GET /v1/pki/bind-services HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [PKIBindServiceList](#obj-PKIBindServiceList) object:

```
{
  "items": [
    {
      "key": "micro",
      "name": "web-1",
      "available": true
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="ListPKIBindings"></a>

## ListPKIBindings

The service bindings.

### Request

```
GET https://api.vdrtech.ai/v1/pki/bindings
```

### Examples

```
# Command line
vdr pki list-pki-bindings

// Go SDK
out, err := c.PKI.ListPKIBindings(ctx)
```

```
GET /v1/pki/bindings HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [PKIBindingList](#obj-PKIBindingList) object:

```
{
  "items": [
    {
      "id": "001",
      "service": "compute",
      "ca_id": "vm-3f9a2c7d1e04",
      "purpose": "example",
      "names": {
        "cn": "example",
        "dns": [
          "203.0.113.0/24"
        ],
        "ips": [
          "203.0.113.0/24"
        ],
        "uris": [
          "203.0.113.0/24"
        ]
      },
      "chains": [
        "203.0.113.0/24"
      ],
      "endpoint": "example",
      "certificates": [
        {
          "id": null,
          "chain": null,
          "serial": null,
          "not_after": null,
          "renew_after": null
        }
      ],
      "created_by": "ana@example.com",
      "created_at": "2026-11-27T10:15:00Z",
      "seen_at": "2026-11-27T10:15:00Z",
      "seen_from": "example"
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="GetPKIBinding"></a>

## GetPKIBinding

One binding with its newest certificates and when they are due.

### Request

```
GET https://api.vdrtech.ai/v1/pki/bindings/{id}
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The resource ID or the numeric ID. |

### Examples

```
# Command line
vdr pki get-pki-binding --id 001

// Go SDK
out, err := c.PKI.GetPKIBinding(ctx, &vdr.IDInput{ID: "001"})
```

```
GET /v1/pki/bindings/001 HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [PKIBinding](#obj-PKIBinding) object:

```
{
  "id": "001",
  "service": "compute",
  "ca_id": "vm-3f9a2c7d1e04",
  "purpose": "example",
  "names": {
    "cn": "example",
    "dns": [
      "203.0.113.0/24"
    ],
    "ips": [
      "203.0.113.0/24"
    ],
    "uris": [
      "203.0.113.0/24"
    ]
  },
  "chains": [
    "203.0.113.0/24"
  ],
  "endpoint": "example",
  "certificates": [
    {
      "id": "001",
      "chain": "example",
      "serial": "example",
      "not_after": "2026-11-27T10:15:00Z",
      "renew_after": "2026-11-27T10:15:00Z"
    }
  ],
  "created_by": "ana@example.com",
  "created_at": "2026-11-27T10:15:00Z",
  "seen_at": "2026-11-27T10:15:00Z",
  "seen_from": "example"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="CreatePKIBinding"></a>

## CreatePKIBinding

Bind a service to a CA: its names, purpose and chains. The service gets its certificates with the binding token (no challenge), renews them before they are due and reloads them without a restart (vdr-pki-bind). pki.admin.

### Request

```
POST https://api.vdrtech.ai/v1/pki/bindings
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `service` | body | string | yes | custom:&lt;name&gt; (your own service), or a key of ListPKIBindServices. One binding for each service. |
| `ca_id` | body | string | yes |  |
| `purpose` | body | string | yes | server or client. |
| `cn` | body | string | no |  |
| `dns` | body | array of string | no | In the CA's scope. |
| `ips` | body | array of string | no | In the CA's scope. |
| `uris` | body | array of string | no | In the CA's scope. |
| `chains` | body | array of string | no | pq, classical; empty: every chain of the CA's profile. |

### Examples

```
# Command line
vdr pki create-pki-binding --service compute --ca-id vm-3f9a2c7d1e04 --purpose example

// Go SDK
out, err := c.PKI.CreatePKIBinding(ctx, &vdr.CreatePKIBindingInput{Service: "compute", CAID: "vm-3f9a2c7d1e04", Purpose: "example"})
```

```
POST /v1/pki/bindings HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
Content-Type: application/json

{
  "service": "compute",
  "ca_id": "vm-3f9a2c7d1e04",
  "purpose": "example",
  "cn": "example",
  "dns": [
    "203.0.113.0/24"
  ],
  "ips": [
    "203.0.113.0/24"
  ],
  "uris": [
    "203.0.113.0/24"
  ],
  "chains": [
    "203.0.113.0/24"
  ]
}
```

### Answer

`201 Created`, a [PKIBindingSecret](#obj-PKIBindingSecret) object:

```
{
  "token": "example"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="DeletePKIBinding"></a>

## DeletePKIBinding

Delete a binding: its token stops at once. With revoke, its valid certificates are revoked too. pki.admin.

### Request

```
DELETE https://api.vdrtech.ai/v1/pki/bindings/{id}
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes |  |
| `revoke` | query | boolean | no | Also revoke the binding's valid certificates (cessationOfOperation). |

### Examples

```
# Command line
vdr pki delete-pki-binding --id 001

// Go SDK
err := c.PKI.DeletePKIBinding(ctx, &vdr.DeletePKIBindingInput{ID: "001"})
```

```
DELETE /v1/pki/bindings/001 HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`204 No Content`, no body.

Errors: see [errors and limits](api-errors.md).

<a id="ListPKICeremonies"></a>

## ListPKICeremonies

The root actions under two-person control, the newest first.

### Request

```
GET https://api.vdrtech.ai/v1/pki/ceremonies
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `status` | query | string | no | pending, done, rejected, failed or expired. |

### Examples

```
# Command line
vdr pki list-pki-ceremonies

// Go SDK
out, err := c.PKI.ListPKICeremonies(ctx, &vdr.ListPKICeremoniesInput{})
```

```
GET /v1/pki/ceremonies HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [PKICeremonyList](#obj-PKICeremonyList) object:

```
{
  "items": [
    {
      "id": "001",
      "action": "example",
      "object": "example",
      "request": "example",
      "status": "running",
      "requested_by": "example",
      "approved_by": "example",
      "result": "example",
      "expires_at": "2026-11-27T10:15:00Z",
      "decided_at": "2026-11-27T10:15:00Z",
      "created_at": "2026-11-27T10:15:00Z"
    }
  ]
}
```

Errors: see [errors and limits](api-errors.md).

<a id="GetPKICeremony"></a>

## GetPKICeremony

One ceremony.

### Request

```
GET https://api.vdrtech.ai/v1/pki/ceremonies/{id}
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The resource ID or the numeric ID. |

### Examples

```
# Command line
vdr pki get-pki-ceremony --id 001

// Go SDK
out, err := c.PKI.GetPKICeremony(ctx, &vdr.IDInput{ID: "001"})
```

```
GET /v1/pki/ceremonies/001 HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [PKICeremony](#obj-PKICeremony) object:

```
{
  "id": "001",
  "action": "example",
  "object": "example",
  "request": "example",
  "status": "running",
  "requested_by": "example",
  "approved_by": "example",
  "result": "example",
  "expires_at": "2026-11-27T10:15:00Z",
  "decided_at": "2026-11-27T10:15:00Z",
  "created_at": "2026-11-27T10:15:00Z"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="ApprovePKICeremony"></a>

## ApprovePKICeremony

Approve a pending ceremony and run its operation. A different person from the requester, within 24 hours. pki.issuer.

### Request

```
POST https://api.vdrtech.ai/v1/pki/ceremonies/{id}/approve
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The resource ID or the numeric ID. |

### Examples

```
# Command line
vdr pki approve-pki-ceremony --id 001

// Go SDK
out, err := c.PKI.ApprovePKICeremony(ctx, &vdr.IDInput{ID: "001"})
```

```
POST /v1/pki/ceremonies/001/approve HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [PKICeremony](#obj-PKICeremony) object:

```
{
  "id": "001",
  "action": "example",
  "object": "example",
  "request": "example",
  "status": "running",
  "requested_by": "example",
  "approved_by": "example",
  "result": "example",
  "expires_at": "2026-11-27T10:15:00Z",
  "decided_at": "2026-11-27T10:15:00Z",
  "created_at": "2026-11-27T10:15:00Z"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="RejectPKICeremony"></a>

## RejectPKICeremony

Reject or withdraw a pending ceremony. pki.issuer.

### Request

```
POST https://api.vdrtech.ai/v1/pki/ceremonies/{id}/reject
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `id` | path | string | yes | The resource ID or the numeric ID. |

### Examples

```
# Command line
vdr pki reject-pki-ceremony --id 001

// Go SDK
out, err := c.PKI.RejectPKICeremony(ctx, &vdr.IDInput{ID: "001"})
```

```
POST /v1/pki/ceremonies/001/reject HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [PKICeremony](#obj-PKICeremony) object:

```
{
  "id": "001",
  "action": "example",
  "object": "example",
  "request": "example",
  "status": "running",
  "requested_by": "example",
  "approved_by": "example",
  "result": "example",
  "expires_at": "2026-11-27T10:15:00Z",
  "decided_at": "2026-11-27T10:15:00Z",
  "created_at": "2026-11-27T10:15:00Z"
}
```

Errors: see [errors and limits](api-errors.md).

<a id="ListPKIAudit"></a>

## ListPKIAudit

The hash-chained audit log: every CA, scope, issue, renewal and revocation, with the actor and the role. The oldest first.

### Request

```
GET https://api.vdrtech.ai/v1/pki/audit
```

| Parameter | In | Type | Required | Description |
|---|---|---|---|---|
| `after_seq` | query | integer | no | Only records after this sequence number. |
| `limit` | query | integer | no | 1 to 5,000; default 1,000. The oldest first. |

### Examples

```
# Command line
vdr pki list-pki-audit

// Go SDK
out, err := c.PKI.ListPKIAudit(ctx, &vdr.ListPKIAuditInput{})
```

```
GET /v1/pki/audit HTTP/1.1
Host: api.vdrtech.ai
Authorization: VDR1-HMAC-SHA256 Credential=VDRKZ4NMEQ2QX7LJ3B5A/20261127, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=…
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: …
```

### Answer

`200 OK`, a [PKIAudit](#obj-PKIAudit) object:

```
{
  "items": [
    {
      "seq": 1,
      "time": "2026-11-27T10:15:00Z",
      "actor": "example",
      "role": "operator",
      "action": "example",
      "object": "example",
      "hash": "example",
      "line": "example"
    }
  ],
  "prev": "example",
  "chain_ok": true
}
```

Errors: see [errors and limits](api-errors.md).

<a id="objects"></a>

## Objects

<a id="obj-PKIProfileList"></a>

### PKIProfileList

| Field | Type | Description |
|---|---|---|
| `items` | array of [PKIProfile](#obj-PKIProfile) |  |

<a id="obj-PKIServer"></a>

### PKIServer

| Field | Type | Description |
|---|---|---|
| `status` | string | none (no CA server), new, building, kms, ready, failed. |
| `registered_domains` | array of string | Your organisation's registered domains (verified Office domains, verified sign-in domains, active public DNS zones). A CA's domains and mail domains must be these or names under them; a CA made with none gets them all. |
| `address_ranges` | array of string | Your organisation's subnets, to use as IP scope. |
| `fips` | boolean | Your choice: the CA server runs in Go's FIPS 140-3 mode (UpdatePKIServer). |
| `dual_control` | boolean | Two-person control: a second person approves each root action (CA creation, disable, enable, a wider scope, FIPS mode, turning two-person control off). See ListPKICeremonies. |
| `ceremony` | [PKICeremony](#obj-PKICeremony) or null | Set when the change waits for a second person: nothing changed yet. |
| `rng` | string | Where the CA server's key material comes from now, as the CA server reports it. |
| `rng_mode` | string | os (Go crypto/rand: the kernel's getrandom) or fips (Go FIPS 140-3 DRBG); empty when the CA server does not answer. |
| `region` | string |  |
| `version` | string |  |
| `error` | string |  |
| `seen_at` | time or null | The last good check of the CA server. |

<a id="obj-PKICAList"></a>

### PKICAList

| Field | Type | Description |
|---|---|---|
| `items` | array of [PKICA](#obj-PKICA) |  |

<a id="obj-PKICA"></a>

### PKICA

| Field | Type | Description |
|---|---|---|
| `id` | string | pkica-… |
| `name` | string |  |
| `profile` | string |  |
| `purposes` | array of string | server, client, smime, codesign. |
| `scope` | [PKIScope](#obj-PKIScope) | Checked at each issue; a change takes effect at once. |
| `status` | string | active or disabled (issues nothing). |
| `crl_base` | string | Each certificate names its CRL under this address. |
| `key_source` | string | Where the CA's keys were made: software:os (software on the CA server, kernel getrandom) or software:fips (Go FIPS 140-3 DRBG). |
| `scep` | string | The SCEP URL (a dual/v2 or classical/v2 CA with the purpose client). |
| `est` | string | The EST base (RFC 7030). Devices need an enrollment credential: CreateESTEnrollmentCredential. |
| `acme_directory` | string | The ACME directory (a CA with the purpose server). Clients need a binding key: CreateACMEBindingKey. |
| `roots` | array of [PKICACert](#obj-PKICACert) |  |
| `intermediates` | array of [PKICACert](#obj-PKICACert) |  |
| `created_by` | string |  |
| `created_at` | time |  |
| `ceremony` | [PKICeremony](#obj-PKICeremony) or null | Set when the operation waits for a second person (two-person control): nothing changed yet. For CreateCertificateAuthority, id is then empty and the CA is made at approval. |

<a id="obj-PKICertificate"></a>

### PKICertificate

| Field | Type | Description |
|---|---|---|
| `id` | string | crt-&lt;serial&gt; |
| `ca_id` | string |  |
| `serial` | string | Hexadecimal. |
| `chain` | string |  |
| `purpose` | string |  |
| `algorithm` | string |  |
| `subject` | string |  |
| `dns` | array of string |  |
| `ips` | array of string |  |
| `emails` | array of string |  |
| `uris` | array of string |  |
| `not_before` | time |  |
| `not_after` | time |  |
| `renew_after` | time | From this time the certificate is due for renewal. |
| `status` | string | valid, revoked or expired. |
| `revoked_at` | time or null |  |
| `reason` | string |  |
| `replaces` | string | The certificate this one renews. |
| `created_by` | string |  |
| `created_at` | time |  |
| `cert_pem` | string |  |
| `chain_pem` | string | The certificate and its intermediate. Add the root to the clients' trust store. |

<a id="obj-PKICRL"></a>

### PKICRL

| Field | Type | Description |
|---|---|---|
| `ca_id` | string |  |
| `chain` | string |  |
| `purpose` | string |  |
| `number` | integer |  |
| `this_update` | time |  |
| `url` | string | Where relying parties fetch it (the certificates name it). |
| `pem` | string |  |

<a id="obj-PKICertificateList"></a>

### PKICertificateList

| Field | Type | Description |
|---|---|---|
| `items` | array of [PKICertificate](#obj-PKICertificate) |  |
| `next_after` | string | Give it as after to get the next page. |

<a id="obj-ACMEBindingKeyList"></a>

### ACMEBindingKeyList

| Field | Type | Description |
|---|---|---|
| `items` | array of [ACMEBindingKey](#obj-ACMEBindingKey) |  |

<a id="obj-ACMEBindingKeySecret"></a>

### ACMEBindingKeySecret

| Field | Type | Description |
|---|---|---|
| `kid` | string | The key identifier for the ACME client (certbot --eab-kid). |
| `hmac_key` | string | base64url. Shown only now: keep it in your secret store (certbot --eab-hmac-key). |
| `directory` | string | The ACME directory (certbot --server). |

<a id="obj-ESTEnrollmentCredentialList"></a>

### ESTEnrollmentCredentialList

| Field | Type | Description |
|---|---|---|
| `items` | array of [ESTEnrollmentCredential](#obj-ESTEnrollmentCredential) |  |

<a id="obj-ESTEnrollmentCredentialSecret"></a>

### ESTEnrollmentCredentialSecret

| Field | Type | Description |
|---|---|---|
| `username` | string |  |
| `password` | string | Shown only now: keep it in your secret store. HTTP Basic on the EST requests. |
| `url` | string |  |
| `purpose` | string |  |

<a id="obj-SCEPChallengeList"></a>

### SCEPChallengeList

| Field | Type | Description |
|---|---|---|
| `items` | array of [SCEPChallenge](#obj-SCEPChallenge) |  |

<a id="obj-SCEPChallengeSecret"></a>

### SCEPChallengeSecret

| Field | Type | Description |
|---|---|---|
| `id` | string |  |
| `challenge` | string | The static challenge for the MDM profile. Shown only now: keep it in your secret store. |
| `url` | string |  |
| `root_thumbprint` | string | SHA-1 of the classical root, as MDM profiles ask for it (Intune: the trusted certificate profile). |
| `ra_fingerprint` | string | SHA-256 of the RA certificate. |

<a id="obj-PKIBindServiceList"></a>

### PKIBindServiceList

| Field | Type | Description |
|---|---|---|
| `items` | array of [PKIBindService](#obj-PKIBindService) |  |

<a id="obj-PKIBindingList"></a>

### PKIBindingList

| Field | Type | Description |
|---|---|---|
| `items` | array of [PKIBinding](#obj-PKIBinding) |  |

<a id="obj-PKIBinding"></a>

### PKIBinding

| Field | Type | Description |
|---|---|---|
| `id` | string | bnd-… |
| `service` | string |  |
| `ca_id` | string |  |
| `purpose` | string |  |
| `names` | [PKIBindNames](#obj-PKIBindNames) | The service's certificates name exactly these. |
| `chains` | array of string | One certificate for each: pq (ML-DSA), classical (ECDSA). Serve both; the client's handshake picks one. |
| `endpoint` | string | Where the bound service calls with its token: /state, /bundle, /issue. |
| `certificates` | array of [PKIBindingCert](#obj-PKIBindingCert) | The newest valid certificate of each chain. |
| `created_by` | string |  |
| `created_at` | time |  |
| `seen_at` | time or null | The last call of the bound service. |
| `seen_from` | string |  |

<a id="obj-PKIBindingSecret"></a>

### PKIBindingSecret

| Field | Type | Description |
|---|---|---|
| `token` | string | The binding token for the service (vdr-pki-bind --token-file). Shown only now: keep it in your secret store. |

<a id="obj-PKICeremonyList"></a>

### PKICeremonyList

| Field | Type | Description |
|---|---|---|
| `items` | array of [PKICeremony](#obj-PKICeremony) |  |

<a id="obj-PKICeremony"></a>

### PKICeremony

| Field | Type | Description |
|---|---|---|
| `id` | string | pkicer-… |
| `action` | string | ca.create, ca.disable, ca.enable, ca.scope, server.fips or server.dual_control. |
| `object` | string | The CA, or empty for the organisation's CA server. |
| `request` | string | The operation's input, as JSON. |
| `status` | string | pending, done, rejected, failed or expired. |
| `requested_by` | string |  |
| `approved_by` | string | The second person (approved or rejected it). |
| `result` | string | The new CA's id, or why it failed. |
| `expires_at` | time | A pending ceremony expires 24 hours after the request. |
| `decided_at` | time or null |  |
| `created_at` | time |  |

<a id="obj-PKIAudit"></a>

### PKIAudit

| Field | Type | Description |
|---|---|---|
| `items` | array of [PKIAuditRecord](#obj-PKIAuditRecord) |  |
| `prev` | string | The hash before the first item (64 zeros at the start of the log). |
| `chain_ok` | boolean | The platform checked the hashes of these items. |

<a id="obj-PKIProfile"></a>

### PKIProfile

| Field | Type | Description |
|---|---|---|
| `id` | string | dual/v1, pq/v1 or classical/v1. A profile never changes; a change is a new version. |
| `chains` | array of [PKIChain](#obj-PKIChain) |  |
| `root_days` | integer |  |
| `intermediate_days` | integer |  |
| `max_days` | object of integer | The longest lifetime of a certificate for each purpose. |
| `renew_before_days` | object of integer | When a certificate is due for renewal, before it expires. |

<a id="obj-PKIScope"></a>

### PKIScope

| Field | Type | Description |
|---|---|---|
| `dns` | array of string | Domains: example.com permits example.com and every name below it. |
| `ips` | array of string | IP ranges (CIDR). |
| `emails` | array of string | Mail domains, for S/MIME. |
| `uris` | array of string | URI prefixes for client identities, for example spiffe://example.com/. |

<a id="obj-PKICACert"></a>

### PKICACert

| Field | Type | Description |
|---|---|---|
| `chain` | string |  |
| `purpose` | string | Empty for a root. |
| `algorithm` | string |  |
| `serial` | string | Hexadecimal. |
| `not_after` | time |  |
| `pem` | string |  |

<a id="obj-ACMEBindingKey"></a>

### ACMEBindingKey

| Field | Type | Description |
|---|---|---|
| `kid` | string |  |
| `ca_id` | string |  |
| `note` | string |  |
| `directory` | string | The ACME directory of the CA. |
| `accounts` | integer | ACME accounts made with this key. |
| `created_by` | string |  |
| `created_at` | time |  |
| `last_used` | time or null |  |

<a id="obj-ESTEnrollmentCredential"></a>

### ESTEnrollmentCredential

| Field | Type | Description |
|---|---|---|
| `username` | string |  |
| `ca_id` | string |  |
| `purpose` | string | server or client: what this credential enrols. |
| `url` | string | The EST base: &lt;url&gt;/cacerts, /simpleenroll, /simplereenroll. |
| `note` | string |  |
| `created_by` | string |  |
| `created_at` | time |  |
| `last_used` | time or null |  |

<a id="obj-SCEPChallenge"></a>

### SCEPChallenge

| Field | Type | Description |
|---|---|---|
| `id` | string |  |
| `ca_id` | string |  |
| `url` | string | The SCEP server URL for the MDM profile. |
| `note` | string |  |
| `created_by` | string |  |
| `created_at` | time |  |
| `last_used` | time or null |  |

<a id="obj-PKIBindService"></a>

### PKIBindService

| Field | Type | Description |
|---|---|---|
| `key` | string | The service in CreatePKIBinding. |
| `name` | string |  |
| `available` | boolean | false: the VDR service takes bindings after its own change, when the owner chooses it. |

<a id="obj-PKIBindNames"></a>

### PKIBindNames

| Field | Type | Description |
|---|---|---|
| `cn` | string |  |
| `dns` | array of string |  |
| `ips` | array of string |  |
| `uris` | array of string |  |

<a id="obj-PKIBindingCert"></a>

### PKIBindingCert

| Field | Type | Description |
|---|---|---|
| `id` | string |  |
| `chain` | string |  |
| `serial` | string |  |
| `not_after` | time |  |
| `renew_after` | time |  |

<a id="obj-PKIAuditRecord"></a>

### PKIAuditRecord

| Field | Type | Description |
|---|---|---|
| `seq` | integer |  |
| `time` | time |  |
| `actor` | string |  |
| `role` | string |  |
| `action` | string |  |
| `object` | string |  |
| `hash` | string |  |
| `line` | string | The exact record as hashed: hash = SHA-256(previous hash bytes \|\| this line with "hash":""). Save the lines as JSON Lines to check them offline. |

<a id="obj-PKIChain"></a>

### PKIChain

| Field | Type | Description |
|---|---|---|
| `name` | string | pq or classical. |
| `root` | string | The root's algorithm. |
| `intermediate` | string |  |
| `leaf` | string | The algorithm a CSR's key must have on this chain. |

---

Generated from the API model of the VDR Tech platform. The same pages are at https://vdrtech.ai/docs/api-pki/.
