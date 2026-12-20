---
page_title: "adatage_template Resource - terraform-provider-adatage"
subcategory: ""
description: |-
  A template made from an instance: its shape, its disks (copied as images the template owns) and its network interfaces.
---

# adatage_template (Resource)

A template made from an instance: its shape, its disks (copied as images the template owns) and its network interfaces. Make instances from it with template_id. Stop the instance first.

## Example Usage

```terraform
# stop the instance first: a template is made from a stopped instance
resource "adatage_instance" "golden" {
  zone               = "eu-central-01a"
  name               = "golden"
  series             = "general"
  vcpus              = 2
  memory_mib         = 4096
  power_state        = "stopped"
  boot_disk          = { image_id = data.adatage_image.debian.id }
  network_interfaces = [{ subnet_id = adatage_subnet.app.id }]
}

resource "adatage_template" "web" {
  name               = "web"
  source_instance_id = adatage_instance.golden.id
}
```

## Schema

### Required

- `name` (String) The name of the template, unique in the project: lowercase letters, numbers and hyphens.
- `source_instance_id` (String) The instance the template is made from. (changing it replaces the resource)

### Optional

- `description` (String) What the resource is for.
- `labels` (Map of String) Labels to find and group the resource by.

### Read-Only

- `create_time` (String) When it was created.
- `etag` (String) Changes with every change of the resource.
- `id` (String) The id.
- `memory_mib` (Number) 
- `region` (String) 
- `series` (String) The machine series of the instances made from it.
- `state` (String) pending, ready, deleting or failed.
- `vcpus` (Number) 

## Import

```shell
terraform import adatage_template.example ID
```
