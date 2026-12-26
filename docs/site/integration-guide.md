---
sidebar_position: 3
---

# Integration guide

Find the certificates of a domain and add them to the inventory of the platform.

## Before you begin

You need:

- the connector, [deployed](deployment/index.md) and registered
- a public domain, such as `example.com`
- for regular use, an API key for the SSLMate search API, and a registered connector that provides the credential kind `ApiKey`, such as the [Common Credential Provider](https://docs.otilm.com/docs/certificate-key/connectors/available-connectors/common-credential-provider/overview)
- permission in the platform to create and view discoveries and to create certificates, and to create credentials if you use an API key

For a first test you can skip the API key and step 1. SSLMate then allows only a small number of requests per hour.

## 1. Store the API key

1. Create an API key in your [SSLMate account](https://sslmate.com/account/api_keys).
2. In the platform, create a [`Credential`](https://docs.otilm.com/docs/certificate-key/concept-design/core-components/credential). Select the connector that provides credentials and the kind `ApiKey`, and enter the API key.

## 2. Create the discovery

Create a [`Discovery`](https://docs.otilm.com/docs/certificate-key/quick-start/certificate-discovery/create-discovery) with this connector as the discovery provider and the kind `CTLogs-SSLMate`. Its name must be unique in the connector.

| Attribute | Required | Description |
|---|---|---|
| API Key | No | The credential from step 1 |
| Domain | Yes | A registered domain or a subdomain of it, such as `example.com` or `www.example.com`, but not `com` |
| Include Subdomains | No | Also finds certificates for all subdomains, at any depth. Off by default |
| Match Wildcards | No | Also finds wildcard certificates that cover the domain, such as `*.example.com` for `www.example.com`. Off by default |
| After | No | Only certificates logged at this time or later. By default, from 2013 |
| Before | No | Only certificates logged before this time, which must be at least 15 minutes in the past. By default, until 15 minutes ago |

For a first test, enter only the domain.

## 3. Check the result

The discovery first runs in the connector, and then the platform collects the certificates. Reload the discovery until its status is `Completed`, and open one of the certificates to see [its metadata](overview.md#data-of-a-certificate).

If the status is `Failed`, the metadata value **Failure Reason** of the discovery says why. See [Troubleshooting](troubleshooting.md#a-discovery-fails).

The same certificate can be found by several discoveries. The inventory has it once.

## 4. Repeat the search

To notice new certificates, [schedule the discovery](https://docs.otilm.com/docs/certificate-key/quick-start/certificate-discovery/create-discovery) instead of running it once. **After** and **Before** are fixed times, so leave **Before** empty in a scheduled discovery: with a fixed end, it never finds anything new.
