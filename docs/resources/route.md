---
page_title: "adatage_route Resource - terraform-provider-adatage"
subcategory: ""
description: |-
  A route of a network: where the traffic to a range goes next.
---

# adatage_route (Resource)

A route of a network: where the traffic to a range goes next.

## Example Usage

```terraform
resource "adatage_route" "default" {
  network_id       = adatage_network.main.id
  name             = "default"
  destination_cidr = "0.0.0.0/0"
  next_hop_type    = "nat_gateway"
  next_hop_id      = adatage_nat_gateway.out.id
}
```

## Schema

### Required

- `destination_cidr` (String) The range the route is for, 0.0.0.0/0 for everything. (changing it replaces the resource)
- `name` (String) The name of the route, unique in the network: lowercase letters, numbers and hyphens.
- `network_id` (String) The network the route belongs to. (changing it replaces the resource)
- `next_hop_type` (String) internet_gateway, nic, nat_gateway or blackhole.

### Optional

- `description` (String) What the resource is for.
- `labels` (Map of String) Labels to find and group the resource by.
- `next_hop_id` (String) The id of the network interface or of the NAT gateway; none for the other types.
- `priority` (Number) The route with the lower number wins among routes of the same range.
- `target_tags` (List of String) The route only applies to the interfaces that have one of these tags; none means the whole network.

### Read-Only

- `create_time` (String) When it was created.
- `etag` (String) Changes with every change of the resource.
- `id` (String) The id.
- `state` (String) pending, active, deleting or failed.

## Import

```shell
terraform import adatage_route.example ID
```
