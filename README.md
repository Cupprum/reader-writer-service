# Reader Writer service

Set of services:
* Reader reads source file line by line and forwards it to Redis
* Writer fetches the lines from Redis and appends it to a output file 

## Docker compose

* Spin up services: `docker compose up -d`
* Take down services: `docker compose down` 

## Notes:
* Choose a queue: i could have chosen between Redis and RabbitMQ.
* Mocking library for working with redis: `github.com/go-redis/redismock/v9` i am not very happy to use this, but what can we do
* Telemetry or Kubernetes?