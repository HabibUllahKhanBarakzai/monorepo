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

Two databases are created: `preloved` for the app, and `preloved_langgraph` for
the LangGraph checkpointer, which manages its own tables and must not share a
migration owner with `apps/api`.

## `terraform/`

Cloud provisioning. Empty until the hosting target is chosen.

`*.tfstate` and `*.tfvars` are gitignored — state contains secrets. Use a remote
backend before there is more than one person or machine applying changes.

## Dockerfiles

Each app owns its own `Dockerfile`, next to the code it builds. All three can use
their own directory as the build context — the web app has no workspace
dependency on a sibling package, and its generated API client is committed inside
`apps/web`, so nothing needs to reach up to the repository root.

## Deployment targets, undecided

Worth choosing before writing Terraform, because it changes what Terraform even
manages. Constraints that matter here: the payment partner must be a licensed
Pakistani EMI/PSP, and buyer data residency may become a question as the FBR
integration lands.
