# apps/e2e — Playwright

Drives the real web app against a real `api` and a real Postgres. Nothing is
stubbed.

These specs exist for the seam the other suites structurally cannot reach. The
Go journey tests prove the rules; the Vitest suite proves the pure functions.
Only a browser can prove that the challenge cookie survives a reload, that six
inputs submit as one code, that a Server Action's redirect lands where it should,
and that a rejection appears somewhere a person can see it.

## Running

Three processes, in three terminals:

```sh
make up                                                   # Postgres and Redis

DATABASE_URL="postgres://preloved:preloved@localhost:5433/preloved?sslmode=disable" \
OTP_ECHO=true OTP_REQUESTS_PER_IP=500 TRUSTED_PROXIES="127.0.0.1,::1" \
make api-run

PRELOVED_API_URL=http://localhost:8080 PRELOVED_SHOW_DEV_OTP=true \
make web-dev
```

then

```sh
make e2e-install    # once
make e2e
```

### Why these environment variables

**`OTP_ECHO=true`** returns the code in the API response, and
`PRELOVED_SHOW_DEV_OTP=true` lets the web app render it on the code screen.
There is no SMS provider yet, so this is how the flow is completed — by a person
or by a spec. Three independent gates have to be open for a code to be visible:
the API refuses `OTP_ECHO` unless `PRELOVED_ENV=development`, and the web app
checks both `NODE_ENV` and its own flag.

**`OTP_REQUESTS_PER_IP=500`** raises the per-IP limit. The whole suite comes from
one address, which is not the shape the production limit is tuned for. The
per-number limit is deliberately **not** configurable: that one protects a real
person from having their number used as an SMS target, and no test needs it
relaxed.

**`TRUSTED_PROXIES="127.0.0.1,::1"`** lets the API accept the browser address
forwarded by the local Next.js server. Without it, the safe default ignores the
forwarding header and every test request is attributed to the web server.

## Conventions

- **Serial, one worker.** One account per phone number is a hard rule, so
  parallel workers would collide on the numbers themselves.
- **Numbers and handles are seeded from the clock**, so a failure names the
  account it used and a re-run does not trip over the last one.
- **Two device projects.** `chromium` for the desktop shape, `Pixel 7` because
  that is the device that actually matters — sellers photograph, list and sign
  up on a phone.
- **Query the way a person interacts.** Where a control is `sr-only` behind a
  visible label, the spec clicks the label. A spec that reaches for the hidden
  input passes while the thing a user touches is broken.
- Next renders a `role="alert"` route announcer on every page, so alerts are
  queried through the `contentAlert` helper, which scopes to `<main>`.
