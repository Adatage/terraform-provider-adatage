---
page_title: "adatage_iam_role Resource - terraform-provider-adatage"
subcategory: ""
description: |-
  A custom role of the project: a named set of permissions that bindings grant to members.
---

# adatage_iam_role (Resource)

A custom role of the project: a named set of permissions that bindings grant to members.

## Example Usage

```terraform
resource "adatage_iam_role" "reader" {
  slug        = "instance-reader"
  name        = "Instance reader"
  permissions = ["compute.instances.get", "compute.instances.list"]
}
```

## Schema

### Required

- `name` (String) The display name of the role.
- `permissions` (List of String) The permissions the role grants, such as compute.instances.get.
- `slug` (String) The identifier of the role: lowercase letters, numbers and hyphens. It cannot be changed. (changing it replaces the resource)

### Optional

- `description` (String) What the resource is for.

### Read-Only

- `create_time` (String) When it was created.
- `etag` (String) Changes with every change of the resource.
- `id` (String) The slug of the role.

## Import

```shell
terraform import adatage_iam_role.example ID
```
