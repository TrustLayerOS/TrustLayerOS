# Security and data-flow inventory

**Status:** code-level inventory for the repository's current self-hosted
deployment model. It is not a threat-model sign-off, privacy assessment,
penetration-test report, or certification.

## System boundaries

The local Compose stack exposes the API and dashboard on loopback. PostgreSQL,
Redis, ClickHouse, and Mailpit are also loopback-bound; the ML service and
worker have no host-published ports. In a hosted deployment, the operator must
put TLS at the public edge and keep the ML service, databases, and Redis on
private networks. See [deploy.md](../ops/deploy.md).

```text
Browser / server SDK
        |
        | HTTPS at deployment edge; project public or server secret key
        v
Go API -----> PostgreSQL
   |              |
   |              +---- sessions, events, consent, policies,
   |                    audit/operational logs, webhook records
   +-----------> Redis stream -----> Go worker
   |
   +-----------> private Python ML service
   |
   +-----------> ClickHouse analytics
   |
   +-----------> configured outbound webhook destination

Dashboard -----> Go API and (where configured) ML service
```

The diagram describes code and the sample Compose topology. It does not prove
that a hosted deployment has equivalent network rules, encryption, backups,
or data residency.

## Data inventory

| Data | Entry and processing | Persistence / recipients | Controls and gaps |
|---|---|---|---|
| API credentials | Users create project keys; clients send public or secret keys to the API. | PostgreSQL stores bcrypt hashes and short prefixes; plaintext key material is returned only during creation. | Project secret keys belong on servers. Key rotation is create-new/revoke-old; no managed KMS rotation workflow is established. |
| Session metadata and identifiers | SDK/API creates sessions with project, type, optional user ID, and metadata. | PostgreSQL; selected operational/analytics data may also reach Redis or ClickHouse. | Requests are organization/project scoped. Confirm tenant-isolation and deletion behavior against the actual hosted schema and deployment. |
| Event signals and scores | SDK sends events to the Go API. The API strips client-supplied authenticity scores, checks session ownership and biometric consent, and calls the internal ML service where applicable. | Events are stored in PostgreSQL and enqueued in Redis; workers update session/evaluation state. Analytics may be written to ClickHouse. | A Redis enqueue failure is logged after the PostgreSQL event is stored. The production topology and recovery behavior require operational validation. |
| Biometric media and derived features | Face/audio/liveness event payloads may include image, audio, PCM, or feature data. Biometric event types require stored consent when a subject and consent service are available; scene-style events may rely on client-attested consent. | By default, raw image/audio/PCM fields are removed before event persistence. Feature vectors are field-encrypted with AES-GCM when retained. If `store_raw_media` is explicitly enabled, raw media remains in event data and is stored in PostgreSQL/Redis payloads. | Application-level field encryption is not applied to raw media in the opt-in retention path. Database/storage encryption depends on deployment and is not proven here. Do not enable raw retention without an approved purpose, retention period, access controls, and storage-encryption evidence. |
| Consent records | Consent grant/revocation is managed by the API. | PostgreSQL records organization, user, consent type, timestamps, IP address, and user agent. | A consent ledger lookup outage now returns an error to ingestion instead of being treated as an ordinary denial. Consent UX and legal basis still need market-specific review. |
| Audit and operational logs | API and worker record administrative and request activity. | PostgreSQL; log payload summaries redact raw image/audio/PCM fields. Audit writes are best-effort and log failures rather than blocking the request. | Best-effort audit writes are not tamper-proof evidence. Alerting, access review, immutable retention, and audit-loss detection are not established by this code inventory. |
| Webhook payloads | The worker/API dispatches configured events to customer endpoints. | PostgreSQL stores endpoint configuration and delivery history; signed payloads leave the deployment boundary. | Delivery uses HMAC signatures and timestamps. Destinations require HTTPS and public DNS/IP addresses; redirects and proxy use are disabled. The receiver's replay-window enforcement is customer-owned. |
| Model artifacts and training inputs | Python ML loads configured model files; the repository contains synthetic fixtures and model artifacts. | Model files are mounted into the ML container. No production customer-data training pipeline is established by this repository review. | Do not infer customer-data non-use from this inventory alone. Operators must inventory external training jobs, object stores, notebooks, and subprocessors before making that assurance. |
| Backups and derived data | Deployment operators choose backup/export mechanisms. | Not fully specified by the repository. Deletion in primary PostgreSQL does not prove deletion from backups, replicas, analytics stores, or external systems. | Define backup retention, restore access, deletion expiry, and analytics/derived-data handling for each deployment before customer commitments. |
| Email and other subprocessors | Auth and account workflows can send email through configured SMTP. Webhooks and hosting/monitoring may introduce other providers. | In local Compose, Mailpit is used; production SMTP, hosting, monitoring, and model services are operator-selected. | No authoritative production subprocessor list or data-location inventory is present in the repository. Publish one for each hosted product configuration. |

## Security controls present in code

- API-key validation checks bcrypt hashes and excludes revoked keys.
- Organization and project scope is applied to user and project-key request
  paths; project keys cannot select a different project.
- Client-supplied authenticity scores are removed before server scoring.
- Production API configuration requires strong application and encryption
  secrets. The ML service separately refuses production startup without its
  internal token.
- Biometric events require consent checks; unavailable consent storage fails
  ingestion closed.
- When feature vectors are retained, missing encryption or a serialization /
  encryption error fails ingestion instead of persisting those features in
  plaintext.
- Webhook egress rejects non-HTTPS and non-public destinations and does not
  follow redirects or use ambient proxy settings.
- Project archival revokes its API keys in the same database transaction.

These are implementation controls, not evidence that every route, migration,
deployment, and failure mode has been independently tested.

## Evidence still required

1. Maintain a threat model with named owners, trust boundaries, abuse cases,
   mitigations, and review dates.
2. Replace the custom `DeriveKey` byte transform with a documented
   high-entropy key provisioning and versioned envelope/KMS design. The
   current minimum-length check does not measure entropy, and there is no
   key-version marker or safe re-encryption workflow; changing derivation
   without migration would make existing ciphertext unreadable.
3. Verify cross-tenant access for every API resource, including exports,
   logs, analytics, webhooks, and project archival/restoration.
4. Add database-backed tests for deletion, retention, key revocation,
   webhook signature/replay handling, and audit failure/retention behavior.
5. Establish key provisioning, rotation, revocation, recovery, and access
   review procedures for production secrets and encryption keys.
6. Demonstrate encrypted transport and storage, backup/restore behavior,
   data residency, and deletion propagation in each hosted environment.
7. Document lawful basis, consent withdrawal, subprocessors, retention,
   incident response, and biometric-data handling with qualified privacy
   counsel.
8. Obtain an independent penetration test and track remediation before
   making enterprise-security or certification claims.
