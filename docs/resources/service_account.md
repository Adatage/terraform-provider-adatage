---
page_title: "adatage_service_account Resource - terraform-provider-adatage"
subcategory: ""
description: |-
  A service account of the project: an identity for programs, which sign in with a key (adatage_service_account_key).
---

# adatage_service_account (Resource)

A service account of the project: an identity for programs, which sign in with a key (adatage_service_account_key). Grant it roles with adatage_iam_binding.

## Example Usage

```terraform
resource "adatage_service_account" "ci" {
  display_name = "ci"
  description  = "Deploys from the pipeline"
}
```

## Schema

### Required

- `display_name` (String) The name of the service account.

### Optional

- `description` (String) What the resource is for.
- `disabled` (Boolean) A disabled service account cannot sign in; its keys stay.

### Read-Only

- `create_time` (String) When it was created.
- `etag` (String) Changes with every change of the resource.
- `id` (String) The id.
- `key_count` (Number) The number of keys.

## Import

```shell
terraform import adatage_service_account.example ID
```
