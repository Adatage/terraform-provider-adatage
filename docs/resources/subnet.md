---
page_title: "adatage_subnet Resource - terraform-provider-adatage"
subcategory: ""
description: |-
  A subnet of a network, in one region.
---

# adatage_subnet (Resource)

A subnet of a network, in one region. Instances get their addresses from it.

## Example Usage

```terraform
resource "adatage_subnet" "app" {
  network_id = adatage_network.main.id
  region     = "eu-central-01"
  name       = "app"
  ip_stack   = "dual_stack"
  ipv4_cidr  = "10.20.0.0/24"
}
```

## Schema

### Required

- `ip_stack` (String) ipv4_only or dual_stack. An IPv6-only subnet is not available: an instance fetches its first configuration over IPv4. (changing it replaces the resource)
- `ipv4_cidr` (String) The private IPv4 range, for example 10.20.0.0/24. (changing it replaces the resource)
- `name` (String) The name of the subnet, unique in the network: lowercase letters, numbers and hyphens.
- `network_id` (String) The network the subnet belongs to. (changing it replaces the resource)
- `region` (String) The region, for example eu-central-01. (changing it replaces the resource)

### Optional

- `description` (String) What the resource is for.
- `labels` (Map of String) Labels to find and group the resource by.

### Read-Only

- `create_time` (String) When it was created.
- `etag` (String) Changes with every change of the resource.
- `gateway_ipv4` (String) The address of the gateway, the first usable address of the range.
- `gateway_ipv6` (String) 
- `id` (String) The id.
- `ipv6_ula_prefix` (String) The internal IPv6 range of a dual-stack subnet.
- `state` (String) pending, active, deleting or failed.

## Import

```shell
terraform import adatage_subnet.example ID
```
