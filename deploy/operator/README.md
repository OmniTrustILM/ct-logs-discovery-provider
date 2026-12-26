# Deploying ct-logs-discovery-provider with the ILM operator

`ct-logs-discovery-provider.connector.yaml` is a `Connector` resource for a cluster where the ILM operator runs. From it the operator renders a Deployment, a Service, a ServiceAccount and a NetworkPolicy. Use it instead of the Helm chart in [`deploy/charts/ct-logs-discovery-provider`](../charts/ct-logs-discovery-provider), not together with it.

## Prerequisites

- The ILM operator 1.1.0 or later and its `Connector` CRD.
- A PostgreSQL database, and a user that may create a schema in it.
- Access from the cluster to `api.certspotter.com` on port 443, directly or through a proxy.
- The Secret `ct-logs-discovery-provider-credentials` in the namespace of the connector, with the keys `database_host`, `database_port`, `database_name`, `database_user` and `database_password`. [Prepare the deployment](../../docs/site/deployment/index.md#2-create-the-secret) shows how to create it.

## Apply the manifest

1. Replace the placeholders:

   | Placeholder | Value |
   |---|---|
   | `<NAMESPACE>` | Namespace of the connector, for example `ilm` |
   | `<IMAGE_TAG>` | Released version of the connector |

   For a database without encryption, set `DATABASE_SSL_MODE` to `disable`.

2. Apply it, and wait until the phase is `Running`:

   ```bash
   kubectl apply -f ct-logs-discovery-provider.connector.yaml
   kubectl -n <NAMESPACE> get connector ct-logs-discovery-provider
   ```

3. Register the connector in the platform by hand, as version v1, with the URL `http://ct-logs-discovery-provider.<NAMESPACE>.svc.cluster.local:8080`. The operator registers v2 connectors only.

[Deploy with the Kubernetes Operator](../../docs/site/deployment/operator.md) describes the next steps, the NetworkPolicy, and what remains when the resource is deleted.
