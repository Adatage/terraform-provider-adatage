---
page_title: "adatage_service_account_key Resource - terraform-provider-adatage"
subcategory: ""
description: |-
  A key of a service account.
---

# adatage_service_account_key (Resource)

A key of a service account. The platform makes the key pair and gives the credentials once; they are kept (sensitive) in the state. A key cannot be changed: a new key replaces it.

## Example Usage

```terraform
resource "adatage_service_account_key" "ci" {
  service_account_id = adatage_service_account.ci.id
}

# the credentials file for the provider or a program
output "ci_credentials" {
  value     = adatage_service_account_key.ci.credentials
  sensitive = true
}
```

## Schema

### Required

- `service_account_id` (String) The service account the key signs in as. (changing it replaces the resource)

### Optional

- `display_name` (String) A name for the key. (changing it replaces the resource)

### Read-Only

- `create_time` (String) When it was created.
- `credentials` (String) The credentials file, as JSON, for the provider or a program. The platform shows it once, when it makes the key; it is kept in the state. (sensitive; not read back from the API)
- `id` (String) service_account_id/key_id.
- `key_id` (String) The id of the key.
- `public_key_fingerprint` (String) 

## Import

```shell
terraform import adatage_service_account_key.example zones/ZONE/disks/DISK
```
