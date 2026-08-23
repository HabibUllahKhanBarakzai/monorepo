# Terraform + Terragrunt

Infrastructure for Preloved on Google Cloud. Terraform describes resources;
Terragrunt supplies each copy of them with its region, environment and state
location, so the same modules stand up production, staging, or a throwaway
sandbox without being edited.

## Layout

```
infra/terraform/
├── root.hcl                    # backend + provider generation, included by every unit
├── bootstrap/                  # run once per project: budget alert + state bucket
├── modules/                    # plain Terraform. No Terragrunt, no environment knowledge.
│   └── project-services/
├── _envcommon/                 # one definition of each component, shared by all environments
│   └── project-services.hcl
└── europe-west9/
    ├── region.hcl              # region and zone, shared by every environment in it
    ├── prod/
    │   ├── env.hcl             # ← the only file naming a project or bucket
    │   └── project-services/terragrunt.hcl
    └── staging/                # copy of prod/, not applied yet
        ├── env.hcl
        └── project-services/terragrunt.hcl.example
```

Three rules keep this replicable:

1. **Modules know nothing about environments.** `modules/` is ordinary Terraform
   you could run by hand or lift into another repository.
2. **Components are defined once**, in `_envcommon/`. A unit under
   `<region>/<env>/` includes that definition and overrides only what genuinely
   differs — so the diff between two environments is visible instead of buried
   in duplication.
3. **Environment facts live in exactly one file.** `env.hcl` is the only place a
   project ID or bucket name appears. An environment is a GCP project: prod and
   staging share no resources, no state and no credentials.

State is keyed by the unit's path, so `europe-west9/prod/project-services` writes
to that same prefix inside the bucket. The layout on disk and the layout in the
bucket are the same thing.

## Prerequisites

Already installed on this machine: Terraform 1.5.7, Terragrunt 0.89.3,
gcloud 581. You also need a GCP project that exists and has billing attached.

Project creation is the one step left outside Terraform. It needs
organisation-level permissions that a project-scoped setup should not hold, and
putting it here would mean the state describing a project lived in a bucket
inside that same project. One command, once:

```sh
gcloud projects create preloved-prod --organization=<ORG_ID>
gcloud billing projects link preloved-prod --billing-account=<BILLING_ACCOUNT_ID>
```

```sh
gcloud auth login
gcloud auth application-default login    # what Terraform actually uses
gcloud config set project preloved-prod
```

## Standing up a new environment

**1. Enable the one API that Terraform needs before it can enable APIs.** This
is the bottom of the chicken-and-egg and the only step that is not Terraform:

```sh
gcloud services enable cloudresourcemanager.googleapis.com --project preloved-prod
```

**2. Bootstrap.** Creates the budget alert and the state bucket:

```sh
cd infra/terraform/bootstrap
cp terraform.tfvars.example terraform.tfvars   # edit project_id and bucket name
terraform init
terraform apply
```

The budget comes first on purpose. It is created before anything billable
exists, in code rather than by hand, so a new account inherits the alert instead
of depending on somebody remembering to add one.

Worth being clear about what it is: **an alert, not a cap.** GCP keeps serving
past the threshold. Nothing in this repository can prevent a large bill — it can
only make sure you hear about one early. Alerts email the billing account's
admins at 50%, 90% and 100% of actual spend, and once more when the forecast
says the month is on track to exceed it.

**3. Copy the project and bucket into the environment's `env.hcl`,** using the
`state_bucket` output from step 2.

**4. Apply a unit:**

```sh
cd ../europe-west9/prod/project-services
terragrunt apply
```

**5. Optionally move the bootstrap's own state into the bucket it just made**,
so no state is left on a laptop:

```sh
cd ../../../bootstrap
cp backend.tf.example backend.tf   # edit the bucket name
terraform init -migrate-state
```

## Adding an environment

This is the part the structure exists for. `europe-west9/staging/` is already
there as the worked example — bring it up by editing its `env.hcl`, running the
bootstrap against that project, and dropping the `.example` suffix:

```sh
cd europe-west9/staging
# edit env.hcl (3 values: project_id, state_bucket, labels)
mv project-services/terragrunt.hcl.example project-services/terragrunt.hcl
```

A third environment is a copy of one directory:

```sh
cp -r europe-west9/staging europe-west9/sandbox
# edit europe-west9/sandbox/env.hcl
```

Unit configs in an environment that is not live yet ship as
`terragrunt.hcl.example` rather than `terragrunt.hcl`. Terragrunt treats any
directory holding a `terragrunt.hcl` as a live unit, so a placeholder under that
name gets picked up by `run --all` and fails the whole stack.

A new **region** is the same move one level up: copy `europe-west9/`, edit its
`region.hcl`, and keep or drop the environments inside it.

No module changes, no `_envcommon` changes. Where staging genuinely differs — a
smaller VM, a shorter backup retention — that override goes in the staging unit,
and the fact that it is an override is the documentation.

## Day to day

```sh
terragrunt plan                      # inside a unit
terragrunt apply
terragrunt run --all plan            # every unit in the tree
terraform fmt -recursive             # before committing
terragrunt hclfmt
terragrunt hcl validate
```

## Conventions

- **Provider version is pinned** (`~> 6.0`) and `.terraform.lock.hcl` is
  committed. Reproducible applies are the point of a lock file; ignoring it
  gives you a different provider on every machine.
- **`disable_on_destroy = false` on every API.** Removing a service from a list
  should not switch off something a resource this code cannot see depends on.
- **The state bucket has `prevent_destroy`.** It is the record of everything
  that exists; an accidental destroy should not take it along.
- **The budget is scoped to one project**, not the whole billing account, so a
  second environment sharing that billing account gets its own separate alert.
- **Labels on everything.** They are what makes the billing console answer
  "what is costing money" rather than only "how much".
- **`terraform.tfvars` is gitignored, `terraform.tfvars.example` is not.** The
  example is the committed record of what has to be filled in.
- **Generated `backend.tf` and `provider.tf` are gitignored.** Terragrunt writes
  them into each unit at apply time.

## Region choice

There is **no GCP region in Pakistan**, so buyer data — names, delivery
addresses, phone numbers — sits in somebody else's jurisdiction. The choice is
which, and it was made on measurement rather than on a map.

This stack runs in **`europe-west9`, Paris**, with backups in
**`europe-west4`, Amsterdam**.

**Why not Mumbai.** `asia-south1` is the nearest region to Karachi at 883 km and
measured the *worst* of every option tried, at ~246 ms. Pakistani networks
frequently do not transit India directly, so the short path on the map is not a
short path in practice. Storing Pakistani personal data in India is also a
political exposure a marketplace should not take on by default.

**Why not the Gulf.** Doha (`me-central1`) ran here for a while and measured
~103 ms, worse than Singapore despite being far closer. It is also excluded from
GCS dual-region entirely — Google will not pair `me-central1` with any other
region, so cross-region bucket replication is simply unavailable there. The
decisive argument arrived from outside: in March 2026 drone strikes took two of
three availability zones offline in AWS `me-central-1` (UAE) and one in Bahrain,
and Iran struck the Bahrain facility again in July. Multi-zone redundancy did not
help, because the zones failed together. Dammam (`me-central2`) is closed to us
regardless: it is sold only through CNTXT in Saudi Arabia, or by invitation to
customers on Invoiced Billing.

**Why Europe.** AAE-1 runs Karachi → Gulf → Suez → Marseille, so Pakistan has
heavy, well-peered capacity into southern Europe, and the European regions
measured fastest from Karachi of everything tested. Paris was taken over Turin
(`europe-west12`), the other fast option: Turin carries no compute-optimised
machine types at all, costs more per hour, and cannot pair with Paris for a
dual-region bucket.

**Why Amsterdam for backups.** `europe-west9` and `europe-west4` form a
supported `EU` dual-region pair, which means Google replicates buckets across
both synchronously — one bucket name, no transfer job, no failover procedure.
A US backup region was considered and rejected: cross-continent dual-region does
not exist, so it would mean asynchronous replication and a runbook, and because
the backup region is also the failover region, recovering into the US would put
Pakistani users ~150 ms further away at precisely the worst moment.

Two things still ahead could reopen all of this: the FBR integration, and
whichever licensed Pakistani EMI/PSP becomes the payment partner. Either may
have its own requirement about where data sits, and the answer could point at a
local provider instead. Hosting in France also raises the question of whether
GDPR attaches; the likely reading is that it does not, absent an EU
establishment or EU customers, but it is worth confirming before launch.

**On moving regions.** A GCS bucket's location is immutable, and
`gcloud storage buckets relocate` requires a paid Storage Intelligence
subscription in both the source and destination regions. Every move recorded
above was therefore done by backing the state up, deleting the bucket, and
recreating it under the same name — see "Adding an environment" for the
directory side of it.

## What is not here yet

Only `project-services` exists so far, deliberately — it is small and safe, and
proves the whole chain works end to end. Still to come: network and firewall,
the static IP, the VM and its disk, the GCS buckets for photos and database
dumps, Secret Manager entries, Artifact Registry, and snapshot schedules.
