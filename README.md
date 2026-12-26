# CT Logs Discovery Provider

CT Log discovery provider is the implementation of the following `Function Groups` and `Kinds`:

| Function Group       | Kind             |
|----------------------|------------------|
| `Discovery Provider` | `CTLogs-SSLMate` |

CT Logs discovery provider allows you to perform the following operations:

`Discovery Provider`
- Discover certificates

## Database requirements

CT Logs discovery provider requires the PostgreSQL database version 12+.

## Docker container

CT Logs discovery provider is provided as a Docker container. Use the `hub.omnitrustregistry.com/ilm/ct-logs-discovery-provider:tagname` to pull the required image from the repository. The [configuration reference](docs/site/deployment/configuration.md) lists its environment variables.

## Documentation and deployment

| Path | Contents |
|---|---|
| [`docs/site`](docs/site/overview.md) | User documentation: overview, deployment, integration guide, operation and troubleshooting |
| [`docs/postman`](docs/postman/README.md) | Postman collection to try the API of a locally running connector |
| [`deploy/charts/ct-logs-discovery-provider`](deploy/charts/ct-logs-discovery-provider/README.md) | Helm chart |
| [`deploy/operator`](deploy/operator/README.md) | `Connector` resource for the ILM operator |
| [`connector.yaml`](connector.yaml) | Connector descriptor |
