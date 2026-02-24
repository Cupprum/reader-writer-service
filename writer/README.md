# Writer service

Service pooling messages from Redis and appending them to a file stored under `OUTPUT_FILE_PATH`.

## Configuration - Required env vars:
```
OUTPUT_FILE_PATH='./data/output.txt'

REDIS_ADDR='localhost:6379'
REDIS_QUEUE_NAME='messages'
```

## Run:
```
set -a
source ../.env
set +a

go run cmd/writer.go
```

## Test:
```
go test
```

## Build and run container:
```
docker build -t writer .
docker run --env-file ../.env writer
```