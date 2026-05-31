# Build the Go API + migrate binaries. Context is the repo root.
FROM golang:1.26-alpine AS build
WORKDIR /src
COPY server/go.mod server/go.sum ./
RUN go mod download
COPY server/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -o /out/server ./cmd/server && \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -o /out/migrate ./cmd/migrate

FROM alpine:3.20
RUN apk add --no-cache ca-certificates && adduser -D -u 10001 app
COPY --from=build /out/server /out/migrate /usr/local/bin/
USER app
EXPOSE 8088
# Apply migrations (embedded), then start the server.
CMD ["sh", "-c", "migrate && server"]
