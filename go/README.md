# Link-Share Go copy

This is a parallel Go implementation. The Python source files remain unchanged.

## Run
From this directory:
    go mod tidy
    go test ./...
    go run ./cmd/linkshare

Required environment: BOT_TOKEN, URI, and OWNER_ID or OWNER_IDS. Optional: DB_NAME (link_share), PORT (10000), RENDER_EXTERNAL_URL, WEBHOOK_SECRET.

Do not switch production traffic until all behavior in PORT_STATUS.md has been implemented and regression-tested.
