# Terraform + Terragrunt

Infrastructure for Preloved on Google Cloud. Terraform describes resources;
Terragrunt supplies each copy of them with its account, region and state
location, so the same modules stand up production, staging, or a throwaway
sandbox without being edited.

## Layout

```
infra/terraform/
├── root.hcl                    # backend + provider generation, included by every unit
├── bootstrap/                  # run once per account: budget alert + state bucket
├── modules/                    # plain Terraform. No Terragrunt, no account knowledge.
│   └── project-services/
├── _envcommon/                 # one definition of each component, shared by all accounts
│   └── project-services.hcl
└── accounts/
    ├── _template/              # copy this to add an account
    └── preloved-prod/
        ├── account.hcl         # ← the only file naming a project or bucket
        └── asia-south1/
            ├── region.hcl
            └── project-services/terragrunt.hcl
```

Three rules keep this replicable:

1. **Modules know nothing about accounts.** `modules/` is ordinary Terraform you
   could run by hand or lift into another repository.
2. **Components are defined once**, in `_envcommon/`. A unit under `accounts/`
   includes that definition and overrides only what genuinely differs — so the
   diff between two environments is visible instead of buried in duplication.
3. **Account facts live in exactly one file.** `account.hcl` is the only place a
   project ID or bucket name appears.

State is keyed by the unit's path, so
`accounts/preloved-prod/asia-south1/project-services` writes to that same prefix
inside the bucket. The layout on disk and the layout in the bucket are the same
thing.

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

## Standing up a new account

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

**3. Copy the account's name and bucket into its `account.hcl`,** using the
`state_bucket` output from step 2.

**4. Apply a unit:**

```sh
cd ../accounts/preloved-prod/asia-south1/project-services
terragrunt apply
```

**5. Optionally move the bootstrap's own state into the bucket it just made**,
so no state is left on a laptop:

```sh
cd ../../../../bootstrap
cp backend.tf.example backend.tf   # edit the bucket name
terraform init -migrate-state
```

## Adding another account

This is the part the structure exists for:

```sh
cp -r accounts/_template accounts/preloved-staging
cd accounts/preloved-staging
mv REGION asia-south1
mv asia-south1/project-services/terragrunt.hcl.example \
   asia-south1/project-services/terragrunt.hcl
# edit account.hcl (4 values) and asia-south1/region.hcl (2 values)
```

The template's unit config ships as `terragrunt.hcl.example` rather than
`terragrunt.hcl`. Terragrunt treats any directory holding a `terragrunt.hcl` as
a live unit, so a template under that name gets picked up by `run --all` and
fails the whole stack on its placeholder values.

Then run the bootstrap against the new project and apply. No module changes, no
`_envcommon` changes. Where staging genuinely differs — a smaller VM, a shorter
backup retention — that override goes in the staging unit, and the fact that it
is an override is the documentation.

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
  second account sharing that billing account gets its own separate alert.
- **Labels on everything.** They are what makes the billing console answer
  "what is costing money" rather than only "how much".
- **`terraform.tfvars` is gitignored, `terraform.tfvars.example` is not.** The
  example is the committed record of what has to be filled in.
- **Generated `backend.tf` and `provider.tf` are gitignored.** Terragrunt writes
  them into each unit at apply time.

## Data residency — settle this before production traffic

There is **no GCP region in Pakistan**. `asia-south1` is Mumbai, the closest and
lowest-latency option, which means Pakistani buyer data — names, delivery
addresses, phone numbers — would be stored in India.

`infra/README.md` already flags this, and it interacts with two things that are
still ahead: the FBR integration, and whichever licensed Pakistani EMI/PSP
becomes the payment partner. Both may have their own requirements about where
data sits. Worth answering before it is load-bearing, because the answer could
point at a local provider instead — which would change what this Terraform
manages, not just where it points.

## What is not here yet

Only `project-services` exists so far, deliberately — it is small and safe, and
proves the whole chain works end to end. Still to come: network and firewall,
the static IP, the VM and its disk, the GCS buckets for photos and database
dumps, Secret Manager entries, Artifact Registry, and snapshot schedules.
