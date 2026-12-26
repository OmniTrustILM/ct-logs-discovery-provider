---
sidebar_position: 2
sidebar_label: Kubernetes Operator
---

# Deploy with the Kubernetes Operator

The Kubernetes Operator deploys the connector from one resource. First [prepare the database and the Secret](index.md).

## 1. Create the `Connector` resource

Save this as `ct-logs-discovery-provider.yaml`:

```yaml
apiVersion: otilm.com/v1alpha1
kind: Connector
metadata:
  name: ct-logs-discovery-provider
  namespace: ilm
spec:
  replicas: 1
  image:
    repository: hub.omnitrustregistry.com/ilm/ct-logs-discovery-provider
    tag: "<VERSION>"
  service:
    port: 8080
  securityContext:
    runAsNonRoot: true
    readOnlyRootFilesystem: true
  env:
    - name: DATABASE_SSL_MODE
      value: "require"
  secretRefs:
    - name: ct-logs-discovery-provider-credentials
      type: env
      keys:
        - secretKey: database_host
          envVar: DATABASE_HOST
        - secretKey: database_port
          envVar: DATABASE_PORT
        - secretKey: database_name
          envVar: DATABASE_NAME
        - secretKey: database_user
          envVar: DATABASE_USER
        - secretKey: database_password
          envVar: DATABASE_PASSWORD
  probes:
    liveness:
      path: /v1/health
    readiness:
      path: /v1/health
    startup:
      path: /v1/health
      failureThreshold: 45
  healthCheck:
    path: /v1/health
```

Adjust these values:

| Value | What to set |
|---|---|
| `namespace` | The namespace of the platform. See [Network access](#network-access) for another one |
| `<VERSION>` | A [released version](https://github.com/OmniTrustILM/ct-logs-discovery-provider/releases) of the connector |
| `DATABASE_SSL_MODE` | `disable` for a database without encryption. See [Encrypt the connection to the database](configuration.md#encrypt-the-connection-to-the-database) for others |

If the cluster reaches the internet only through a proxy, also [set the proxy](configuration.md#use-a-proxy). Then apply the resource:

```bash
kubectl apply -f ct-logs-discovery-provider.yaml
```

## 2. Check the deployment

```bash
kubectl -n ilm get connector ct-logs-discovery-provider
```

Wait until `PHASE` is `Running` and `HEALTHY` is `True`. If the pod does not start, see [Troubleshooting](../troubleshooting.md).

## 3. Register the connector

The operator registers only connectors with interfaces of version 2, and this connector has version 1. Register it by hand:

1. In the platform, open **Connectors** and create a connector.
2. Enter the URL `http://ct-logs-discovery-provider.ilm.svc.cluster.local:8080`, keep the authentication type `None`, and click **Connect**.
3. Select the tab **v1**. The connector has no interfaces of version 2.
4. Enter a name, for example `CT-Logs-Discovery-Provider`, and create the connector.

Do not add `registration` to the resource: the registration would fail.

Continue with the [integration guide](../integration-guide.md).

## Network access

The connector does not authenticate its callers, so anyone who reaches it can start discoveries and read their results. The operator creates a NetworkPolicy that admits all pods in the namespace of the connector, and the operator itself. If the platform runs in another namespace, add a NetworkPolicy that admits the pods of ILM Core to port 8080.

If other workloads share the namespace, first apply your own NetworkPolicy, under another name than the connector. It must admit ILM Core and the operator. Then set `spec.networkPolicy.enabled` to `false`.

## Change or remove the connector

Change the resource and apply it again. The [configuration reference](configuration.md) lists the settings, and [The Connector CR](https://docs.otilm.com/docs/certificate-key/installation-guide/deployment/deployment-operator/custom-resources/connector) describes all fields. The operator restarts the pod when the Secret changes.

When you delete the resource, the database, the Secret and the registration in the platform remain. Remove the registration in the platform by hand.
