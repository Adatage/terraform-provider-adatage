---
page_title: "adatage_iam_binding Resource - terraform-provider-adatage"
subcategory: ""
description: |-
  Grants a role to a user or a service account on the project.
---

# adatage_iam_binding (Resource)

Grants a role to a user or a service account on the project.

## Example Usage

```terraform
resource "adatage_iam_binding" "ci" {
  member_type = "service_account"
  member_id   = adatage_service_account.ci.id
  role        = adatage_iam_role.reader.slug
}
```

## Schema

### Required

- `member_id` (String) The id of the user or of the service account. (changing it replaces the resource)
- `member_type` (String) user or service_account. (changing it replaces the resource)
- `role` (String) The role granted: the slug of a built-in or custom role, such as viewer. (changing it replaces the resource)

### Read-Only

- `create_time` (String) When it was created.
- `id` (String) member_type/member_id/role.

## Import

```shell
terraform import adatage_iam_binding.example zones/ZONE/disks/DISK
```
