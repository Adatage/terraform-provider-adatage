---
page_title: "adatage_instance Resource - terraform-provider-adatage"
subcategory: ""
description: |-
  A virtual machine.
---

# adatage_instance (Resource)

A virtual machine. The boot disk, the network interfaces, the SSH keys and the template are used when the instance is created and cannot be changed afterwards (changing them replaces the instance); its name, labels, size, metadata, power state and further disks can change in place.

## Example Usage

```terraform
data "adatage_image" "debian" {
  family = "debian-13"
}

resource "adatage_instance" "web" {
  zone        = "eu-central-01a"
  name        = "web"
  series      = "general"
  vcpus       = 2
  memory_mib  = 4096
  ssh_key_ids = [adatage_ssh_key.admin.id]

  boot_disk          = { image_id = data.adatage_image.debian.id, size_gib = 20 }
  network_interfaces = [{ subnet_id = adatage_subnet.app.id }]
  attached_disks     = [{ disk_id = adatage_disk.data.id, device_name = "data" }]
}

# an instance made from a template: its shape, disks and interfaces come with it
resource "adatage_instance" "copy" {
  zone        = "eu-central-01a"
  name        = "web-copy"
  template_id = adatage_template.web.id
}
```

## Schema

### Required

- `name` (String) The name of the instance, unique in the project: lowercase letters, numbers and hyphens.
- `zone` (String) The zone, for example eu-central-01a. (changing it replaces the resource)

### Optional

- `attached_disks` (Attributes List) Further disks (adatage_disk) attached to the instance. They can be added and removed while the instance exists.
  - `disk_id` (String) The disk.
  - `device_name` (String) The name of the device in the guest: lowercase letters, numbers and hyphens.
  - `auto_delete` (Boolean) Whether the disk is deleted with the instance.
- `boot_disk` (Attributes) The boot disk, made when the instance is created: from an image or a snapshot, or an existing disk. Not used with template_id, which brings its own disks. (changing it replaces the resource; not read back from the API)
  - `image_id` (String) The image to make the disk from.
  - `snapshot_id` (String) The snapshot to make the disk from.
  - `disk_id` (String) An existing disk, of the same zone and not attached, to boot from.
  - `size_gib` (Number) The size of a new disk in GiB.
  - `auto_delete` (Boolean) Whether the disk is deleted with the instance (default true).
- `labels` (Map of String) Labels to find and group the resource by.
- `memory_mib` (Number) The memory in MiB.
- `metadata` (Map of String) Key and value pairs the guest reads from the metadata service.
- `network_interfaces` (Attributes List) The network interfaces. Required unless the instance is made from a template, which brings its own (see network_interface_ids and private_ipv4 for what the instance got). (changing it replaces the resource)
  - `subnet_id` (String) The subnet the interface is in.
  - `ip_address` (String) A private address of the subnet; the lowest free one when empty.
  - `public_ip_id` (String) A public address (adatage_public_ip) to attach to the interface.
- `password` (String) The password of the guest's administrator account, for images that take one. (changing it replaces the resource; sensitive; not read back from the API)
- `power_state` (String) running (the default) or stopped. Changing it starts or stops the instance.
- `series` (String) The machine series. Required unless the instance is made from a template. (changing it replaces the resource)
- `ssh_key_ids` (List of String) The SSH keys the guest authorizes (adatage_ssh_key). (changing it replaces the resource)
- `template_id` (String) A ready template (adatage_template) to make the instance from: its shape, disks and network interfaces. What the instance sets itself wins. (changing it replaces the resource; not read back from the API)
- `user_data` (String) The cloud-init user data the guest runs on its first boot. (changing it replaces the resource; sensitive)
- `vcpus` (Number) The number of vCPUs. An instance can only be resized while it is stopped, or made larger while it runs.

### Read-Only

- `boot_disk_id` (String) The id of the boot disk.
- `create_time` (String) When it was created.
- `etag` (String) Changes with every change of the resource.
- `id` (String) The id.
- `network_interface_ids` (List of String) The ids of the network interfaces, in the order of network_interfaces (use them as nic_id of adatage_public_ip or as the next hop of a route).
- `phase` (String) pending, provisioning, starting, running, stopping, stopped, deleting or failed.
- `private_ipv4` (String) The private IPv4 address of the first interface.
- `private_ipv6` (String) 
- `public_ipv4` (String) The public IPv4 address of the first interface, if it has one.
- `region` (String) 

## Import

```shell
terraform import adatage_instance.example ID
```
