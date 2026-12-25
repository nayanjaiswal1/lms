# syntax=docker/dockerfile:1
# ─── Stage 1: Install dependencies ──────────────────────────────────────────
FROM node:26-alpine@sha256:5f34ae846dc28d3666d2929d94301a3cf79ca946c36f467525ee869dfb171e33 AS deps

# Bun does the installs (much faster than pnpm); Node still runs next build
# and the runtime. Copy the musl bun binary from the official alpine image.
COPY --from=oven/bun:1.3.14-alpine /usr/local/bin/bun /usr/local/bin/bun

WORKDIR /app

# git + ssh: @nayanjaiswal1/kit is a git dependency on a private repo (see backend/Dockerfile).
RUN apk add --no-cache git openssh-client

COPY package.json bun.lock ./

# Cache mount keeps bun's package cache across builds/retries, so a flaky
# registry connection doesn't re-download every package from scratch.
RUN --mount=type=cache,id=bun-cache,target=/root/.bun/install/cache \
    --mount=type=secret,id=kit_deploy_key,required=true \
    echo 'github.com ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIOMqqnkVzrm0SdG6UOoqKLsabgH5C9okWi0dh2l9GKJl' > /tmp/github_known_hosts && \
    GIT_SSH_COMMAND="ssh -i /run/secrets/kit_deploy_key -o IdentitiesOnly=yes -o UserKnownHostsFile=/tmp/github_known_hosts" \
    bun install --frozen-lockfile

# ─── Stage 2: Build ──────────────────────────────────────────────────────────
FROM node:26-alpine@sha256:5f34ae846dc28d3666d2929d94301a3cf79ca946c36f467525ee869dfb171e33 AS builder

COPY --from=oven/bun:1.3.14-alpine /usr/local/bin/bun /usr/local/bin/bun

WORKDIR /app

COPY --from=deps /app/node_modules ./node_modules
COPY . .

# NEXT_PUBLIC_* vars are inlined into the client bundle at build time — they
# must be passed as build args (see docker-compose.prod.yml `build.args`),
# not just as container-runtime env vars.
ARG NEXT_PUBLIC_API_URL
ARG NEXT_PUBLIC_APP_URL
ARG NEXT_PUBLIC_MEDIA_URL
ARG NEXT_PUBLIC_LAB_PROXY_URL
ARG NEXT_PUBLIC_LAB_IDE_PATH_MODE
ARG NEXT_PUBLIC_GOOGLE_OAUTH_ENABLED
ARG NEXT_PUBLIC_GITHUB_OAUTH_ENABLED
ARG NEXT_PUBLIC_LINKEDIN_OAUTH_ENABLED
ARG NEXT_PUBLIC_APP_VERSION
ENV NEXT_PUBLIC_API_URL=$NEXT_PUBLIC_API_URL \
    NEXT_PUBLIC_APP_URL=$NEXT_PUBLIC_APP_URL \
    NEXT_PUBLIC_MEDIA_URL=$NEXT_PUBLIC_MEDIA_URL \
    NEXT_PUBLIC_LAB_PROXY_URL=$NEXT_PUBLIC_LAB_PROXY_URL \
    NEXT_PUBLIC_LAB_IDE_PATH_MODE=$NEXT_PUBLIC_LAB_IDE_PATH_MODE \
    NEXT_PUBLIC_GOOGLE_OAUTH_ENABLED=$NEXT_PUBLIC_GOOGLE_OAUTH_ENABLED \
    NEXT_PUBLIC_GITHUB_OAUTH_ENABLED=$NEXT_PUBLIC_GITHUB_OAUTH_ENABLED \
    NEXT_PUBLIC_LINKEDIN_OAUTH_ENABLED=$NEXT_PUBLIC_LINKEDIN_OAUTH_ENABLED \
    NEXT_PUBLIC_APP_VERSION=$NEXT_PUBLIC_APP_VERSION

# Next.js standalone output bundles only the files needed to run the server.
# Set in next.config.ts: output: 'standalone'
ENV NEXT_TELEMETRY_DISABLED=1
# Cache mount persists Next's compile cache (.next/cache) so unchanged modules
# aren't recompiled on every build; it stays out of the image layers.
# next/font/google downloads its font files during the build; one timed-out request fails the whole image
# (a deploy was lost to it). Fonts that did download stay in the cache mount, so a single retry finishes the rest.
RUN --mount=type=cache,id=next-cache-v2,target=/app/.next/cache \
    bun run build || { echo "bun run build failed; retrying once (font downloads are network-bound)" >&2; sleep 10; bun run build; }

# ─── Stage 3: Production runtime ─────────────────────────────────────────────
FROM node:26-alpine@sha256:5f34ae846dc28d3666d2929d94301a3cf79ca946c36f467525ee869dfb171e33 AS runner

WORKDIR /app

ENV NODE_ENV=production
ENV NEXT_TELEMETRY_DISABLED=1

# Take Alpine's OpenSSL fixes (CVE-2026-124709) the day they ship; the base image tag can lag by days and
# the image-scan job fails the build on fixable HIGH CVEs.
RUN apk upgrade --no-cache libcrypto3 libssl3 busybox && \
    addgroup --system --gid 1001 nodejs && \
    adduser --system --uid 1001 nextjs && \
    rm -rf /usr/local/lib/node_modules/npm /usr/local/bin/npm /usr/local/bin/npx

# Copy standalone server and static assets
# --chown on each COPY instead of a trailing `chown -R /app`, which would
# duplicate the whole tree into another layer. Next.js writes its runtime
# prerender cache under .next, so the non-root server user must own it.
COPY --from=builder --chown=nextjs:nodejs /app/.next/standalone ./
COPY --from=builder --chown=nextjs:nodejs /app/.next/static ./.next/static
COPY --from=builder --chown=nextjs:nodejs /app/public ./public

USER nextjs

EXPOSE 3000

ENV PORT=3000
ENV HOSTNAME="0.0.0.0"

CMD ["node", "server.js"]
