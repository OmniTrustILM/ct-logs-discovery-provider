---
sidebar_position: 1
---

# CT Logs Discovery Provider

The CT Logs Discovery Provider finds the certificates that public certificate authorities issued for your domains, and imports them into the certificate inventory of the platform. It also finds certificates that nobody told you about, for example from another department or an unknown issuer.

## How it works

Certificate authorities publish the certificates they issue in public Certificate Transparency (CT) logs. [SSLMate](https://sslmate.com/ct_search_api/) collects these logs and offers a search API. When you start a discovery, the connector asks this API for the certificates of a domain, and the platform adds them to its inventory.

| Term | Meaning |
|---|---|
| CT log | A public, append-only list of issued certificates |
| [`Discovery`](https://docs.otilm.com/docs/certificate-key/concept-design/modules/discovery) | One search in the platform, for one domain |
| [`Credential`](https://docs.otilm.com/docs/certificate-key/concept-design/core-components/credential) | The object in the platform that holds the API key of SSLMate |

## What you can do

- Search for one domain, with or without its subdomains.
- Include the wildcard certificates that cover the domain.
- Limit the search to the time when the certificates were logged.
- Search without an SSLMate account, for a first test, or with an API key for regular use.

## Data of a certificate

The platform stores these values as metadata of each certificate, if SSLMate knows them:

| Value | Content |
|---|---|
| Friendly Name | The organization that issued the certificate |
| Problem Reporting | How to ask the issuer to revoke the certificate |

## What it does not do

- **It does not find expired certificates.** SSLMate returns only certificates that are still valid.
- **It does not find private certificates.** Certificates from your own certificate authority are not in public CT logs.
- **It does not know where a certificate is used.** A CT log shows that a certificate was issued, not where it is installed.
- **It does not import private keys.**

The connector sends the domains that you search for to SSLMate.

## Interface

The connector implements version 1 of the [Discovery Provider](https://docs.otilm.com/docs/certificate-key/connectors/provider-interfaces/discovery-provider) interface with the kind `CTLogs-SSLMate`.

## Where to start

1. [Prepare the database and the Secret](deployment/index.md), and deploy the connector.
2. [Run a first discovery](integration-guide.md).
