# Cloudflare Tunnel on a Windows host

This runbook routes the TrustLayer API and operator dashboard through Cloudflare
Tunnel without opening inbound router ports. It assumes Docker Compose runs on
the same Windows PC as `cloudflared`.

## Hostnames and origin services

Create these public hostnames on one Cloudflare-managed tunnel:

| Public hostname | Tunnel service |
|---|---|
| `trustlayer-api.brainlesshuman.com` | `http://localhost:8080` |
| `trustlayer-admin.brainlesshuman.com` | `http://localhost:3000` |

The API hostname serves TrustLayerOS. The admin hostname serves its dashboard;
the dashboard's server-side API proxy uses the private Compose service URL
`http://api:8080`. There is no separate admin API service. Do not publish the
ML service (`:8001`), Postgres (`:5432`), Redis (`:6379`), ClickHouse
(`:8123` / `:9000`), or Mailpit (`:8025`).

Compose binds host ports to `127.0.0.1`, so they are available to the Windows
Tunnel connector on the same PC but not exposed on the LAN.

## Prepare the stack before exposing it

The default Compose settings are for local development. Do not create public
hostname routes while the stack is using development mode or placeholder
secrets.

1. Copy `.env.example` to `.env` in the `TrustLayerOS` directory. Keep `.env`
   private and out of source control.
2. Set `ENVIRONMENT=production`. Set unique random values of at least 32
   characters for `JWT_SECRET`, `WEBHOOK_SECRET`, `API_KEY_SECRET`, and
   `ENCRYPTION_KEY`. Hex output from a trusted local random generator is URL
   safe for the Postgres password as well.
3. Set `POSTGRES_PASSWORD` to a strong value. For a new database volume,
   Compose uses it both to initialize Postgres and to build the API connection
   string. Changing this variable does not change the password inside an
   already-initialized Postgres volume; migrate that database password and
   connection string deliberately. Do not delete the volume to rotate it.
4. Set `DASHBOARD_URL=https://trustlayer-admin.brainlesshuman.com`.
   Set `CORS_ORIGINS` to a comma-separated allowlist containing that exact
   origin and only the origins of browser applications that are approved to
   call the API. Do not use `*`.
5. Set `TRUSTLAYER_PLATFORM_ADMINS` to the intended operator email addresses.
   Keep `TRUSTLAYER_ENABLE_DEMO=false`; do not use demo accounts or demo keys.
6. For Hostinger Email, use `SMTP_HOST=smtp.hostinger.com` and
   `SMTP_PORT=587` (STARTTLS). Set both `SMTP_FROM` and `SMTP_USER` to the full
   mailbox address, and put that mailbox's password in `SMTP_PASSWORD`. The
   default Mailpit container is for local development and does not deliver
   email to users.
7. Set a strong `TRUSTLAYER_ML_TOKEN`; Compose passes it to both the API and ML
   service. Keep the token private.
8. Review the `.env` values and start the stack from `TrustLayerOS`:

   ```powershell
   docker compose config
   docker compose up --build -d
   docker compose ps
   ```

   Confirm `http://localhost:8080/ready` and
   `http://localhost:3000/login` work on the host. Production boot must fail
   rather than accept missing or development secrets.

## Create and install the tunnel

1. In Cloudflare Zero Trust, create a named, remotely managed tunnel and choose
   the Windows connector. Copy its connector token; do not put the token in
   this repository or share it in chat.
2. Add the two public hostnames from the table above in the tunnel's
   **Published application routes** (or **Public Hostnames**) and set the
   matching local service URLs.
3. On the Windows PC, install the Cloudflare `cloudflared` executable from
   Cloudflare's official download page. From an elevated PowerShell prompt,
   install it as a Windows service with the tunnel token:

   ```powershell
   cloudflared.exe service install <TUNNEL_TOKEN>
   Get-Service cloudflared
   ```

   Treat the token like a credential. If it is exposed, rotate it in
   Cloudflare and reinstall the service with the new token.
4. Confirm the connector is healthy in Cloudflare Zero Trust and verify:

   ```powershell
   Invoke-WebRequest https://trustlayer-api.brainlesshuman.com/health
   Invoke-WebRequest https://trustlayer-api.brainlesshuman.com/ready
   Invoke-WebRequest https://trustlayer-admin.brainlesshuman.com/login
   ```

5. Protect `trustlayer-admin.brainlesshuman.com` with a Cloudflare Access
   application limited to named operators, in addition to the dashboard's own
   sign-in. Do not place an interactive Access challenge in front of the API
   hostname; SDK clients need to reach the API directly and authenticate with
   TrustLayer API keys.
6. Keep the PC, Docker Desktop, the Compose services, and the `cloudflared`
   Windows service running. The tunnel cannot serve requests while the PC is
   off, asleep, disconnected, or running an unhealthy stack.

## Operational notes

- The API and admin hostnames identify TrustLayer independently of the company
  root domain and LifeOS.
- A separate admin API hostname is not needed: the dashboard uses the private
  API service address, and browser SDKs use `trustlayer-api.brainlesshuman.com`.
- The current free-zone certificate covers `brainlesshuman.com` and
  `*.brainlesshuman.com`. The product-prefixed hostnames above are one label
  below the zone apex, so they work without a paid certificate add-on. The
  nested names `api.trustlayer.brainlesshuman.com` and
  `admin.trustlayer.brainlesshuman.com` need Cloudflare Advanced Certificate
  Manager for this full-setup zone; that paid add-on was not enabled.
- A tunnel encrypts the connection to Cloudflare; it does not make a local
  development stack production-ready or provide uptime when the host PC is
  unavailable.
- Before inviting real users, verify backups and restore, key rotation,
  retention/deletion behavior, SMTP delivery, dashboard access, and the
  deployment's availability requirements.
- Use the TrustLayer production checklist in `secrets.md` and `deploy.md`.
