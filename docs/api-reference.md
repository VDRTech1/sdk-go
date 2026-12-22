# API operations reference

Every operation of the API, made from the same model as the API itself. Read the [API guide](README.md) first for signing, errors and limits.

<a id="svc-access"></a>

## Zero Trust Access

[Zero Trust Access API](api-access.md)

| Operation | Request | Description |
|---|---|---|
| [`ListSites`](api-access.md#ListSites) | `GET /v1/access/sites` | The sites. |
| [`ListAccessResources`](api-access.md#ListAccessResources) | `GET /v1/access/resources` | The resources that grants can reach. |
| [`ListAccessGrants`](api-access.md#ListAccessGrants) | `GET /v1/access/grants` | The access grants. |
| [`CreateAccessGrant`](api-access.md#CreateAccessGrant) | `POST /v1/access/grants` | Let a subject reach a resource or a tag on a protocol and ports. |
| [`DeleteAccessGrant`](api-access.md#DeleteAccessGrant) | `DELETE /v1/access/grants/{id}` | Remove an access grant. |
| [`SetRelay`](api-access.md#SetRelay) | `POST /v1/access/sites/{id}/relay` | Make a VDR Tech cloud site the organisation's relay. Device-to-device traffic and server sites go through the relay. Get the devices' configurations again after it (GetDeviceConfig). |
| [`ListSubnets`](api-access.md#ListSubnets) | `GET /v1/access/subnets` | The organisation's subnets. |
| [`ListDevices`](api-access.md#ListDevices) | `GET /v1/access/devices` | The devices that connect people to the organisation's network. |
| [`CreateDevice`](api-access.md#CreateDevice) | `POST /v1/access/devices` | Add a device for a person. The answer has its WireGuard configuration; with no public_key it holds the private key, shown only here. |
| [`GetDeviceConfig`](api-access.md#GetDeviceConfig) | `GET /v1/access/devices/{id}/config` | The device's configuration as it is now (routes, DNS, endpoint), with a placeholder for the private key, which is never kept. |
| [`RekeyDevice`](api-access.md#RekeyDevice) | `POST /v1/access/devices/{id}/rekey` | Give the device a new key pair. The old configuration stops working; the answer has the new one, shown only here. |
| [`RevokeDevice`](api-access.md#RevokeDevice) | `DELETE /v1/access/devices/{id}` | Remove a device. It cannot connect any more. |

<a id="svc-aigateway"></a>

## AI gateway

[AI gateway API](api-aigateway.md)

| Operation | Request | Description |
|---|---|---|
| [`ListAIGateways`](api-aigateway.md#ListAIGateways) | `GET /v1/aigateway/gateways` | The gateways. |
| [`GetAIGateway`](api-aigateway.md#GetAIGateway) | `GET /v1/aigateway/gateways/{id}` | One gateway. |
| [`ListAIGatewayClients`](api-aigateway.md#ListAIGatewayClients) | `GET /v1/aigateway/gateways/{id}/clients` | What the gateway saw from each client since it started: connections inspected, tunnelled and refused, requests seen and recorded, events dropped. Gateway 1.11.0 and later. |
| [`CreateAIGateway`](api-aigateway.md#CreateAIGateway) | `POST /v1/aigateway/gateways` | Add a gateway. Its server is made in your network; it is ready in about 5 minutes. |
| [`DeleteAIGateway`](api-aigateway.md#DeleteAIGateway) | `DELETE /v1/aigateway/gateways/{id}` | Delete a gateway and its server. |
| [`GetAIGatewayCA`](api-aigateway.md#GetAIGatewayCA) | `GET /v1/aigateway/gateways/{id}/ca` | The gateway's CA certificate. |
| [`GetAISettings`](api-aigateway.md#GetAISettings) | `GET /v1/aigateway/settings` | The organisation's gateway settings. |
| [`UpdateAISettings`](api-aigateway.md#UpdateAISettings) | `PATCH /v1/aigateway/settings` | Change the settings (fields left out stay). The gateways take the change within a minute. |
| [`ListAIEvents`](api-aigateway.md#ListAIEvents) | `GET /v1/aigateway/events` | The newest events of the gateways. All the filters given apply together; next_cursor gets the next page. |
| [`GetAIEventFacets`](api-aigateway.md#GetAIEventFacets) | `GET /v1/aigateway/event-facets` | The values of each filter dimension, with how many events have each one, for the events the same filters let through (commas and exclude_ filters as in ListAIEvents; limit and cursor do not apply). |
| [`GetAIEventHistogram`](api-aigateway.md#GetAIEventHistogram) | `GET /v1/aigateway/event-histogram` | The events the filters let through, counted by decision in equal time slots over the filter's window (the same filters as ListAIEvents; limit and cursor do not apply). |
| [`GetAIEventGroups`](api-aigateway.md#GetAIEventGroups) | `GET /v1/aigateway/event-groups` | The events the filters let through, counted by decision for each value of one dimension (by), the largest first (the same filters as ListAIEvents). |
| [`GetAIEvent`](api-aigateway.md#GetAIEvent) | `GET /v1/aigateway/events/{id}` | One event with each value acted on (type, action, token, where) and its timing. Values are never recorded. |
| [`ListAIClientLabels`](api-aigateway.md#ListAIClientLabels) | `GET /v1/aigateway/client-labels` | Your labels for client addresses. |
| [`SetAIClientLabel`](api-aigateway.md#SetAIClientLabel) | `PUT /v1/aigateway/client-labels` | Label a client address. Events that arrive later carry the label, unless the address is a Zero Trust Access device or a cloud resource (the platform names those). |
| [`DeleteAIClientLabel`](api-aigateway.md#DeleteAIClientLabel) | `DELETE /v1/aigateway/client-labels/{address}` | Remove the label of an address. |
| [`ListAIClientPolicies`](api-aigateway.md#ListAIClientPolicies) | `GET /v1/aigateway/client-policies` | Data protection rules for chosen people, groups, devices, resources and addresses. |
| [`SetAIClientPolicy`](api-aigateway.md#SetAIClientPolicy) | `PUT /v1/aigateway/client-policies` | Add or change the rule of one subject. It wins over the organisation's settings; the strictest of several matching rules wins. The gateways take it within a minute. |
| [`DeleteAIClientPolicy`](api-aigateway.md#DeleteAIClientPolicy) | `DELETE /v1/aigateway/client-policies/{id}` | Remove a rule. |
| [`ListAIDestinations`](api-aigateway.md#ListAIDestinations) | `GET /v1/aigateway/destinations` | The platform's AI destination catalogue: each provider, its host names, whether you inspect or block it, and how often it was seen (30 days), with the providers seen but not chosen. |
| [`SetAIDestinations`](api-aigateway.md#SetAIDestinations) | `PUT /v1/aigateway/destinations` | Choose the catalogue providers to inspect and to block (each a whole list; left out: unchanged). Your own host names stay. Each change is in the audit trail. |
| [`GetAIEventStats`](api-aigateway.md#GetAIEventStats) | `GET /v1/aigateway/event-stats` | Event totals grouped by day, decision, type, site or client (agent report #17). |
| [`GetAIInventory`](api-aigateway.md#GetAIInventory) | `GET /v1/aigateway/inventory` | The organisation's AI assets: gateways, model servers, clients seen, labels, rules and API keys used by agents, with their owners (agent report #17). |
| [`ListAIAuditTrail`](api-aigateway.md#ListAIAuditTrail) | `GET /v1/aigateway/audit` | Changes to the AI gateways, their settings, rules and labels: who, when, what. Each entry carries the hash of the platform's audit chain. |
| [`GetAIFrameworkMapping`](api-aigateway.md#GetAIFrameworkMapping) | `GET /v1/aigateway/frameworks` | The organisation's AI controls judged against OWASP Top 10 for LLM Applications 2025, MITRE ATLAS and ISO/IEC 42001 Annex A, from the platform's own records, with the evidence behind each finding (agent report #17). |
| [`GetAIReportSchedule`](api-aigateway.md#GetAIReportSchedule) | `GET /v1/aigateway/report-schedule` | The monthly AI compliance report: recipients, state and the last period sent. It needs Security (Server Monitoring). |
| [`SetAIReportSchedule`](api-aigateway.md#SetAIReportSchedule) | `PUT /v1/aigateway/report-schedule` | Turn the monthly AI compliance report on or off and set its recipients. Security emails it, signed, after 06:00 UTC on the 1st of each month. |
| [`ListAIModelServers`](api-aigateway.md#ListAIModelServers) | `GET /v1/aigateway/model-servers` | The platform's model servers (AI access): address, models and state. Your resources call them directly; no gateway is needed. |

<a id="svc-billing"></a>

## Billing

[Billing API](api-billing.md)

| Operation | Request | Description |
|---|---|---|
| [`GetUsage`](api-billing.md#GetUsage) | `GET /v1/billing/usage` | A month's usage and costs, line by line. |

<a id="svc-compute"></a>

## Virtual machines

[Virtual machines API](api-compute.md)

| Operation | Request | Description |
|---|---|---|
| [`ListRegions`](api-compute.md#ListRegions) | `GET /v1/compute/regions` | The regions. |
| [`ListInstanceTypes`](api-compute.md#ListInstanceTypes) | `GET /v1/compute/instance-types` | The instance types and their prices. |
| [`ListImages`](api-compute.md#ListImages) | `GET /v1/compute/images` | The images of a region. |
| [`ListInstances`](api-compute.md#ListInstances) | `GET /v1/compute/instances` | The instances. |
| [`GetInstance`](api-compute.md#GetInstance) | `GET /v1/compute/instances/{id}` | One instance. |
| [`CreateInstance`](api-compute.md#CreateInstance) | `POST /v1/compute/instances` | Make an instance. It answers at once with status provisioning; poll GetInstance until running. |
| [`StartInstance`](api-compute.md#StartInstance) | `POST /v1/compute/instances/{id}/start` | Start an instance. |
| [`StopInstance`](api-compute.md#StopInstance) | `POST /v1/compute/instances/{id}/stop` | Shut an instance down. |
| [`RebootInstance`](api-compute.md#RebootInstance) | `POST /v1/compute/instances/{id}/reboot` | Restart an instance. |
| [`DeleteInstance`](api-compute.md#DeleteInstance) | `DELETE /v1/compute/instances/{id}` | Delete an instance and its disk. |

<a id="svc-containers"></a>

## Containers

[Containers API](api-containers.md)

| Operation | Request | Description |
|---|---|---|
| [`ListContainerPlans`](api-containers.md#ListContainerPlans) | `GET /v1/containers/plans` | The environment plans. |
| [`ListEnvironments`](api-containers.md#ListEnvironments) | `GET /v1/containers/environments` | The container environments. |
| [`GetEnvironment`](api-containers.md#GetEnvironment) | `GET /v1/containers/environments/{id}` | One environment. |
| [`CreateEnvironment`](api-containers.md#CreateEnvironment) | `POST /v1/containers/environments` | Make an environment. Poll GetEnvironment until ready. |
| [`DeleteEnvironment`](api-containers.md#DeleteEnvironment) | `DELETE /v1/containers/environments/{id}` | Delete an environment with its apps. |
| [`ListApps`](api-containers.md#ListApps) | `GET /v1/containers/apps` | The apps. |
| [`GetApp`](api-containers.md#GetApp) | `GET /v1/containers/apps/{id}` | One app. |
| [`CreateApp`](api-containers.md#CreateApp) | `POST /v1/containers/apps` | Deploy an app in an environment. |
| [`UpdateApp`](api-containers.md#UpdateApp) | `PATCH /v1/containers/apps/{id}` | Change an app (image, size, copies, variables). |
| [`StartApp`](api-containers.md#StartApp) | `POST /v1/containers/apps/{id}/start` | Start a stopped app. |
| [`StopApp`](api-containers.md#StopApp) | `POST /v1/containers/apps/{id}/stop` | Stop an app (no copies run). |
| [`RestartApp`](api-containers.md#RestartApp) | `POST /v1/containers/apps/{id}/restart` | Restart an app's copies. |
| [`DeleteApp`](api-containers.md#DeleteApp) | `DELETE /v1/containers/apps/{id}` | Delete an app and its data. |
| [`GetAppLogs`](api-containers.md#GetAppLogs) | `GET /v1/containers/apps/{id}/logs` | The last log lines of each copy. |
| [`ListAppDomains`](api-containers.md#ListAppDomains) | `GET /v1/containers/apps/{id}/domains` | An app's own domains. |
| [`AddAppDomain`](api-containers.md#AddAppDomain) | `POST /v1/containers/apps/{id}/domains` | Add an own domain to an app. |
| [`RemoveAppDomain`](api-containers.md#RemoveAppDomain) | `DELETE /v1/containers/apps/{id}/domains/{domain}` | Remove an own domain. |
| [`ListRegistryLogins`](api-containers.md#ListRegistryLogins) | `GET /v1/containers/registry/logins` | The registry logins. |
| [`CreateRegistryLogin`](api-containers.md#CreateRegistryLogin) | `POST /v1/containers/registry/logins` | Make a registry login. |
| [`DeleteRegistryLogin`](api-containers.md#DeleteRegistryLogin) | `DELETE /v1/containers/registry/logins/{id}` | Delete a registry login. |
| [`ListRepositories`](api-containers.md#ListRepositories) | `GET /v1/containers/registry/repositories` | The organisation's images and tags. |
| [`DeleteImageTag`](api-containers.md#DeleteImageTag) | `POST /v1/containers/registry/delete-tag` | Delete an image tag. |

<a id="svc-databases"></a>

## Databases

[Databases API](api-databases.md)

| Operation | Request | Description |
|---|---|---|
| [`ListDatabasePlans`](api-databases.md#ListDatabasePlans) | `GET /v1/databases/plans` | The database server plans. |
| [`ListDatabaseServers`](api-databases.md#ListDatabaseServers) | `GET /v1/databases/servers` | The database servers. |
| [`GetDatabaseServer`](api-databases.md#GetDatabaseServer) | `GET /v1/databases/servers/{id}` | One database server. |
| [`CreateDatabaseServer`](api-databases.md#CreateDatabaseServer) | `POST /v1/databases/servers` | Make a database server. Poll GetDatabaseServer until ready. |
| [`DeleteDatabaseServer`](api-databases.md#DeleteDatabaseServer) | `DELETE /v1/databases/servers/{id}` | Delete a database server with all its databases. |
| [`ListDatabases`](api-databases.md#ListDatabases) | `GET /v1/databases/databases` | The databases. |
| [`GetDatabase`](api-databases.md#GetDatabase) | `GET /v1/databases/databases/{id}` | One database, with its users. |
| [`CreateDatabase`](api-databases.md#CreateDatabase) | `POST /v1/databases/databases` | Make a database on a server, with its first user. |
| [`DeleteDatabase`](api-databases.md#DeleteDatabase) | `DELETE /v1/databases/databases/{id}` | Delete a database and its data. |
| [`CreateDatabaseUser`](api-databases.md#CreateDatabaseUser) | `POST /v1/databases/databases/{id}/users` | Add a user to a database. |
| [`DeleteDatabaseUser`](api-databases.md#DeleteDatabaseUser) | `DELETE /v1/databases/databases/{id}/users/{user}` | Remove a user. |
| [`ResetDatabasePassword`](api-databases.md#ResetDatabasePassword) | `POST /v1/databases/databases/{id}/users/{user}/password` | Give a user a new password. |

<a id="svc-dns"></a>

## DNS

[DNS API](api-dns.md)

| Operation | Request | Description |
|---|---|---|
| [`ListDNSZones`](api-dns.md#ListDNSZones) | `GET /v1/dns/zones` | The hosted domains. |
| [`GetDNSZone`](api-dns.md#GetDNSZone) | `GET /v1/dns/zones/{id}` | One domain. |
| [`CreateDNSZone`](api-dns.md#CreateDNSZone) | `POST /v1/dns/zones` | Host a domain. It is active when the registrar points to ns1.vdrtech.ai and ns2.vdrtech.ai. |
| [`DeleteDNSZone`](api-dns.md#DeleteDNSZone) | `DELETE /v1/dns/zones/{id}` | Stop hosting a domain. Its records are deleted. |
| [`EnableDNSSEC`](api-dns.md#EnableDNSSEC) | `POST /v1/dns/zones/{id}/dnssec` | Sign the domain. Then put the DS record at the registrar. |
| [`DisableDNSSEC`](api-dns.md#DisableDNSSEC) | `DELETE /v1/dns/zones/{id}/dnssec` | Stop signing. Refused while the registrar has a DS record for the domain. |
| [`CheckDNSZone`](api-dns.md#CheckDNSZone) | `POST /v1/dns/zones/{id}/check` | Check the delegation now. |
| [`ListDNSRecords`](api-dns.md#ListDNSRecords) | `GET /v1/dns/zones/{id}/records` | A domain's records (without the SOA and NS that VDR Tech makes). |
| [`CreateDNSRecord`](api-dns.md#CreateDNSRecord) | `POST /v1/dns/zones/{id}/records` | Add a record. The name servers answer it within a minute. |
| [`UpdateDNSRecord`](api-dns.md#UpdateDNSRecord) | `PUT /v1/dns/zones/{id}/records/{record}` | Change a record. |
| [`DeleteDNSRecord`](api-dns.md#DeleteDNSRecord) | `DELETE /v1/dns/zones/{id}/records/{record}` | Delete a record. |
| [`ImportDNSZone`](api-dns.md#ImportDNSZone) | `POST /v1/dns/zones/{id}/import` | Add the records of a zone file. |
| [`ExportDNSZone`](api-dns.md#ExportDNSZone) | `GET /v1/dns/zones/{id}/export` | The domain as a zone file. |

<a id="svc-iam"></a>

## Identity and access

[Identity and access API](api-iam.md)

| Operation | Request | Description |
|---|---|---|
| [`GetCallerIdentity`](api-iam.md#GetCallerIdentity) | `GET /v1/iam/whoami` | Who the credential is, with its roles. |
| [`ListSubscriptions`](api-iam.md#ListSubscriptions) | `GET /v1/iam/subscriptions` | The subscriptions the caller can see. |
| [`CreateSubscription`](api-iam.md#CreateSubscription) | `POST /v1/iam/subscriptions` | Make a subscription. |
| [`DeleteSubscription`](api-iam.md#DeleteSubscription) | `DELETE /v1/iam/subscriptions/{id}` | Delete an empty subscription. |
| [`ListUsers`](api-iam.md#ListUsers) | `GET /v1/iam/users` | The organisation's users. |
| [`InviteUser`](api-iam.md#InviteUser) | `POST /v1/iam/invitations` | Invite a person to the organisation by email. They become a user when they accept (7 days). Then give them roles with CreateGrant. |
| [`ListInvitations`](api-iam.md#ListInvitations) | `GET /v1/iam/invitations` | The invitations not yet accepted, withdrawn or expired. |
| [`RevokeInvitation`](api-iam.md#RevokeInvitation) | `DELETE /v1/iam/invitations/{id}` | Withdraw an invitation. |
| [`ListGroups`](api-iam.md#ListGroups) | `GET /v1/iam/groups` | The organisation's groups. |
| [`ListGrants`](api-iam.md#ListGrants) | `GET /v1/iam/grants` | The role grants. |
| [`CreateGrant`](api-iam.md#CreateGrant) | `POST /v1/iam/grants` | Give a user, group or token a role on the organisation or a subscription. |
| [`DeleteGrant`](api-iam.md#DeleteGrant) | `DELETE /v1/iam/grants/{id}` | Remove a grant. |
| [`ListTokens`](api-iam.md#ListTokens) | `GET /v1/iam/tokens` | The API tokens, with their access keys and roles. |
| [`CreateToken`](api-iam.md#CreateToken) | `POST /v1/iam/tokens` | Make a token with its first role and access key. The secrets are in this answer only. |
| [`GetToken`](api-iam.md#GetToken) | `GET /v1/iam/tokens/{id}` | One token, with its access keys and roles. |
| [`UpdateToken`](api-iam.md#UpdateToken) | `PATCH /v1/iam/tokens/{id}` | Rename a token or change its expiry (fields left out stay). |
| [`RevokeToken`](api-iam.md#RevokeToken) | `DELETE /v1/iam/tokens/{id}` | End a token, its access keys and its grants. |
| [`RefreshToken`](api-iam.md#RefreshToken) | `POST /v1/iam/tokens/{id}/refresh` | Give a token a new bearer secret (in this answer only). The old one stops working at once. |
| [`AddTokenRole`](api-iam.md#AddTokenRole) | `POST /v1/iam/tokens/{id}/roles` | Give a token a role on the organisation or a subscription. |
| [`RemoveTokenRole`](api-iam.md#RemoveTokenRole) | `DELETE /v1/iam/tokens/{id}/roles/{grant}` | Take a role back from a token. |
| [`ListTokenRules`](api-iam.md#ListTokenRules) | `GET /v1/iam/token-rules` | The sign-in rules of the API tokens: the networks and countries they may call from. |
| [`CreateTokenRule`](api-iam.md#CreateTokenRule) | `POST /v1/iam/token-rules` | Add a token sign-in rule. A call with a token must pass every enabled rule that applies to it. |
| [`GetTokenRule`](api-iam.md#GetTokenRule) | `GET /v1/iam/token-rules/{id}` | One token sign-in rule. |
| [`UpdateTokenRule`](api-iam.md#UpdateTokenRule) | `PATCH /v1/iam/token-rules/{id}` | Change a token sign-in rule (fields left out stay). |
| [`DeleteTokenRule`](api-iam.md#DeleteTokenRule) | `DELETE /v1/iam/token-rules/{id}` | Delete a token sign-in rule. |
| [`ListPersonRules`](api-iam.md#ListPersonRules) | `GET /v1/iam/person-rules` | The sign-in rules for chosen people and groups, on top of the organisation's rules. |
| [`CreatePersonRule`](api-iam.md#CreatePersonRule) | `POST /v1/iam/person-rules` | Add a sign-in rule for people. A person must pass every enabled rule that names them or one of their groups. |
| [`GetPersonRule`](api-iam.md#GetPersonRule) | `GET /v1/iam/person-rules/{id}` | One sign-in rule for people. |
| [`UpdatePersonRule`](api-iam.md#UpdatePersonRule) | `PATCH /v1/iam/person-rules/{id}` | Change a sign-in rule for people (fields left out stay). |
| [`DeletePersonRule`](api-iam.md#DeletePersonRule) | `DELETE /v1/iam/person-rules/{id}` | Delete a sign-in rule for people. |
| [`CreateAccessKey`](api-iam.md#CreateAccessKey) | `POST /v1/iam/tokens/{id}/access-keys` | Add an access key to a token (at most two). |
| [`DeleteAccessKey`](api-iam.md#DeleteAccessKey) | `DELETE /v1/iam/tokens/{id}/access-keys/{key}` | Delete an access key. |

<a id="svc-pki"></a>

## PKI

[PKI API](api-pki.md)

| Operation | Request | Description |
|---|---|---|
| [`ListPKIProfiles`](api-pki.md#ListPKIProfiles) | `GET /v1/pki/profiles` | The CA profiles: algorithms, maximum lifetimes and renewal windows. |
| [`GetPKIServer`](api-pki.md#GetPKIServer) | `GET /v1/pki/server` | The state of the organisation's CA server. |
| [`UpdatePKIServer`](api-pki.md#UpdatePKIServer) | `PATCH /v1/pki/server` | Change the CA server's settings: FIPS 140-3 mode, two-person control. pki.admin. |
| [`ListCertificateAuthorities`](api-pki.md#ListCertificateAuthorities) | `GET /v1/pki/cas` | The CAs. |
| [`CreateCertificateAuthority`](api-pki.md#CreateCertificateAuthority) | `POST /v1/pki/cas` | Make a CA: a root for each chain of the profile and an intermediate for each purpose. The keys are made on the CA server and never leave it in plain form. pki.admin. |
| [`GetCertificateAuthority`](api-pki.md#GetCertificateAuthority) | `GET /v1/pki/cas/{id}` | One CA with its root and intermediate certificates. |
| [`UpdateCertificateAuthorityScope`](api-pki.md#UpdateCertificateAuthorityScope) | `PUT /v1/pki/cas/{id}/scope` | Replace what the CA may issue to. It takes effect at once. pki.admin. |
| [`DisableCertificateAuthority`](api-pki.md#DisableCertificateAuthority) | `POST /v1/pki/cas/{id}/disable` | Stop issuing from the CA. Its certificates stay valid and its CRLs stay published. pki.admin. |
| [`EnableCertificateAuthority`](api-pki.md#EnableCertificateAuthority) | `POST /v1/pki/cas/{id}/enable` | Issue from the CA again. pki.admin. |
| [`IssuePKICertificate`](api-pki.md#IssuePKICertificate) | `POST /v1/pki/cas/{id}/certificates` | Issue a certificate from a CSR. Its names must be in the CA's scope. pki.issuer. |
| [`GetPKIRevocationList`](api-pki.md#GetPKIRevocationList) | `GET /v1/pki/cas/{id}/crl` | The current CRL of one intermediate (made again when older than an hour or after a revocation). |
| [`ListPKICertificates`](api-pki.md#ListPKICertificates) | `GET /v1/pki/certificates` | The certificates, the newest first. Filters apply together. |
| [`GetPKICertificate`](api-pki.md#GetPKICertificate) | `GET /v1/pki/certificates/{id}` | One certificate with its PEM and chain. |
| [`RenewPKICertificate`](api-pki.md#RenewPKICertificate) | `POST /v1/pki/certificates/{id}/renew` | Issue the successor of a certificate from a new CSR with the same names, on the same chain and purpose. pki.issuer. |
| [`RevokePKICertificate`](api-pki.md#RevokePKICertificate) | `POST /v1/pki/certificates/{id}/revoke` | Revoke a certificate. Its CRL is made again at once. pki.issuer. |
| [`ListACMEBindingKeys`](api-pki.md#ListACMEBindingKeys) | `GET /v1/pki/cas/{id}/acme-keys` | The ACME binding keys of a CA. |
| [`CreateACMEBindingKey`](api-pki.md#CreateACMEBindingKey) | `POST /v1/pki/cas/{id}/acme-keys` | Make an ACME external account binding key for a CA. An ACME client registers with it and then gets server certificates for names in the CA's scope, after a challenge that the CA server checks inside your network. pki.issuer. |
| [`DeleteACMEBindingKey`](api-pki.md#DeleteACMEBindingKey) | `DELETE /v1/pki/acme-keys/{kid}` | Delete a binding key. The ACME accounts made with it stop at once. pki.issuer. |
| [`ListESTEnrollmentCredentials`](api-pki.md#ListESTEnrollmentCredentials) | `GET /v1/pki/cas/{id}/est-credentials` | The EST enrollment credentials of a CA. |
| [`CreateESTEnrollmentCredential`](api-pki.md#CreateESTEnrollmentCredential) | `POST /v1/pki/cas/{id}/est-credentials` | Make an EST (RFC 7030) enrollment credential for devices: HTTP Basic on https://pki.vdrtech.ai/.well-known/est/&lt;ca&gt;/simpleenroll. Names in the CSR must be in the CA's scope; a re-enroll must name exactly the names of a valid certificate. pki.issuer. |
| [`DeleteESTEnrollmentCredential`](api-pki.md#DeleteESTEnrollmentCredential) | `DELETE /v1/pki/est-credentials/{username}` | Delete an enrollment credential. It stops at once. pki.issuer. |
| [`ListSCEPChallenges`](api-pki.md#ListSCEPChallenges) | `GET /v1/pki/cas/{id}/scep-challenges` | The SCEP challenge passwords of a CA. |
| [`CreateSCEPChallenge`](api-pki.md#CreateSCEPChallenge) | `POST /v1/pki/cas/{id}/scep-challenges` | Make a static SCEP (RFC 8894) challenge for an MDM profile. The first one turns SCEP on: the CA server makes an RSA key for SCEP only (the RA). SCEP issues client certificates on the classical chain to RSA device keys (SCEP encrypts the reply to the device key). pki.issuer. |
| [`DeleteSCEPChallenge`](api-pki.md#DeleteSCEPChallenge) | `DELETE /v1/pki/scep-challenges/{challenge_id}` | Delete a challenge. It stops at once; renewals signed by a valid certificate go on. pki.issuer. |
| [`ListPKIBindServices`](api-pki.md#ListPKIBindServices) | `GET /v1/pki/bind-services` | The services that can take certificates from your PKI through a binding, and which are available now. |
| [`ListPKIBindings`](api-pki.md#ListPKIBindings) | `GET /v1/pki/bindings` | The service bindings. |
| [`GetPKIBinding`](api-pki.md#GetPKIBinding) | `GET /v1/pki/bindings/{id}` | One binding with its newest certificates and when they are due. |
| [`CreatePKIBinding`](api-pki.md#CreatePKIBinding) | `POST /v1/pki/bindings` | Bind a service to a CA: its names, purpose and chains. The service gets its certificates with the binding token (no challenge), renews them before they are due and reloads them without a restart (vdr-pki-bind). pki.admin. |
| [`DeletePKIBinding`](api-pki.md#DeletePKIBinding) | `DELETE /v1/pki/bindings/{id}` | Delete a binding: its token stops at once. With revoke, its valid certificates are revoked too. pki.admin. |
| [`ListPKICeremonies`](api-pki.md#ListPKICeremonies) | `GET /v1/pki/ceremonies` | The root actions under two-person control, the newest first. |
| [`GetPKICeremony`](api-pki.md#GetPKICeremony) | `GET /v1/pki/ceremonies/{id}` | One ceremony. |
| [`ApprovePKICeremony`](api-pki.md#ApprovePKICeremony) | `POST /v1/pki/ceremonies/{id}/approve` | Approve a pending ceremony and run its operation. A different person from the requester, within 24 hours. pki.issuer. |
| [`RejectPKICeremony`](api-pki.md#RejectPKICeremony) | `POST /v1/pki/ceremonies/{id}/reject` | Reject or withdraw a pending ceremony. pki.issuer. |
| [`ListPKIAudit`](api-pki.md#ListPKIAudit) | `GET /v1/pki/audit` | The hash-chained audit log: every CA, scope, issue, renewal and revocation, with the actor and the role. The oldest first. |

<a id="svc-public"></a>

## Public Access

[Public Access API](api-public.md)

| Operation | Request | Description |
|---|---|---|
| [`ListPublicNames`](api-public.md#ListPublicNames) | `GET /v1/public/names` | The published names. |
| [`GetPublicName`](api-public.md#GetPublicName) | `GET /v1/public/names/{id}` | One published name. |
| [`CreatePublicName`](api-public.md#CreatePublicName) | `POST /v1/public/names` | Publish a name with its first server. It goes live when its A record points to the public IP. |
| [`UpdatePublicName`](api-public.md#UpdatePublicName) | `PATCH /v1/public/names/{id}` | Change a name's settings (fields left out stay). |
| [`DeletePublicName`](api-public.md#DeletePublicName) | `DELETE /v1/public/names/{id}` | Stop publishing a name. |
| [`AddPublicBackend`](api-public.md#AddPublicBackend) | `POST /v1/public/names/{id}/backends` | Add a server behind a name. |
| [`SetPublicGate`](api-public.md#SetPublicGate) | `PUT /v1/public/names/{id}/gate` | Change a name's sign-in gate (fields left out stay). |
| [`ListPublicAccessRequests`](api-public.md#ListPublicAccessRequests) | `GET /v1/public/names/{id}/requests` | Requests for time-limited access to a gated name: every pending or live one, and the last 30 days. |
| [`ApprovePublicAccessRequest`](api-public.md#ApprovePublicAccessRequest) | `POST /v1/public/names/{id}/requests/{request}/approve` | Approve a pending request. Access starts now, for the hours asked. |
| [`DenyPublicAccessRequest`](api-public.md#DenyPublicAccessRequest) | `POST /v1/public/names/{id}/requests/{request}/deny` | Deny a pending request. |
| [`RevokePublicAccessRequest`](api-public.md#RevokePublicAccessRequest) | `POST /v1/public/names/{id}/requests/{request}/revoke` | End an approved request now. The person's token ends within 15 minutes. |
| [`RemovePublicBackend`](api-public.md#RemovePublicBackend) | `DELETE /v1/public/names/{id}/backends/{backend}` | Remove a server. |

<a id="svc-resources"></a>

## Resources and tags

[Resources and tags API](api-resources.md)

| Operation | Request | Description |
|---|---|---|
| [`ListResources`](api-resources.md#ListResources) | `GET /v1/resources` | Resources, with filters. |
| [`GetResource`](api-resources.md#GetResource) | `GET /v1/resources/{id}` | One resource. |
| [`TagResource`](api-resources.md#TagResource) | `POST /v1/resources/{id}/tags` | Add or change tags on a resource (at most 50 tags). |
| [`UntagResource`](api-resources.md#UntagResource) | `POST /v1/resources/{id}/untag` | Remove tags from a resource. |
| [`ListTagKeys`](api-resources.md#ListTagKeys) | `GET /v1/resources/tag-keys` | The tag keys: defined ones and the ones in use, with their values. |
| [`CreateTagKey`](api-resources.md#CreateTagKey) | `POST /v1/resources/tag-keys` | Define a tag key, with an optional list of allowed values. |
| [`UpdateTagKey`](api-resources.md#UpdateTagKey) | `POST /v1/resources/tag-keys/update` | Rename a tag key on every resource (and in access rules), or change its description and allowed values. |
| [`DeleteTagKey`](api-resources.md#DeleteTagKey) | `POST /v1/resources/tag-keys/delete` | Take a tag key off every resource and delete it. Refused while access rules use it. |
| [`RenameTagValue`](api-resources.md#RenameTagValue) | `POST /v1/resources/tag-keys/rename-value` | Rename one value of a key on every resource (and in access rules). |
| [`ApplyTag`](api-resources.md#ApplyTag) | `POST /v1/resources/tag-keys/apply` | Put key=value on many resources, or take the key off them. |

<a id="svc-security"></a>

## Security

[Security API](api-security.md)

| Operation | Request | Description |
|---|---|---|
| [`GetSecuritySummary`](api-security.md#GetSecuritySummary) | `GET /v1/security/summary` | The last 24 hours in numbers. |
| [`ListSensors`](api-security.md#ListSensors) | `GET /v1/security/sensors` | The sensors on your servers. |

---

Generated from the API model of the VDR Tech platform. The same pages are at https://vdrtech.ai/docs/api-reference/.
