---
page_title: "adatage_image Data Source - terraform-provider-adatage"
subcategory: ""
description: |-
  Finds a ready image by name, or the newest ready image of a family.
---

# adatage_image (Data Source)

Finds a ready image by name, or the newest ready image of a family. Public images of the platform are included.

## Example Usage

```terraform
data "adatage_image" "debian" {
  family = "debian-13"
}
```

## Schema

### Optional

- `family` (String) The family; the newest ready image of it is found.
- `name` (String) The name of the image.

### Read-Only

- `architecture` (String) 
- `id` (String) 
- `min_disk_gib` (Number) 
- `os_type` (String) 
- `public` (Boolean) 

