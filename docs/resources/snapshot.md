---
page_title: "adatage_snapshot Resource - terraform-provider-adatage"
subcategory: ""
description: |-
  A snapshot of a disk.
---

# adatage_snapshot (Resource)

A snapshot of a disk. New disks and boot disks can be made from it.

## Example Usage

```terraform
resource "adatage_snapshot" "before_upgrade" {
  name           = "before-upgrade"
  source_disk_id = adatage_disk.data.id
}
```

## Schema

### Required

- `name` (String) The name of the snapshot, unique in the project: lowercase letters, numbers and hyphens.
- `source_disk_id` (String) The disk to take the snapshot of. (changing it replaces the resource)

### Optional

- `description` (String) What the resource is for.
- `labels` (Map of String) Labels to find and group the resource by.

### Read-Only

- `create_time` (String) When it was created.
- `etag` (String) Changes with every change of the resource.
- `id` (String) The id.
- `size_gib` (Number) 
- `state` (String) pending, ready, deleting or failed.
- `zone` (String) 

## Import

```shell
terraform import adatage_snapshot.example ID
```
