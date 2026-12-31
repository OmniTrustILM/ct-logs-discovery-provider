---
sidebar_position: 3
---

# Configuration reference

The connector reads its settings from environment variables when it starts.

| Method | Where to set a variable |
|---|---|
| Helm | The chart value in the table |
| Kubernetes Operator | `spec.env` of the `Connector` resource, or `spec.secretRefs` for a value from the Secret |

<!-- ilm:parameters -->

| Variable | Default | Helm chart value | Description |
|---|---|---|---|
| `DATABASE_HOST` | `localhost` | `existingSecret`, key `database_host` | Host name of the PostgreSQL database |
| `DATABASE_PORT` | `5432` | `existingSecret`, key `database_port` | Port of the database |
| `DATABASE_NAME` | none, required | `existingSecret`, key `database_name` | Name of the database |
| `DATABASE_USER` | none, required | `existingSecret`, key `database_user` | User of the database |
| `DATABASE_PASSWORD` | none, required | `existingSecret`, key `database_password` | Password of the database user |
| `DATABASE_SSL_MODE` | `require`, with Helm `disable` | `database.sslMode` | See [Encrypt the connection to the database](#encrypt-the-connection-to-the-database) |
| `DATABASE_PROPS` | empty | `additionalEnv.variables` | Further options of the database connection, separated by spaces |
| `DATABASE_SCHEMA` | `ctlogs` | `database.schema` | Schema of the connector in the database |
| `LOG_LEVEL` | `INFO` | `logging.level` | `DEBUG`, `INFO`, `WARN`, `ERROR`, `PANIC` or `FATAL`. `DEBUG` writes [the API key](../operations.md#read-the-log) to the log |
| `HTTPS_PROXY` | empty | `httpsProxy` | See [Use a proxy](#use-a-proxy) |
| `NO_PROXY` | empty | `noProxy` | Hosts that the connector reaches without the proxy, separated by commas |
| `SSLMATE_BASE_URL` | `https://api.certspotter.com` | `additionalEnv.variables` | URL of the SSLMate API |
| `SERVER_PORT` | `8080` | `service.port` | Port the connector listens on |

<!-- /ilm:parameters -->

## Set a variable that has no chart value

Add it to `additionalEnv.variables`:

```yaml
additionalEnv:
  variables:
    - name: DATABASE_PROPS
      value: "connect_timeout=10"
```

With the Kubernetes Operator, add it to `spec.env`.

## Encrypt the connection to the database

| `DATABASE_SSL_MODE` | Encrypted | Checks the certificate of the server |
|---|---|---|
| `disable` | No | No |
| `allow`, `prefer` | Only if the server requires or offers it | No |
| `require` | Yes | No |
| `verify-ca` | Yes | Its CA. Without a root certificate also the host name |
| `verify-full` | Yes | Its CA and the host name |

Use `verify-full` in production. If the certificate is from a private CA, [trust this CA](#trust-a-private-ca).

With `verify-ca` and a host name that is not in the certificate, name the file with the CA as the root certificate: `DATABASE_PROPS=sslrootcert=<PATH>`. With Helm and `trusted`, the path is `/etc/ssl/certs/ca.crt`. With the Kubernetes Operator and the example below, it is `/trusted/ca.crt`.

## Trust a private CA

The connector trusts the public CAs. Add your own for a database with a private certificate, or for a proxy that replaces certificates.

With Helm, add the certificate to the values:

```yaml
trusted:
  certificates: |
    -----BEGIN CERTIFICATE-----
    ...
    -----END CERTIFICATE-----
```

If the certificate is already in a Secret of your own in the namespace, name the Secret instead. It cannot be the Secret `trusted-certificates-ct-logs-discovery-provider`, which belongs to the chart. After you change your Secret, restart the pod yourself:

```yaml
trusted:
  existingSecret:
    name: database-ca
    key: ca.crt
```

With the Kubernetes Operator, store it in the cluster:

```bash
kubectl -n ilm create configmap ct-logs-discovery-provider-ca --from-file=ca.crt
```

And add this to `spec` of the `Connector` resource. Add the variable to the `env` list that is already there:

```yaml
configMapRefs:
  - name: ct-logs-discovery-provider-ca
    type: volume
    mountPath: /trusted
env:
  - name: SSL_CERT_DIR
    value: "/etc/ssl/certs:/trusted"
```

## Use a proxy

The connector reaches SSLMate through the proxy in `HTTPS_PROXY`. With Helm:

```yaml
httpsProxy: http://proxy.example.com:3128
```

With the Kubernetes Operator:

```yaml
env:
  - name: HTTPS_PROXY
    value: "http://proxy.example.com:3128"
```

The connection to the database does not use the proxy.

## Credentials in the chart values

Without `existingSecret`, the chart creates the Secret `ct-logs-discovery-provider-secret` from the `database.*` values, and connects through PgBouncer, the connection pool of the platform, unless `global.database.pgBouncer.enabled` is `false`. Helm keeps these values in its release history, so prefer your own Secret. Your Secret must have another name than this one. When you change these values and upgrade, the pod restarts.
