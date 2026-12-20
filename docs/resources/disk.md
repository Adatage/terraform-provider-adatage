---
page_title: "adatage_disk Resource - terraform-provider-adatage"
subcategory: ""
description: |-
  A block disk in a zone.
---

# adatage_disk (Resource)

A block disk in a zone. Attach it to an instance with attached_disks of adatage_instance, or boot an instance from it with boot_disk.

## Example Usage

```terraform
resource "adatage_disk" "data" {
  zone     = "eu-central-01a"
  name     = "data"
  size_gib = 100
}
```

## Schema

### Required

- `name` (String) The name of the disk, unique in the project: lowercase letters, numbers and hyphens.
- `size_gib` (Number) The size in GiB. A disk can grow but never shrink.
- `zone` (String) The zone, for example eu-central-01a. (changing it replaces the resource)

### Optional

- `description` (String) What the resource is for.
- `labels` (Map of String) Labels to find and group the resource by.
- `source_image_id` (String) An image to fill the disk from; without one or a snapshot the disk is blank. (changing it replaces the resource)
- `source_snapshot_id` (String) A snapshot to fill the disk from. (changing it replaces the resource)

### Read-Only

- `attached_instance_id` (String) The instance the disk is attached to, if any.
- `create_time` (String) When it was created.
- `etag` (String) Changes with every change of the resource.
- `id` (String) The id.
- `state` (String) pending, ready, deleting or failed.

## Import

```shell
terraform import adatage_disk.example ID
```
