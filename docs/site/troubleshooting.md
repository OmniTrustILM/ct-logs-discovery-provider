---
sidebar_position: 5
---

# Troubleshooting

Start with the [log of the connector](operations.md#read-the-log).

## The connector does not start

| Symptom | Cause | Solution |
|---|---|---|
| The pod is in `CreateContainerConfigError`. With the Kubernetes Operator, there can also be no pod, and the `Connector` is `Failed` | The Secret or one of its five keys is missing | [Create the Secret](deployment/index.md#2-create-the-secret) in the namespace of the connector |
| `Database connection failed` with `connection refused`, a timeout or an unknown host | The connector does not reach the database | Check `database_host` and `database_port` in the Secret |
| `Database connection failed` with `password authentication failed` | The user or the password is wrong | Correct the Secret and restart the pod |
| `Database connection failed` with `server refused TLS connection` | The server has no encryption, but the SSL mode requires it | Turn on encryption on the server, or [change the SSL mode](deployment/configuration.md#encrypt-the-connection-to-the-database) |
| `Database connection failed` with a message about a certificate | The certificate of the server is from an unknown CA, or for another host name | [Set the root certificate](deployment/configuration.md#encrypt-the-connection-to-the-database) and check the host name |
| `Database migration failed` with `permission denied` | The database user may not create the schema | Make it the owner of the database, or grant it `CREATE` on the database |

## The platform does not reach the connector

| Symptom | Cause | Solution |
|---|---|---|
| The connector is offline in the platform | The URL is wrong, or a NetworkPolicy blocks ILM Core | Check the URL, and admit the pods of ILM Core |
| The registration fails | The connector was added as v2 | Add it as v1 |

## A discovery fails

Read the metadata value **Failure Reason** of the discovery.

| Reason | Cause | Solution |
|---|---|---|
| It mentions the rate limit | SSLMate received too many requests | Wait, or use an API key with a higher limit |
| It mentions the API key | The API key is wrong, disabled or has no access to the search API | Check the key in your SSLMate account, and correct the credential |
| It mentions the domain | SSLMate does not accept the domain | Use a registered domain or a subdomain of it, without `https://` and without `*` |
| `dial tcp`, `no such host` or `Client.Timeout exceeded` | The connector does not reach SSLMate | Allow HTTPS to `api.certspotter.com`, or [set a proxy](deployment/configuration.md#use-a-proxy) |
| `certificate signed by unknown authority` | A proxy replaces the certificate of SSLMate | [Trust the CA](deployment/configuration.md#trust-a-private-ca) of the proxy |
| `SSLMate request answered with <STATUS>` | SSLMate or a proxy answered with an error and no message | Check the proxy, and try again later |

## A discovery does not start or does not end

| Symptom | Cause | Solution |
|---|---|---|
| The message says that the discovery cannot be created | The connector already has a discovery with this name | Choose another name |
| It stays in progress for hours | The connector was restarted during the discovery | Create the discovery again. See [Restart the connector](operations.md#restart-the-connector) |

## Certificates are missing

| Symptom | Cause | Solution |
|---|---|---|
| Certificates of subdomains are missing | The search covers only the domain itself | Turn on **Include Subdomains** |
| A wildcard certificate is missing | The search covers only exact names | Turn on **Match Wildcards** |
| A new certificate is missing | The search ends 15 minutes ago, and a log can be delayed | Run the discovery again later |
| An old certificate is missing | It has expired, or **After** excludes it | SSLMate returns only certificates that are still valid. Check **After** |
| A certificate of your own CA is missing | Private certificates are not in public CT logs | Use a discovery connector that scans your network, such as the [Network Discovery Provider](https://docs.otilm.com/docs/certificate-key/connectors/available-connectors/network-discovery-provider/overview) |
