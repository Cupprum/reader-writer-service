# Reader Writer service

Set of services:
* Reader reads source file line by line and forwards it to Redis
* Writer fetches the lines from Redis and appends it to a output file 

## Docker compose

* Spin up services: `docker compose up -d`
* Take down services: `docker compose down`

Note: sometimes it is required to pass the `--build` flat to docker compose, to rebuild containers.

## Notes:
* Choose a queue: i could have chosen between Redis and RabbitMQ.
* Mocking library for working with redis: `github.com/go-redis/redismock/v9` i am not very happy to use this, but what can we do
* Telemetry or Kubernetes?