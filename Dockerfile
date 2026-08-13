# syntax=docker/dockerfile:1

# ---- Stage 1: フロントエンドビルド ----
FROM node:24-bookworm-slim AS frontend
WORKDIR /build/www

RUN npm install -g pnpm@11

COPY www/package.json www/pnpm-lock.yaml www/pnpm-workspace.yaml ./
COPY www/vite.config.js www/index.html ./
COPY www/src ./src

RUN pnpm install --frozen-lockfile \
    && pnpm run build

# ---- Stage 2: バックエンドビルド ----
FROM golang:1.26-bookworm AS backend
WORKDIR /build

# sync-analytics (cmd/sync-analytics) は duckdb-go (CGO) を使うため gcc が必要
RUN apt-get update && apt-get install -y --no-install-recommends gcc && rm -rf /var/lib/apt/lists/*

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# サーバー本体: 純Go (SQLiteドライバ) のため静的ビルド
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/ticket-server .
# 分析レプリカ同期ツール: CGO必須
RUN CGO_ENABLED=1 go build -trimpath -o /out/sync-analytics ./cmd/sync-analytics

# ---- Stage 3: 実行イメージ ----
FROM debian:bookworm-slim
WORKDIR /app

# コンテナ内の UID 1000 で動かす (ホストの ./data が UID 1000 所有である前提)
RUN useradd --create-home --uid 1000 app

COPY --from=backend /out/ticket-server /out/sync-analytics ./
COPY --from=frontend /build/www/dist ./www/dist

ENV VISHA_HOME=/app
ENV PORT=31204
ENV DB_PATH=data/ticket.db
ENV STATIC_DIR=www/dist
ENV MEILI_HOST=http://meilisearch:7700

EXPOSE 31204

USER app
CMD ["./ticket-server"]
