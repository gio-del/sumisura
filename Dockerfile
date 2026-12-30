# The release image (ADR-0039): the Go backend plus the production frontend
# build it serves, on one port. Build context is the repo root.
#
# Development is unchanged and does not use this file — docker-compose.yml
# still builds backend/Dockerfile and runs the Vite dev server beside it.

FROM node:26-slim AS frontend
WORKDIR /app
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci
COPY frontend/. .
RUN npm run build

FROM golang:1.27 AS backend
WORKDIR /src
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/. .
# Stamped by the release workflow (--build-arg VERSION=x.y.z); an unset
# VERSION leaves the binary reporting "dev", as a local build should.
ARG VERSION=dev
# TARGETARCH is supplied by buildx for each platform it builds; CGO stays
# off so the result is a static binary that needs no cross-compiler.
ARG TARGETARCH
RUN CGO_ENABLED=0 GOARCH=${TARGETARCH} go build \
    -ldflags "-X github.com/gio-del/sumisura/backend/internal/version.Version=${VERSION}" \
    -o /out/server ./cmd/server
# The offline record commands, so an install from the image can restore an
# export and migrate records without Go or a checkout.
RUN CGO_ENABLED=0 GOARCH=${TARGETARCH} go build \
    -o /out/ ./cmd/restore-records ./cmd/migrate-records

# The prose clean-up scripts (issue #231): fetched and verified here, at
# build time, with the same lock and the same script the tailor-cv skill
# uses, so the running container needs no network for them.
FROM debian:bookworm-slim AS cleanskill
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates curl \
    && rm -rf /var/lib/apt/lists/*
COPY plugins/sumisura/skills/tailor-cv/clean-skill.lock /plugin/clean-skill.lock
COPY plugins/sumisura/skills/tailor-cv/scripts/clean-skill.sh /plugin/scripts/clean-skill.sh
# The cache directory is private (mktemp) and the server may not be root,
# hence the chmod.
RUN XDG_CACHE_HOME=/cache bash /plugin/scripts/clean-skill.sh > /tmp/skill-dir \
    && cp -r "$(cat /tmp/skill-dir)" /clean-skill \
    && chmod -R a+rX /clean-skill

# Same base and the same pinned tooling as backend/Dockerfile: Render shells
# out to typst and the ATS-parsability check to pdftotext, and render
# fidelity must not differ between a dev container and a release image
# (ADR-0012, ADR-0016). The typst version and the sha256 of its archives come
# from typst-version.txt at the repo root — bump them there, never here.
FROM debian:bookworm-slim
ARG TARGETARCH
COPY typst-version.txt /tmp/typst-version.txt
RUN . /tmp/typst-version.txt \
    && case "${TARGETARCH}" in \
         amd64) TYPST_ARCH=x86_64; TYPST_SHA256="$TYPST_SHA256_X86_64" ;; \
         arm64) TYPST_ARCH=aarch64; TYPST_SHA256="$TYPST_SHA256_AARCH64" ;; \
         *) echo "unsupported TARGETARCH: ${TARGETARCH}" >&2; exit 1 ;; \
       esac \
    && apt-get update && apt-get install -y --no-install-recommends \
      ca-certificates curl xz-utils python3 fonts-liberation poppler-utils=22.12.0-2+deb12u3 \
    && curl -fsSL "https://github.com/typst/typst/releases/download/v${TYPST_VERSION}/typst-${TYPST_ARCH}-unknown-linux-musl.tar.xz" \
      -o /tmp/typst.tar.xz \
    && echo "${TYPST_SHA256}  /tmp/typst.tar.xz" | sha256sum -c - \
    && tar -xf /tmp/typst.tar.xz -C /tmp \
    && mv "/tmp/typst-${TYPST_ARCH}-unknown-linux-musl/typst" /usr/local/bin/typst \
    && apt-get purge -y curl xz-utils \
    && apt-get autoremove -y \
    && rm -rf /var/lib/apt/lists/* /tmp/typst* /tmp/typst-version.txt

WORKDIR /workspace
# template/ is part of the image: it is code (pure presentation, ADR-0012),
# not user data. data/ and output/ are volumes the self-hoster supplies.
COPY template/ /workspace/template/
COPY --from=cleanskill /clean-skill /opt/clean-user-facing-text
COPY --from=backend /out/server /usr/local/bin/sumisura
COPY --from=backend /out/restore-records /out/migrate-records /usr/local/bin/
COPY --from=frontend /app/dist /workspace/web
# Readable whatever the umask of the checkout: the server may not be root.
RUN chmod -R a+rX /workspace
COPY --chmod=0755 docker-entrypoint.sh /usr/local/bin/sumisura-entrypoint

ENV DATA_DIR=/workspace/data \
    PROJECT_ROOT=/workspace \
    STATIC_DIR=/workspace/web \
    SUMISURA_CLEAN_SKILL_DIR=/opt/clean-user-facing-text \
    PORT=8080
EXPOSE 8080
# Starts the server (or restore-records / migrate-records, when named as the
# first argument) as the owner of /workspace/data when run as root.
ENTRYPOINT ["/usr/local/bin/sumisura-entrypoint"]
