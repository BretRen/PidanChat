FROM node:26-bookworm AS web
WORKDIR /src/frontend
RUN npm install -g pnpm@12.23.0
COPY frontend/ ./
RUN pnpm install --frozen-lockfile && pnpm run build

FROM golang:1.27-bookworm AS server
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY main.go ./
COPY internal/ internal/
COPY migrations/ migrations/
COPY --from=web /src/frontend/build frontend/build
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /pidanchat .

FROM debian:bookworm-slim
COPY --from=server /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=server /pidanchat /usr/local/bin/pidanchat
RUN mkdir /data && chown 10001:10001 /data
USER 10001:10001
VOLUME /data
EXPOSE 8090
ENTRYPOINT ["pidanchat"]
CMD ["serve","--http=0.0.0.0:8090","--dir=/data"]
