---
sidebar_position: 4
---

# Operate the connector

## Read the log

This command shows the log of all replicas, with Helm and with the Kubernetes Operator:

```bash
kubectl -n ilm logs --selector app.kubernetes.io/name=ct-logs-discovery-provider --prefix --tail=-1
```

| Line in the log | Meaning |
|---|---|
| `Starting discovery of certificates` | The discovery starts |
| `Attempt <N> failed: <REASON>` | A request to SSLMate failed. After five attempts, the discovery fails |
| `Discovery completed` | The platform can collect the certificates |

> **Warning:** With the log level `DEBUG`, the log contains whole requests, including the API key of SSLMate. Use it only for a short time, and protect the log.

## Monitor the connector

`/v1/health` answers `ok` as long as the connector runs. It does not check the database or SSLMate, so monitor the database separately. The connector has no metrics.

## When SSLMate is unavailable

The connector repeats a failed request up to five times, with growing pauses. A request without an answer ends after one minute. If the last attempt fails too, the discovery ends as `Failed`, about 8 to 13 minutes after the first failure. Create it again later.

## Restart the connector

A discovery that runs when its pod stops does not continue. It stays in progress in the platform, which marks it as `Warning` after six hours and as `Failed` after twelve hours by default. Before a restart or an upgrade, wait until the running discoveries have finished. If one was interrupted, create it again.

## Run several replicas

Several replicas can share one database:

- Helm: `replicaCount: 2`
- Kubernetes Operator: `spec.replicas: 2`

The chart creates no autoscaler. A discovery stays on the replica that accepted it.

## Memory

A discovery keeps its certificates in memory until it ends. For a domain with very many certificates, raise the memory limit if you set one, or split the search with **After** and **Before**.

## Back up the database

The schema `ctlogs` holds the discoveries and copies of their certificates. Back it up together with the database of the platform, and before every upgrade, because you need a backup to go back to an older version of the connector.

If the schema is lost:

- Certificates that the platform has already imported stay in its inventory.
- Discoveries that are still running, and results that the platform has not imported yet, are lost. Create these discoveries again.

When you delete a discovery in the platform, the connector deletes its copy. The certificates of deleted discoveries are removed once a day, at midnight UTC.

## Upgrade

1. Wait until the running discoveries have finished, and back up the database.
2. Read the notes for your version below.
3. Install the new version:
   - With the Kubernetes Operator, change `spec.image.tag` and apply the resource.
   - With the platform chart, upgrade the platform. It brings its own version of the connector.
   - With Helm, use the name and the values of your installation. If `values.yaml` sets `image.tag` or `image.digest`, remove them first. Otherwise the old image keeps running:

     ```bash
     helm upgrade ct-logs-discovery-provider \
       oci://hub.omnitrustregistry.com/ilm-helm/ct-logs-discovery-provider \
       --version <VERSION> --namespace ilm --values values.yaml --wait
     ```

The connector updates its tables when it starts.

### Upgrade to 1.1.0

| Change | What to do |
|---|---|
| With the SSL mode `verify-ca` and no root certificate, the connector also checks the host name of the database | If the name does not match the certificate, [set the root certificate](deployment/configuration.md#encrypt-the-connection-to-the-database) |
| Helm chart: `replicaCount` takes effect. Before, `global.replicaCount` always replaced it | Check the value |
| Helm chart: the chart creates no autoscaler, so the `autoscaling` limits have no effect | If you run an autoscaler of your own, keep `autoscaling.enabled: true`: the chart then does not set the number of replicas, and `replicaCount` has no effect. Otherwise, remove the `autoscaling` block and set the number with `replicaCount` |
| Helm chart: `nodeSelector`, `tolerations` and `affinity` take effect. Before, the chart ignored them | Check the values |
