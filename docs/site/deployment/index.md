---
sidebar_position: 2
---

# Deployment

The connector is one container with a PostgreSQL database and a connection to the API of SSLMate. Prepare the database and one Secret, then deploy with Helm or with the Kubernetes Operator.

## Before you begin

You need:

- the platform in version 2.21.0 or later
- a namespace in Kubernetes; the examples use `ilm`
- a PostgreSQL server, version 12 or later, that the cluster can reach
- access from the cluster to `api.certspotter.com` on port 443, directly or [through a proxy](configuration.md#use-a-proxy)

The image and the chart are public, so you need no registry account.

## 1. Prepare the database

Create a user and a database, or use an existing one. The user must be allowed to create a schema:

```sql
CREATE USER ctlogs WITH PASSWORD '<DB_PASSWORD>';
CREATE DATABASE ctlogs OWNER ctlogs;
```

On its first start, the connector creates the schema `ctlogs` and its tables.

## 2. Create the Secret

The Secret holds the address and the credentials of the database:

```bash
kubectl -n ilm create secret generic ct-logs-discovery-provider-credentials \
  --from-literal=database_host=postgres.example.com \
  --from-literal=database_port=5432 \
  --from-literal=database_name=ctlogs \
  --from-literal=database_user=ctlogs \
  --from-literal=database_password='<DB_PASSWORD>'
```

The password must not contain spaces, quotation marks or backslashes.

The API key of SSLMate does not belong here. You store it in the platform, in the [integration guide](../integration-guide.md#1-store-the-api-key).

## 3. Deploy the connector

| | [Helm](helm.md) | [Kubernetes Operator](operator.md) |
|---|---|---|
| You write | A values file | A `Connector` resource |
| Registration in the platform | By hand, or automatic if you set it | By hand |
| Network access | You switch on a NetworkPolicy in the values | The operator creates a NetworkPolicy |
| Requires | Helm 3.8 or later | Kubernetes Operator 1.1.0 or later |

### As part of the platform chart

If you installed the platform with its Helm chart, you can deploy the connector with it. It then uses the database of the platform, and is registered and upgraded together with the platform:

1. [Create the Secret](#2-create-the-secret) as above, with the address and the credentials of the platform database.
2. Add this to the values of the platform:

   ```yaml
   ctLogsDiscoveryProvider:
     enabled: true
     existingSecret: ct-logs-discovery-provider-credentials
     networkPolicy:
       enabled: true
       ingress:
         - podSelector:
             matchLabels:
               app.kubernetes.io/name: platform-core
         - podSelector:
             matchLabels:
               app.kubernetes.io/component: test-connection
   ```

   The policy [restricts the network access](helm.md#2-restrict-network-access): it admits ILM Core and every pod in the namespace with the label `app.kubernetes.io/component: test-connection`, including the test pods of other connectors. It needs version 1.1.0 of the connector. Platform chart 2.21.0 installs an older version that ignores `networkPolicy`: with it, first create a NetworkPolicy of your own. It must admit ILM Core, the pod that `helm test` starts, which has the label `app.kubernetes.io/name: ct-logs-discovery-provider` there, and the job that registers the connectors, which calls the connector in this version, to port 8080. The label of the job is `batch.kubernetes.io/job-name: <PLATFORM_RELEASE>-register-connectors-job`, with the name of the Helm release of the platform.

3. Upgrade the platform.
4. In the platform, open **Connectors** and approve `CT-Logs-Discovery-Provider`.

Continue with the [integration guide](../integration-guide.md).

## Sizing

<!-- ilm:sizing -->

Neither method sets resource requests by default. To set them, use `image.resources` in the Helm values, or `spec.resources` in the `Connector` resource.
