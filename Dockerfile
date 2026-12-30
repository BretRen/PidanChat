FROM node:26-bookworm AS web
WORKDIR /src/frontend
RUN npm install -g pnpm@12.23.0
COPY frontend/ ./
RUN pnpm install --frozen-lockfile && pnpm run build

FROM golang:1.27-bookworm AS source
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY main.go ./
COPY internal/ internal/
COPY migrations/ migrations/
COPY --from=web /src/frontend/build frontend/build

FROM golang:1.27-bookworm AS schema
WORKDIR /src
COPY go.mod ./
COPY internal/chat/ internal/chat/
COPY tools/pidandoc/ tools/pidandoc/
RUN go run ./tools/pidandoc

FROM node:26-bookworm AS documentation
WORKDIR /src/docs
ENV ASTRO_TELEMETRY_DISABLED=1
RUN npm install -g pnpm@12.23.0
COPY docs/package.json docs/pnpm-lock.yaml docs/pnpm-workspace.yaml ./
RUN pnpm install --frozen-lockfile
COPY docs/ ./
COPY frontend/static/favicon.svg ../frontend/static/favicon.svg
COPY --from=schema /src/docs/public/openapi.json public/openapi.json
RUN pnpm run render

FROM source AS embedded
COPY --from=documentation /src/docs/dist frontend/build/docs

FROM embedded AS server
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /pidanchat .

FROM debian:bookworm-slim AS runtime
COPY --from=server /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=server /pidanchat /usr/local/bin/pidanchat
RUN mkdir /data && chown 10001:10001 /data
USER 10001:10001
VOLUME /data
EXPOSE 8090
ENTRYPOINT ["pidanchat"]
CMD ["serve","--http=0.0.0.0:8090","--dir=/data"]

FROM embedded AS demo-build
COPY deploy/public-demo/seed/main.go deploy/public-demo/seed/main.go
RUN CGO_ENABLED=0 go build -tags no_ui -trimpath -ldflags="-s -w" -o /demo . && \
    CGO_ENABLED=0 go build -tags no_ui -trimpath -ldflags="-s -w" -o /seed ./deploy/public-demo/seed

FROM debian:bookworm-slim AS demo
COPY --from=demo-build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=demo-build /demo /seed /usr/local/bin/
RUN mkdir /template /data && chown 10001:10001 /template /data
USER 10001:10001

FROM runtime AS production
