# syntax=docker/dockerfile:1
FROM node:26-bookworm AS builder
RUN npm install -g pnpm@12.23.0
WORKDIR /app

FROM builder AS production
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
RUN echo '@adonisplus:registry=https://plus.adonisjs.com/registry/' > .npmrc
RUN --mount=type=secret,id=npmrc,target=/root/.npmrc,required=true pnpm install --prod --frozen-lockfile

FROM production AS web-source
WORKDIR /app/frontend
COPY frontend/package.json frontend/pnpm-lock.yaml frontend/pnpm-workspace.yaml ./
RUN pnpm install --frozen-lockfile
COPY frontend/ ./

FROM web-source AS web-check
RUN pnpm run check && pnpm run lint

FROM web-source AS client
RUN pnpm run build

FROM nginx:alpine AS gateway
COPY deploy/nginx.conf /etc/nginx/conf.d/default.conf

FROM gateway AS web
COPY frontend/LICENSE frontend/NOTICE.md /usr/share/nginx/html/licenses/
COPY --from=production /app/node_modules/@adonisplus/persona/LICENSE.md /usr/share/nginx/html/licenses/persona.md
COPY --from=client /app/frontend/build/ /usr/share/nginx/html/

FROM builder AS api-source
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
RUN echo '@adonisplus:registry=https://plus.adonisjs.com/registry/' > .npmrc
RUN --mount=type=secret,id=npmrc,target=/root/.npmrc,required=true pnpm install --frozen-lockfile
COPY .prettierignore ace.js adonisrc.ts tsconfig.json eslint.config.js ./
COPY .adonisjs/ .adonisjs/
COPY app/ app/
COPY bin/ bin/
COPY config/ config/
COPY database/ database/
COPY providers/ providers/
COPY resources/ resources/
COPY start/ start/
COPY tests/ tests/

FROM api-source AS api-check
RUN pnpm run typecheck && pnpm run lint
RUN --network=none mkdir -p tmp && \
    NODE_ENV=test HOST=127.0.0.1 PORT=3333 LOG_LEVEL=error \
    APP_KEY="$(openssl rand -hex 32)" APP_URL=http://localhost:3333 FRONTEND_URL=http://localhost:5173 \
    SESSION_DRIVER=memory DB_DATABASE=test.sqlite3 LIMITER_STORE=memory \
    MAIL_MAILER=smtp MAIL_FROM_NAME=CI MAIL_FROM_ADDRESS=ci@example.com \
    SMTP_HOST=localhost SMTP_PORT=1025 SMTP_USERNAME=test SMTP_PASSWORD=test node ace test

FROM api-source AS server
RUN pnpm run build

FROM node:26-bookworm-slim AS api
COPY LICENSE /usr/share/doc/pidanchat/LICENSE
WORKDIR /app
COPY --from=production /app/node_modules ./node_modules
COPY --from=server /app/build/ ./
RUN mkdir -p tmp && chown node:node tmp
USER node
CMD ["sh", "-c", "node ace migration:run --force && exec node bin/server.js"]
