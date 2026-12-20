---
page_title: "adatage_network Resource - terraform-provider-adatage"
subcategory: ""
description: |-
  A virtual private cloud (VPC) network.
---

# adatage_network (Resource)

A virtual private cloud (VPC) network. Subnets carve it up, and its firewall rules and routes apply to every subnet in it.

## Example Usage

```terraform
resource "adatage_network" "main" {
  name   = "main"
  labels = { env = "prod" }
}
```

## Schema

### Required

- `name` (String) The name of the network, unique in the project: lowercase letters, numbers and hyphens.

### Optional

- `description` (String) What the resource is for.
- `labels` (Map of String) Labels to find and group the resource by.

### Read-Only

- `create_time` (String) When it was created.
- `etag` (String) Changes with every change of the resource.
- `id` (String) The id.
- `ipv6_ula_prefix` (String) The internal IPv6 range of the network, chosen by the platform.
- `mtu` (Number) The MTU of the network.
- `state` (String) pending, active, deleting or failed.

## Import

```shell
terraform import adatage_network.example ID
```
