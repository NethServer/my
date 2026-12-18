# apitool

Dev CLI that produces real, hierarchy-aware backend JWTs by running the full
Logto OIDC login + `/auth/exchange` flow (the same a browser does), and creates
test orgs, users, and systems autonomously. Replaces the old `gen-tokens` (which
locally signed JWTs whose embedded `org_id` had no counterpart in the database).

All credentials of generated users are persisted in `.api-registry.json` so any
later token request is a single command — no manual re-login.

## Why apitool

| Concern | `gen-tokens` (removed) | `apitool` |
|---|---|---|
| Auth method | Local JWT signing | Real OIDC login + `/auth/exchange` |
| `org_id` in token | Hardcoded fakes (`distributor-org-id`) | Real Logto IDs of existing orgs |
| RBAC hierarchy validation | Fails (org not in DB) | Works |
| Create orgs / users / systems | No | Yes |

## Setup

```bash
# From backend/
make apitool                    # builds ./apitool

./apitool init                  # one-time: prompts for OIDC config + owner
                                # creds, verifies via login + exchange, then
                                # saves to backend/.api-registry.json
                                # (mode 0600, gitignored)
```

`init` is interactive and asks for:

| Prompt | What it is | Example |
|---|---|---|
| Logto endpoint | Your Logto tenant URL | `https://your-tenant.logto.app` |
| Logto app ID | The OIDC app the backend uses | `abc123def456` |
| Auth base URL | Host serving `/login-redirect` | `https://my.example.com` |
| Backend URL | Backend API base (incl. `/api`) | `https://my.example.com/api` |
| Owner email | An existing Owner-role user | `owner@example.com` |
| Owner password | That user's password | — |

Nothing is baked in: re-run `init` to point at a different tenant or env. Press
Enter at any prompt to keep the previously-saved value (shown in `[brackets]`).

The owner credentials are stored in cleartext in the registry file; this is a
dev-only tool and the file never leaves your machine.

## Commands

```
apitool init
apitool token <name>                                # use "owner" for the owner
apitool list

apitool create-org <type> <name> --vat=<12 digits> [--description=...]
                                  [--data-<key>=<value>] [--as=<user-key>]
apitool delete-org <name>

apitool create-user --org=<name> --email=<email> --name='<name>'
                    [--role=Admin] [--username=...] [--key=<reg-name>] [--as=<user-key>]
apitool delete-user <key>
apitool cleanup-orphans --org=<name>                # purge users in org not in registry

apitool create-system --org=<customer-name> <system-name>  [--as=<user-key>] [--register]
apitool register-system <system_secret>

apitool oauth-probe <user-key> --all                # third-party app: portal vs IdP
apitool oauth-probe <user-key> --app=<name>
apitool oauth-probe <user-key> --client-id=<id> --redirect-uri=<uri>

apitool refresh-roles                               # backfill user_roles in the registry

apitool authz provision                             # authorization suite: create the fixture
apitool authz provision --adopt                     # reuse fixture orgs/users already in the tenant, fixing drift
apitool authz personas                              # tokens vs config.yml (drift check)
apitool authz run [--layer=gate|scope|apps|special|lifecycle] [--filter=] [--personas=]
apitool authz coverage                              # every route has a declared intent?
apitool authz teardown --yes
```

## Authorization regression suite

`apitool authz` is the harness that answers "can this role, in this organization,
do this?" for every endpoint at once. It provisions a real hierarchy, mints a
token per persona, and asserts allowed/denied from hand-written intent — never
from the middleware wiring. See [backend/authz/README.md](../../authz/README.md)
for the layers, the spec format, and what it deliberately does not cover.

It refuses to run against a non-local backend: it creates organizations and users
and fires destructive verbs.

## Third-party apps: visibility is not authorization

`oauth-probe` drives a real OIDC authorization-code flow against a third-party
application as a registered user, and prints two independent answers:

- **portal** — whether the app appears in that user's `/third-party-applications`
  list. my filters that list through the per-app `access_control` stored in
  Logto `custom_data` (organization_ids AND organization_roles AND user_roles,
  fail-closed).
- **IdP** — whether Logto issues an authorization code for that client.

Logto does not read our `custom_data`, so the two can disagree. A row reading
`hidden` + `CODE ISSUED` means the user is not offered the app in the portal but
can still complete SSO by going straight to its login URL, which is a public
predictable address. In that case the only remaining gate is whatever the
application itself enforces on the token.

The probe never contacts the application: it inspects the `Location` header of
Logto's final redirect instead of following it, so no session is created
downstream. Each probe uses a fresh cookie jar, so it is a complete sign-in
rather than a reuse of an existing session.

`--as=<user-key>` runs the call authenticated as a registered user (default:
owner). Use it to build a real hierarchy where, for example, a Reseller is
created BY a Distributor user, so that Reseller becomes a child of that
Distributor in the RBAC graph.

`--data-<key>=<value>` on `create-org` is repeatable and populates arbitrary
fields under `custom_data` in the POST payload. Common keys: `address`,
`city`, `main_contact`, `email`, `phone`, `language` (`it`/`en`), `notes`.
Example:

```bash
./apitool create-org customer ACME --vat=123456789012 \
  --data-address='Via Roma 1' --data-city=Pesaro \
  --data-main_contact='Mario Rossi' --data-email=admin@acme.it \
  --data-language=it --data-notes='VIP'
```

`--role=` for `create-user` accepts the role name as exposed by `GET /api/roles`
(`Admin`, `Support`, `Backoffice`, `Reader`; inside the Owner organization only
`Staff` is assignable). Default `Admin`.

## Get a token, hit the API

```bash
TOK=$(./apitool token dist-admin)
curl -sk -H "Authorization: Bearer $TOK" https://my.example.com/api/me
```

Tokens are minted on every `apitool token` invocation by re-running the OIDC
flow with the saved credentials, so they're always fresh.

## Registry file

Path: `backend/.api-registry.json` (gitignored). Schema:

```json
{
  "config": { "logto_endpoint": "...", "logto_app_id": "...",
              "auth_base_url": "...", "backend_url": "..." },
  "owner":  { "email": "...", "password": "..." },
  "orgs":   { "<name>": { "type": "distributor|reseller|customer",
                          "logto_id": "...", "name": "...", "created_at": "..." } },
  "users":  { "<key>":  { "email": "...", "username": "...", "password": "...",
                          "logto_id": "...", "org_role": "...", "org_id": "...",
                          "org_name": "...", "created_at": "..." } }
}
```

`<name>` and `<key>` are the local aliases used by `--org=` and
`apitool token <key>`. Defaults: org name for orgs, email for users (override
with `--key`).

## Build a real test hierarchy

```bash
# Owner-level: top distributor
./apitool create-org distributor TestDist --vat=111111111111

# Distributor admin (so we can create things AS this distributor)
./apitool create-user --org=TestDist --email=dist@example.com --name='Dist Admin' \
                      --key=dist-admin

# Reseller created BY dist-admin → ends up under TestDist
./apitool create-org reseller TestRes --vat=222222222222 --as=dist-admin
./apitool create-user --org=TestRes --email=res@example.com --name='Res Admin' \
                      --key=res-admin

# Customers created BY res-admin → end up under TestRes
./apitool create-org customer TestCust1 --vat=333333333333 --as=res-admin
./apitool create-user --org=TestCust1 --email=c1@example.com --name='Cust1' \
                      --key=cust1-admin

# Systems live under customers
./apitool create-system --org=TestCust1 cust1-sys-A
```

Result: an Owner→Distributor→Reseller→Customer chain where every level has a
working user whose token reflects the real hierarchy.

## Push test alerts

`apitool` doesn't push alerts itself. Alerts **must go through the `collect`
service**, not directly to Mimir Alertmanager. Hitting Mimir on `:9009` directly
bypasses authentication, skips the server-side label enrichment
(`system_key`, `system_id`, `organization_*`, …) and annotation templating, and
is not how real appliances behave — the GET `/api/alerts` aggregation will not
show such alerts as expected.

`collect` authenticates the pushing **system** via HTTP Basic Auth
(`system_key:system_secret`) and injects `X-Scope-OrgID` itself from that
system's organization. So you push as a system, never as an org, and you never
send `X-Scope-OrgID` yourself.

`create-system` now prints both the `system_key` and the full `system_secret`
token (`my_<public>.<secret>`). The secret is only ever returned at creation
time — save it. Use `apitool create-system ... ` from the hierarchy example
above to get a system.

**The system must be registered before `collect` will accept it.** `collect`
rejects appliances that have a valid secret on file but never completed
`POST /api/systems/register` (you'd get `401 invalid system credentials` on the
push otherwise). Register it via apitool — two equivalent options:

```bash
# Option A (recommended): create + register in one step
./apitool create-system --org=TestCust1 cust1-sys-A --register

# Option B: register an already-created system later (e.g. after a rotation)
./apitool register-system 'my_<public>.<secret>'
```

Both wrap the public `POST /api/systems/register` endpoint (no Bearer required —
the secret IS the credential). If you'd rather hit it directly with curl:

```bash
curl -s -X POST "http://localhost:8080/api/systems/register" \
  -H "Content-Type: application/json" \
  -d "{\"system_secret\":\"$SYSTEM_SECRET\"}"
```

Then push the alert through `collect`:

```bash
NOW=$(date -u +"%Y-%m-%dT%H:%M:%SZ")
END=$(date -u -v+1H +"%Y-%m-%dT%H:%M:%SZ")

# collect: localhost:18081 in the docker-compose full stack
curl -s -X POST \
  "http://localhost:18081/api/services/mimir/alertmanager/api/v2/alerts" \
  -u "$SYSTEM_KEY:$SYSTEM_SECRET" \
  -H "Content-Type: application/json" \
  -d "[{\"startsAt\":\"$NOW\",\"endsAt\":\"$END\",
        \"labels\":{\"alertname\":\"HighCPU\",\"severity\":\"critical\",
                    \"instance\":\"test\"},
        \"annotations\":{\"summary\":\"Test alert\"}}]"
```

`collect` enriches the payload with the authoritative `system_key`,
`system_id`, `system_name`, `organization_*` labels itself — don't set them in
the request; any client-supplied values are overridden.

Then verify aggregation through `/api/alerts/totals` (and `/api/alerts`) with
each role's token.

## Known quirks

- **Customer ignores `organization_id`**: a Customer-role caller is always pinned
  to their own org. Passing a different `organization_id` does not return that
  org's data nor a `403` — it silently returns the caller's own data. Inherited
  from existing `resolveOrgID` logic; not specific to apitool.
- **Orphan users with `logto_id=None`**: if a `create-user` call partially fails
  (Logto sync errored mid-flow), the user can land in the local DB with
  `logto_id=null`. `cleanup-orphans` skips these because the API endpoints key
  off `logto_id`. Clean up via direct DB access if needed.

## Related

- [Backend README](../../README.md) — overall backend setup.
