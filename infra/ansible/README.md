# Ansible

Configures the inside of the VM. Terraform builds the machine; this decides what
is installed on it.

## If you have not used Ansible before, read this bit

Five words cover almost everything:

| Word | What it is | Here |
|---|---|---|
| **Inventory** | the list of machines | `inventory/hosts.yml` — one host, `preloved-app` |
| **Playbook** | what to run, and where | `site.yml` |
| **Role** | a reusable bundle of tasks | `roles/common`, `roles/docker` |
| **Task** | one step | "Install baseline packages" |
| **Module** | the thing a task calls | `apt`, `file`, `copy`, `systemd` |

The property that matters is **idempotence**. A module does not "run a command",
it *asserts a state*: `apt: name=git state=present` means "git should be
installed", so on the second run it checks, finds git, and does nothing. This is
why the last line of output is the one to read:

```
preloved-app : ok=15  changed=0  unreachable=0  failed=0
```

`changed=0` on a second run means the playbook and the machine agree. If a task
reports `changed` on every run, that task is lying about something and should be
fixed — there is an example of exactly that in `roles/docker/tasks/main.yml`,
where `gcloud auth configure-docker` had to be replaced with a plain file write.

Two more terms you will see in the files:

- **facts** — what Ansible discovers about the host before running anything
  (`ansible_facts.distribution_release` is used to pick the apt suite).
- **handlers** — tasks that run only if something changed, and only once per
  run. `Restart docker` is a handler, so editing `daemon.json` restarts Docker
  once rather than once per change.

## Running it

```sh
cd infra/ansible

ansible app_servers -m ping          # can I reach the box at all?
ansible-playbook site.yml --check    # dry run: what would change?
ansible-playbook site.yml            # apply
ansible-playbook site.yml --diff     # apply, showing file-level diffs
ansible-playbook site.yml -v         # more detail; -vvv for connection debugging
```

`--check` is worth the habit. It is the thing Terraform's startup script could
never do: answer "what would change?" without touching the machine or needing a
reboot to find out.

One caveat: **check mode cannot see past a change it did not make.** On a fresh
box `--check` fails at "Install Docker engine" because the Docker apt repository
was only *reported* as added, so the package is genuinely not in the index yet.
That failure is expected, not a bug.

## How it reaches the machine

Port 22 is closed to the internet — the firewall only permits Identity-Aware
Proxy. Ansible therefore tunnels, via a `ProxyCommand` in `group_vars/all.yml`
that wraps `gcloud compute start-iap-tunnel`. There is no bastion host and no
public SSH port.

Two things this depends on, both of which cost an hour to work out the first
time:

- **`ansible_user`** is the OS Login POSIX name, e.g.
  `hello_habibullahkhan_gmail_com`, derived by Google from the signed-in
  account. It is looked up, never hardcoded.
- **`ansible_ssh_private_key_file`** must point at `~/.ssh/google_compute_engine`
  — the keypair `gcloud compute ssh` creates and registers with OS Login. Plain
  SSH has no way to guess this, and without it you get
  `Permission denied (publickey)` even though `gcloud compute ssh` works fine.

## Swapping the GCP account

This is designed for it. Nothing in this directory names a project, a zone, a
region, a username or an IP address — every one of those is discovered when the
playbook runs, in `group_vars/all.yml`. So the whole procedure is:

```sh
gcloud auth login                        # the new account
gcloud auth application-default login    # what Terraform uses
gcloud config set project NEW_PROJECT_ID

# stand the infrastructure up in the new project
cd ../terraform/bootstrap && terraform apply
cd ../<region>/prod/vm    && terragrunt apply

# then, unchanged:
cd ../../../ansible && ansible-playbook site.yml
```

No edits here at all. The first task in `site.yml` prints what it resolved, so
you can confirm before anything is touched:

```
project=… zone=… region=… user=… registry=…
```

If a lookup ever resolves wrongly, override it rather than editing the file:

```sh
ansible-playbook site.yml -e gcp_project=some-other-project
```

The one assumption that would need revisiting is the **instance name**
(`preloved-app` in `inventory/hosts.yml`). Terraform sets it from
`_envcommon/vm.hcl`, so as long as that stays the same the inventory does too.

## Two things that bit us, so you do not have to rediscover them

**`lookup('pipe', ...)` runs a shell.** gcloud's `--format=value(...)` contains
parentheses, which a shell reads as syntax, so the format argument must be
quoted. Symptom: `returned 2`.

**Keep each lookup on one line.** In a folded YAML scalar (`>-`), a
*more-indented* continuation line keeps its newline instead of folding to a
space, and the shell then receives two broken commands. Symptom: `returned 127`.

## What this does not do

Deploying application versions. That belongs in CI: build the image, push it to
Artifact Registry, then `docker compose pull && docker compose up -d`. Ansible
owns the *shape* of the host; the container tag is not part of that shape, and
conflating them means every code deploy re-runs your OS configuration.

Also not here yet, because it depends on an Artifact Registry repository and
published images that do not exist:

- the `docker-compose.yml` for api, web, Postgres and Redis
- fetching secrets from Secret Manager into an env file at service start
- a systemd unit to keep the stack running across reboots
- Postgres WAL archiving to the Amsterdam bucket

## Why the disk mount stays in Terraform

`modules/vm/scripts/mount-data-disk.sh` is not moving here. It has to work at
first boot, before anything — including Ansible — can connect. Ansible then
refuses to proceed unless it finds the disk mounted, in `site.yml`'s
`pre_tasks`, because every path below `/mnt/data` would otherwise silently write
to the small boot disk and vanish on the next rebuild.
