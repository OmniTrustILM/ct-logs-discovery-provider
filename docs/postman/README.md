# Postman collection

Try the API of the connector by hand, without the platform: start a discovery for a domain and read the certificates it found. The connector asks the real SSLMate API, without an API key.

| File | Content |
|---|---|
| `ct-logs-discovery-provider.postman_collection.json` | The requests, in four folders |
| `ct-logs-discovery-provider.postman_environment.json` | The variables, with test values only |

## 1. Start the connector and a database

```sh
docker network create ctlogs
```

```sh
docker run -d --rm --name ctlogs-db --network ctlogs \
  -e POSTGRES_DB=ctlogs -e POSTGRES_USER=ctlogs -e POSTGRES_PASSWORD=local-test \
  postgres:18-alpine
```

```sh
docker run -d --name ctlogs-connector --network ctlogs --restart on-failure \
  -p 127.0.0.1:8080:8080 \
  -e DATABASE_HOST=ctlogs-db -e DATABASE_NAME=ctlogs \
  -e DATABASE_USER=ctlogs -e DATABASE_PASSWORD=local-test -e DATABASE_SSL_MODE=disable \
  hub.omnitrustregistry.com/ilm/ct-logs-discovery-provider:1.0.3
```

The connector listens on `http://localhost:8080` after a few seconds. Everything is lost when the containers stop. To try your own build, use the tag of your image.

## 2. Set the variables

Import both files into Postman and select the environment. The defaults work for the containers above.

| Variable | Purpose |
|---|---|
| `connectorUrl` | Address of the connector |
| `domain` | Domain to search for. SSLMate receives it |
| `discoveryName`, `discoveryUuid`, `attempts` | Set by the requests of folder 2 |

## 3. Run the requests

Run the folders in order:

1. **Connector:** interfaces, health and attribute definitions.
2. **Find certificates:** starts a discovery and reads its certificates.
3. **Errors:** requests that the connector refuses.
4. **Clean up:** deletes the discovery.

To run everything from the command line, use [newman](https://github.com/postmanlabs/newman):

```sh
npx newman run docs/postman/ct-logs-discovery-provider.postman_collection.json \
  -e docs/postman/ct-logs-discovery-provider.postman_environment.json
```

If SSLMate refuses a request, the connector tries it again with growing pauses, so a discovery can take several minutes. The run waits up to 15 minutes. If the discovery is still in progress then, the run stops and does not delete it.

If the discovery fails or stays in progress, SSLMate probably refused more requests without an API key. The log of the connector says so. Try again after an hour.

## 4. Stop the containers

```sh
docker rm -f ctlogs-connector ctlogs-db
```

```sh
docker network rm ctlogs
```
