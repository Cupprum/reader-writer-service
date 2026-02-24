# Reader service

Service reading file stored under `SOURCE_FILE_PATH` and storing it to Redis by lines.

## Configuration - Required env vars:
```
SOURCE_FILE_PATH='./data/input.txt'

REDIS_ADDR='localhost:6379'
REDIS_QUEUE_NAME='messages'
```

## Run:
```
set -a
source ../.env
set +a

go run cmd/reader.go`
```

## Test:
```
go test
```

## Build and run container:
```
docker build -t reader .
docker run --env-file ../.env reader
```