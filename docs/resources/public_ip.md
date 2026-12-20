---
page_title: "adatage_public_ip Resource - terraform-provider-adatage"
subcategory: ""
description: |-
  A public IPv4 address of a region.
---

# adatage_public_ip (Resource)

A public IPv4 address of a region. Set nic_id to attach it to a network interface of an instance: the address is translated 1:1 to the private address of the interface.

## Example Usage

```terraform
resource "adatage_public_ip" "web" {
  region = "eu-central-01"
  name   = "web"

  # translated 1:1 to the private address of an interface of an instance
  nic_id = adatage_instance.web.network_interface_ids[0]
}
```

## Schema

### Required

- `name` (String) The name of the address, unique in the project: lowercase letters, numbers and hyphens.
- `region` (String) The region, for example eu-central-01. (changing it replaces the resource)

### Optional

- `description` (String) What the resource is for.
- `labels` (Map of String) Labels to find and group the resource by.
- `nic_id` (String) The network interface the address is attached to. Changing it moves the address. (not read back from the API)
- `private_ipv4_address` (String) Which private address of the interface it is translated to, when the interface has more than one. (not read back from the API)

### Read-Only

- `address` (String) The public address.
- `attached_nic_id` (String) The network interface the address is attached to.
- `create_time` (String) When it was created.
- `etag` (String) Changes with every change of the resource.
- `id` (String) The id.
- `private_address` (String) The private address it is translated to.
- `state` (String) unassociated, pending or active.

## Import

```shell
terraform import adatage_public_ip.example ID
```
