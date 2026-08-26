# Deploy

The production stack for the single VM: `docker-compose.prod.yaml`, a `Caddyfile`,
and the shape of the `.env` that feeds them.

## Topology

```
             :80
              │
          ┌───▼────┐
          │ caddy  │── /ops/* ─── operations
          └───┬────┘                 │
              │                      │
              ├── everything else ─ web
              │                      │
              └── /media, /v1 ───── api
                                     │  │
                            ┌────────▼┐ ┌▼────────┐
                            │ postgres│ │  redis  │
                            └─────────┘ └─────────┘
```

**One published port.** Caddy holds `:80`; nothing else is reachable from
outside. The GCP firewall independently allows only 80/443 and IAP's SSH range,
so this is defence in depth rather than the only control.

**Caddy is the single public boundary.** It exposes API media and `/v1/*`, mounts
the staff console at `/ops/*`, and sends the remaining traffic to the customer
web app — while only `:80` is open. Path-based proxying satisfies all three
without a second port or a second IP.
When a domain arrives, replace `:80` in the `Caddyfile` with the hostname and
Caddy obtains a certificate automatically; nothing else changes.

**State is on the data disk by explicit path.** `/mnt/data/{postgres,redis,media,
verification,caddy}` are bind mounts, so what gets snapshotted to `europe-west4`
is readable straight from the compose file.

**Migrations run before the API starts, on every deploy.** `goose up` is
idempotent, and `api` waits on `service_completed_successfully`, so a binary
never runs against a schema older than itself.

## On the instance

```
/opt/preloved/
├── docker-compose.prod.yaml   ← copied by CI on every deploy
├── Caddyfile                  ← copied by CI on every deploy
└── .env                       ← placed once, by hand, chmod 600. NEVER by CI.
```

Ansible creates `/opt/preloved` and the `/mnt/data` subdirectories (`roles/app`).
It does not deploy the application — that split is deliberate, so a code deploy
never re-runs OS configuration.

## Secrets

`.env` lives on the box and does not pass through GitHub. CI updates only the
changed service's `*_IMAGE_TAG` and restarts that service; it never learns the
database password, the OTP pepper or the AI key. A compromised CI token can
then deploy an image, which is bad, rather than read the database, which is
worse.

First-time setup:

```sh
gcloud compute ssh preloved-app --zone europe-west9-a --tunnel-through-iap
sudo install -m 600 -o $USER /dev/null /opt/preloved/.env
# paste the filled-in .env.prod.example, then:
chmod 600 /opt/preloved/.env
```

Values that are not optional, because the API refuses to start without them:

| Variable | Why |
|---|---|
| `OTP_PEPPER` | production rejects anything under 32 bytes |
| `AI_API_KEY`, `AI_BASE_URL`, `AI_MODEL` | production requires a hosted Gemini or DashScope key, model, and HTTPS endpoint |
| `POSTGRES_PASSWORD` | no default, deliberately |
| `PUBLIC_BASE_URL` | becomes `WEB_ORIGIN` (CORS) and the media URL prefix |

## What a deploy does

```sh
# If apps/api changed, the matrix contains only "api". The same shape applies
# independently to web and operations, and multiple entries run in parallel.
docker build -t $REGISTRY/api:$GIT_SHA apps/api
docker push $REGISTRY/api:$GIT_SHA

# After every selected image is safely in Artifact Registry, one serialized
# deploy job updates API_IMAGE_TAG and starts the affected Compose service.
sudo bash /tmp/deploy-changed-services.sh "$GIT_SHA" api
```

Tags are git SHAs, never `latest`, so what is running is always identifiable and
a rollback is a known value rather than an archaeology exercise.

Validate the compose file before shipping a change to it:

```sh
docker compose -f docker-compose.prod.yaml --env-file /path/to/.env config --quiet
```

Variables marked `:?` fail loudly at that point rather than starting a
half-configured stack.

## GitHub Actions configuration

`.github/workflows/deploy.yml` runs on pushes to `main`. It detects changes
under each `apps/<service>` directory, builds the selected images as a matrix,
then performs one VM update after every image has pushed successfully. Changes
to `infra/deploy/**` or to the workflow select all three services.

Create a protected GitHub environment named `production` to gate the final VM
update, then add these repository secrets (the parallel build jobs also need
them, before the environment-gated deploy job starts):

| Variable | Example |
|---|---|
| `GCP_PROJECT_ID` | `preloved-prod` |
| `GCP_REGION` | `europe-west9` |
| `GCP_ZONE` | `europe-west9-a` |
| `GCP_VM_NAME` | `preloved-app` |
| `ARTIFACT_REGISTRY_REPOSITORY` | `preloved` |
| `GCP_WORKLOAD_IDENTITY_PROVIDER` | `projects/123456789/locations/global/workloadIdentityPools/github/providers/monorepo` |
| `GCP_DEPLOY_SERVICE_ACCOUNT` | `github-deploy@preloved-prod.iam.gserviceaccount.com` |

Use Workload Identity Federation restricted to
`HabibUllahKhanBarakzai/monorepo` and the `main` ref; do not add a service-account
JSON key to GitHub. The deploy identity needs only:

- Artifact Registry writer on the `preloved` repository.
- Compute Viewer, IAP-secured Tunnel User and OS Admin Login for SSH through
  IAP and the `sudo` deploy command.
- Service Account User on the VM's attached service account, which OS Login
  requires when the target VM has a service account.
- `roles/iam.workloadIdentityUser` on the deploy service account for the
  repository's federated principal.

The VM's own service account remains read-only in Artifact Registry. Before the
first workflow run, copy `.env.prod.example` to `/opt/preloved/.env` and fill in
its non-image values. The first commit adding the workflow selects and builds
all three images, so all three initial image tags are populated together.

## Not here yet

**Media on GCS.** `MEDIA_STORAGE=local` puts uploads on the data disk, which
works and is snapshotted. Moving to the EU dual-region bucket changes four lines
in the `api` service and nothing else.
