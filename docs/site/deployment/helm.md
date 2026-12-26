---
sidebar_position: 1
sidebar_label: Helm
---

# Deploy with Helm

First [prepare the database and the Secret](index.md).

## 1. Write the values

Save this as `values.yaml`:

```yaml
existingSecret: ct-logs-discovery-provider-credentials
database:
  sslMode: require    # disable for a database without encryption
```

The chart uses `disable` if you do not set `database.sslMode`. To also check the certificate of the database, see [Encrypt the connection to the database](configuration.md#encrypt-the-connection-to-the-database). If the cluster reaches the internet only through a proxy, [set it](configuration.md#use-a-proxy) here too.

## 2. Restrict network access

The connector does not authenticate its callers, so anyone who reaches it can start discoveries and read their results. The chart creates no NetworkPolicy. Admit only ILM Core before you install it. The network plugin of the cluster must enforce NetworkPolicies. This example fits a platform that its Helm chart installed in the same namespace:

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: ct-logs-discovery-provider
  namespace: ilm
spec:
  podSelector:
    matchLabels:
      app.kubernetes.io/name: ct-logs-discovery-provider
  policyTypes: [Ingress]
  ingress:
    - from:
        - podSelector:
            matchLabels:
              app.kubernetes.io/name: platform-core
      ports:
        - port: 8080
```

Check the labels of your Core pods:

```bash
kubectl -n ilm get pods --show-labels
```

Then save the policy as `networkpolicy.yaml` and apply it:

```bash
kubectl apply -f networkpolicy.yaml
```

## 3. Install the chart

Replace `<VERSION>` with a [released version](https://github.com/OmniTrustILM/ct-logs-discovery-provider/releases) of the connector, 1.1.0 or later:

```bash
helm install ct-logs-discovery-provider \
  oci://hub.omnitrustregistry.com/ilm-helm/ct-logs-discovery-provider \
  --version <VERSION> --namespace ilm --values values.yaml --wait
```

If the pod does not start, see [Troubleshooting](../troubleshooting.md).

## 4. Register the connector

1. In the platform, open **Connectors** and create a connector.
2. Enter the URL `http://ct-logs-discovery-provider-service.ilm.svc.cluster.local:8080`, keep the authentication type `None`, and click **Connect**.
3. Select the tab **v1**. The connector has no interfaces of version 2.
4. Enter a name, for example `CT-Logs-Discovery-Provider`, and create the connector.

Continue with the [integration guide](../integration-guide.md).

## Change other values

The [configuration reference](configuration.md) lists the settings of the connector. All values of the chart, with their descriptions:

```bash
helm show values oci://hub.omnitrustregistry.com/ilm-helm/ct-logs-discovery-provider --version <VERSION>
```

Apply a change with `helm upgrade` and the same options as in step 3. After you change the Secret, restart the pod yourself:

```bash
kubectl -n ilm rollout restart deployment ct-logs-discovery-provider-deployment
```

## Remove the connector

```bash
helm uninstall ct-logs-discovery-provider --namespace ilm
```

The database, your Secret, the NetworkPolicy and the registration in the platform remain. Remove the registration in the platform by hand.
