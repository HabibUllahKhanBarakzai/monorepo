# syntax=docker/dockerfile:1
ARG PNPM_VERSION=8.15.9
ARG NODE_VERSION=22

# ---------------------------------------------------------------- build
FROM node:${NODE_VERSION}-alpine AS build
ARG PNPM_VERSION
WORKDIR /app
RUN corepack enable && corepack prepare pnpm@${PNPM_VERSION} --activate

COPY package.json pnpm-lock.yaml ./
RUN --mount=type=cache,target=/root/.local/share/pnpm/store \
    pnpm install --frozen-lockfile

COPY . .

# The staff console is served under /ops on the shared public IP, so Vite has to
# emit asset URLs with that prefix. Passed as a flag rather than set in
# vite.config.ts, which keeps the dev server — where it is served at the root —
# working unchanged.
ARG BASE_PATH=/ops/
RUN pnpm exec tsc -b && pnpm exec vite build --base=${BASE_PATH}

# -------------------------------------------------------------- runtime
# alpine-slim, not plain alpine: the stock nginx:alpine bundles njs and a set of
# dynamic modules this SPA never loads, and they are most of its size. What
# remains still has core http, gzip and try_files, which is all a static SPA
# needs.
#
# A busybox httpd image would be smaller still, but it cannot express the
# fallback rewrite, so every deep link would 404 on refresh.
FROM nginx:alpine-slim AS runtime

COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /app/dist /usr/share/nginx/html

# nginx:alpine's default config writes to /var/cache/nginx and /var/run, so an
# unprivileged user needs those. Port 8080 rather than 80 for the same reason:
# binding below 1024 requires a capability this container should not hold.
RUN chown -R 101:101 /var/cache/nginx /var/log/nginx /usr/share/nginx/html \
 && touch /var/run/nginx.pid && chown 101:101 /var/run/nginx.pid

USER 101:101

EXPOSE 8080

CMD ["nginx", "-g", "daemon off;"]
