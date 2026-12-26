---
page_title: "Provider: Adatage"
description: |-
  Manage Adatage Cloud: virtual machines, disks, networks and access.
---

# Adatage Provider

The Adatage provider manages resources of [Adatage Cloud](https://cloud.adatage.com): instances, instance templates, disks, images and snapshots, networks, subnets, firewall rules, routes, NAT gateways, public IPs, SSH keys, and access (roles, service accounts, keys and bindings). It works with Terraform and OpenTofu.

## Authentication

The provider signs in as a **service account**, the same way Google Cloud's do:

1. In the console, open *IAM & Access > Service Accounts*, create an account with the role it needs, then *Create key* and download the credentials file (JSON). The private key is shown once.
2. Give the file to the provider: `credentials_file`, `credentials` (the content) or the environment variables `ADATAGE_CREDENTIALS_FILE` / `ADATAGE_CREDENTIALS`.

The provider signs a short assertion with the key, trades it for an access token (valid for an hour, renewed on its own) and sends it with every call. The service account holds one role in one project, so it can only change that project; `project` defaults to the project in the credentials.

## Example Usage

```terraform
terraform {
  required_providers {
    adatage = {
      source = "adatage/adatage"
    }
  }
}

provider "adatage" {
  credentials_file = "adatage-credentials.json"
}

resource "adatage_network" "main" {
  name = "main"
}
```

Lists and objects are attributes, written with `=`: `ports = [{ from_port = 22, to_port = 22 }]`, `boot_disk = { image_id = ... }`.

## Schema

### Optional

- `access_token` (String, Sensitive) An access token, instead of credentials. Environment variable `ADATAGE_ACCESS_TOKEN`. Without both, the provider reads the token from the file named by `ADATAGE_ACCESS_TOKEN_FILE` for every request, as Cloud Shell sets it.
- `api_url` (String) The address of the API: a template with `{host}`, which is replaced by the service (`https://{host}.api.cloud.adatage.com` is the default), or one address for every service, such as a local gateway. Environment variable `ADATAGE_API_URL`.
- `credentials` (String, Sensitive) The credentials file of a service account (its JSON content, or the path of the file). Environment variable `ADATAGE_CREDENTIALS`.
- `credentials_file` (String) The path of the credentials file. Environment variable `ADATAGE_CREDENTIALS_FILE`.
- `project` (String) The id of the project to work in. Defaults to the project of the credentials; environment variable `ADATAGE_PROJECT`.

## Notes

- Creating instances, templates, disks, images, networks and the other resources waits until they are ready; deleting waits until they are gone.
- Attributes that only matter at creation (`boot_disk`, `template_id` and `password` of an instance) are not read back from the API: drift in them is not detected.
- A template is made from a stopped instance (`power_state = "stopped"`); an instance made from it (`template_id`) brings the shape, disks and network interfaces of the template, and what the instance sets itself wins.
- The credentials of a service account key (`adatage_service_account_key`) are shown by the platform once, when it makes the key; they are kept (sensitive) in the state.
- Kubernetes clusters, load balancers and managed databases are not resources of the provider yet: the platform has no public API for them.
- Ids are strings, as 64-bit numbers do not fit every tool.
