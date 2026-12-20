---
page_title: "adatage_image Resource - terraform-provider-adatage"
subcategory: ""
description: |-
  A custom image of the project, imported from a web address.
---

# adatage_image (Resource)

A custom image of the project, imported from a web address. A worker downloads it, checks it and converts it, and the resource is ready when that is done. Public images are found with the adatage_image data source.

## Example Usage

```terraform
resource "adatage_image" "debian" {
  name       = "debian-13"
  family     = "debian"
  os_type    = "linux"
  source_url = "https://cloud.debian.org/images/cloud/trixie/latest/debian-13-genericcloud-amd64.qcow2"
}
```

## Schema

### Required

- `name` (String) The name of the image, unique in the project: lowercase letters, numbers and hyphens.
- `os_type` (String) linux, windows or other. (changing it replaces the resource)
- `source_url` (String) The https address of the image file: qcow2, raw or a compressed form of them. (changing it replaces the resource)

### Optional

- `architecture` (String) x86_64 (the default). (changing it replaces the resource)
- `checksum` (String) The checksum the downloaded file must have, such as sha256:... (changing it replaces the resource)
- `description` (String) What the resource is for.
- `family` (String) A family groups the versions of an image; the newest ready image of a family is what a family lookup finds.
- `labels` (Map of String) Labels to find and group the resource by.
- `min_disk_gib` (Number) The smallest disk the image fits on. (changing it replaces the resource)

### Read-Only

- `create_time` (String) When it was created.
- `etag` (String) Changes with every change of the resource.
- `id` (String) The id.
- `public` (Boolean) 
- `size_gib` (Number) 
- `state` (String) pending, ready, deleting or failed.

## Import

```shell
terraform import adatage_image.example ID
```
