# vdr-pki release 1: acceptance report

Date: 2026-12-09. All results below are from the live service (`pki.vdrtech.ai`, `api.vdrtech.ai`), in a VDR Tech test organisation, unless a row says "unit test".

## Versions

| part | version |
|---|---|
| CA server service | `vdr-pki 1.0.0` |
| API | `/v1/pki/…` (service `pki`), 29 operations, in the OpenAPI document at `https://api.vdrtech.ai/v1/openapi.json` |
| Profiles | `dual/v1`, `pq/v1`, `classical/v1`, `dual/v2`, `classical/v2` |
| Go SDK and CLI | `vdrtech.ai/sdk-go` v0.23.0 (`client.PKI`, `vdr pki …`) |
| Binding client | `vdrtech.ai/sdk-go/pkibind` v0.1.0 (`vdr-pki-bind`) |
| OpenSSL for this run | 3.5.5 (27 Jan 2026), built from the release tarball, SHA-256 checked |
| Go | 1.27.3 |

## What release 1 contains

| area | contents |
|---|---|
| CAs | For each organisation: its own CA server, created by the platform; no customer shell on it. Self-service CAs: a root for each chain of the profile and an intermediate for each purpose (server, client, smime, codesign). Scope (domains, IP ranges, mail domains, URI prefixes) is checked at each issue and can change at any time. |
| Key custody | CA keys are made on the CA server and wrapped by the organisation's own key in the VDR key management service (AES-256-GCM, not exportable, not deletable). The platform stores only wrapped keys. The CA server's key-service role can only encrypt and decrypt with that key. No API, CLI or console action returns a CA private key. |
| Chains | `pq`: ML-DSA-87 root, ML-DSA-65 intermediates and leaves (FIPS 204, RFC 9881). `classical`: ECDSA P-384 root and intermediates, ECDSA P-256 leaves; with profiles v2 also RSA 2048, 3072 and 4096 leaves. |
| Lifetimes (maximum) | Root 20 years, intermediate 5 years, server 90 days, client 1 year, S/MIME and code signing 2 years. |
| Certificates | Issue from a CSR, renew (same names, optional revocation of the old one), revoke (with a reason), list with filters. |
| Revocation | CRL for each intermediate at `http://pki.vdrtech.ai/crl/…`, made again every hour and at each revocation. OCSP (RFC 6960) at `http://pki.vdrtech.ai/ocsp/<ca>`, signed by the intermediate (ML-DSA or ECDSA), valid 4 hours. AIA: OCSP and "CA Issuers" addresses in each certificate. |
| Enrolment | ACME (RFC 8555) with external account binding (required) and ARI (RFC 9773); http-01, dns-01, tls-alpn-01, checked by the CA server inside your network. EST (RFC 7030) with HTTP Basic enrolment credentials. SCEP (RFC 8894) for MDM devices (static challenge, renewal signed by the current certificate). Manual CSR (API, CLI, console). |
| Service bindings | A binding fixes a service's names, purpose and chains; the service holds a token and gets, renews and reloads its certificates with `vdr-pki-bind` or the Go package `pkibind`. Your own services now; each VDR service later, as a separate change. |
| Roles | The IAM service `pki`: Manage (`pki.admin`), Change (`pki.issuer`), See (`pki.auditor`, `pki.reader`). Built-in roles map Owner and Administrator to Manage, Operator to Change, Viewer and Billing to See. Custom roles set the PKI level and can be given to tokens. |
| Audit | Every CA, scope, issue, renewal, revocation, credential and binding action is a record with the actor and the role, in a hash chain. Export as JSON Lines; check offline with `auditverify`. |
| Console | PKI (Security group): CAs, CA page, certificates, issue, bindings, audit log. Four languages. |

## Acceptance results (OpenSSL 3.5.5, 2026-12-09 11:39 to 11:41 UTC)

| check | result |
|---|---|
| Engine (unit test): hierarchy, scope rules, purposes, caps, CRL, keys, log, RSA leaves on v2 | 19 of 19 pass |
| Engine (unit test): `openssl verify -x509_strict -purpose sslserver` on both chains; CRL signature; revoked leaf fails `-crl_check` | pass |
| Engine (unit test): OCSP responses verified by `openssl ocsp -respin … -CAfile root` | ML-DSA-65 good and revoked, ECDSA revoked: "Response verify OK" |
| End to end (`e2e.sh`): CA, issue ML-DSA and ECDSA, scope refusal, chain checks, OCSP good over HTTP, AIA download, renewal, old certificate revoked, OCSP revoked, CRL signature, revoked leaves fail the CRL check, renewed leaf passes, scope change, disabled CA refuses, audit chain | 21 of 21 pass, 16 s |
| ACME (`acmetest`): account with a binding key, http-01 refusal (DNS error), scope refusal, dns-01 checked by the CA server, ML-DSA certificate, ARI window, revocation | 6 of 6 pass, 38 s |
| EST (`est.sh`): cacerts (6 certificates), no credentials 401, wrong password 401, simpleenroll ECDSA and ML-DSA (verify `-purpose sslclient`), simplereenroll, refusal with other names, csrattrs 204, EST over plain HTTP refused | 9 of 9 pass |
| SCEP (`sceptest`): GetCACaps, GetCACert (RA RSA-3072 chains to the root), wrong challenge FAILURE badRequest, PKCSReq RSA-2048 client certificate verifies, RenewalReq, stranger's renewal FAILURE badCertID | 6 of 6 pass, 3.6 s |
| Binding (`vdr-pki-bind`): both chains written; one `openssl s_server` with both chains | ML-DSA client: `mldsa65`, X25519MLKEM768, verify OK. ECDSA-only client: `ecdsa_secp256r1_sha256`, verify OK. Delete with revoke OK. |
| Binding client (unit test): issue, no second issue, chain selection by TLS version, renewal with new keys and no restart, bad token | pass |
| Audit export (`auditverify`) | 134 records, chain OK |
| Roles (live, 2026-12-09) | Viewer: reads, 403 on issue. Operator: issues, 403 on create CA. Records show the actor and the role. |

## Algorithms as OpenSSL 3.5.5 prints them

| object | public key | signature |
|---|---|---|
| pq root | ML-DSA-87 | ML-DSA-87 |
| pq server intermediate | ML-DSA-65 | ML-DSA-87 (by the root) |
| pq leaf | ML-DSA-65 | ML-DSA-65 |
| pq CRL | — | ML-DSA-65 |
| classical root and intermediate | ECDSA P-384 | ecdsa-with-SHA384 |
| classical leaf | ECDSA P-256 | ecdsa-with-SHA384 |
| classical CRL | — | ecdsa-with-SHA384 |

OIDs (FIPS 204 / RFC 9881): ML-DSA-44 `2.16.840.1.101.3.4.3.17`, ML-DSA-65 `2.16.840.1.101.3.4.3.18`, ML-DSA-87 `2.16.840.1.101.3.4.3.19`, no parameters. ecdsa-with-SHA384 `1.2.840.10045.4.3.3`, ecdsa-with-SHA256 `1.2.840.10045.4.3.2`.

## Measured sizes (bytes, DER)

| object | pq (ML-DSA) | classical (ECDSA) |
|---|---|---|
| Root | 7,543 | 522 |
| Intermediate | 6,943 to 6,965 | 562 to 584 |
| Server leaf | 5,668 | 576 |
| Leaf and intermediate (TLS chain) | about 12,400 | about 1,150 |
| CRL, one entry | 3,544 to 3,605 | 335 to 345 |
| OCSP response | 3,522 (good), 3,546 (revoked) | 313 (good), 337 (revoked) |

## Recovery drill (2026-12-09 11:00 UTC)

The CA server of the test organisation, with 5 stored CAs, was destroyed and built again.

| step | time |
|---|---|
| Destroy | 12 s |
| Build and install a new server | 334 s |
| New key-service role, start, ready | 31 s |
| First issue from a CA made before the drill | 1 s |
| RTO | 378 s |
| RPO | 0 |

After the rebuild: the new certificate chains to the old root; the certificate issued before the drill verifies and OCSP says good; its CRL answers; all earlier certificates are kept; all 5 CAs, with the SCEP key, loaded again. While the CA server was down, nothing could be issued; the directories and published CRLs still answered.

## Not in release 1 (dated 2026-12-09)

| item | state |
|---|---|
| Composite certificates | Not supported; two chains instead. Trigger: the composite draft is an RFC, and Go and OpenSSL verify it. |
| ML-KEM certificates | None. TLS uses ML-KEM only as the hybrid key exchange (X25519MLKEM768). |
| SLH-DSA roots | Deferred. |
| Hardware root (HSM) | Not available. A later PKCS#11 signer and a cross-signed HSM root are the move path. |
| API sign-in with Infisical tokens | Release 2. Release 1: VDR access keys and tokens (keep them in Infisical). |
| TLS client certificates for EST | Not possible behind the edge; EST uses HTTP Basic credentials. |
| OCSP nonces | Not supported: responses are cached for an hour. |
| VDR services as binding consumers | Each one is a separate change, when the owner chooses it. |
| Price and date | With the VDR owner. |

## How to reproduce

Use the kit in this folder (`README.md`): `e2e.sh`, `est.sh`, `acmetest`, `sceptest`, `auditverify`, and `vdr-pki-bind` with `openssl s_server` and `s_client`. Set `OPENSSL` to your OpenSSL 3.5 or later.
