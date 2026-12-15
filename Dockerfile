# build image
FROM golang:1.27 AS builder
WORKDIR /app

# 依存関係を先にダウンロード（キャッシュを効かせるため）
COPY go.mod go.sum ./
RUN go mod download

# ソースコードを全部コピーしてビルド
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /server .

# run image
FROM gcr.io/distroless/static-debian12
COPY --from=builder /server /server
USER nonroot:nonroot

# distroless has no shell
ENTRYPOINT ["/server"]