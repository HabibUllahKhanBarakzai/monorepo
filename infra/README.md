# infra

## `local/`

Development dependencies as a docker-compose stack: Postgres and Redis. Host
ports are offset from the defaults (5433, 6380) so this never collides with a
Postgres or Redis already running on the machine.

```sh
make up      # start
make psql    # shell into the app database
make down    # stop
```

One `preloved` database stores application and listing-intake state. Goose
migrations in `apps/api` are its only schema owner.

## `terraform/`

Cloud provisioning for Google Cloud, with Terragrunt supplying region and
environment. See `terraform/README.md` for the layout and for how to stand the
stack up in a new environment.

Everything runs in `europe-west9` (Paris), with backups in `europe-west4`
(Amsterdam) — see "Region choice" in `terraform/README.md` for why, and why it
is neither Mumbai nor the Gulf.

State lives in a per-environment GCS bucket created by `terraform/bootstrap/`;
`*.tfstate` and `*.tfvars` are gitignored because they contain secrets.

## Dockerfiles

Each deployable app owns its own `Dockerfile`, next to the code it builds. Both can use
their own directory as the build context — the web app has no workspace
dependency on a sibling package, and its generated API client is committed inside
`apps/web`, so nothing needs to reach up to the repository root.

## Deployment targets, undecided

Worth choosing before writing Terraform, because it changes what Terraform even
manages. Constraints that matter here: the payment partner must be a licensed
Pakistani EMI/PSP, and buyer data residency may become a question as the FBR
integration lands.
