# syntax=docker/dockerfile:1

# --- build: frontend --------------------------------------------------
FROM node:22-alpine AS frontend
WORKDIR /src/web/frontend
COPY web/frontend/package.json web/frontend/package-lock.json ./
RUN npm ci
COPY web/frontend/ ./
RUN npm run build

# --- build: go binary ---------------------------------------------------
FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ cmd/
COPY internal/ internal/
# CGO_ENABLED=0: every dependency here (including modernc.org/sqlite) is
# pure Go, so a fully static binary is possible — that's what lets the
# final stage be scratch/distroless instead of needing glibc/musl present.
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/idsd ./cmd/idsd
# distroless has no shell to `mkdir` with, so the writable data directory
# (for the SQLite file) is created here, in a stage that has one, and
# copied over with the runtime stage's non-root ownership.
RUN mkdir -p /out/data

# --- runtime -------------------------------------------------------------
FROM gcr.io/distroless/static-debian12:nonroot AS runtime
WORKDIR /app
COPY --from=build /out/idsd ./idsd
COPY configs/ ./configs/
COPY --from=frontend /src/web/frontend/dist ./web/frontend/dist
COPY --from=build --chown=nonroot:nonroot /out/data ./data

# distroless/nonroot already runs as a non-root UID (65532); packet capture
# (when built with -tags pcap) additionally needs CAP_NET_RAW/CAP_NET_ADMIN,
# granted at `docker run` time (--cap-add=NET_RAW --cap-add=NET_ADMIN)
# rather than baked into the image — see md/11-DEPLOYMENT-CICD.md's
# minimum-privilege note and deploy/idsd.service for the systemd equivalent.
USER nonroot:nonroot

EXPOSE 8090
ENTRYPOINT ["/app/idsd"]
CMD ["-config", "/app/configs/config.yaml"]
