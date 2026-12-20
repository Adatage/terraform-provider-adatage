---
page_title: "adatage_nat_gateway Resource - terraform-provider-adatage"
subcategory: ""
description: |-
  A NAT gateway: instances in its subnets reach the internet through it without a public IP of their own, and nothing from the internet reaches them.
---

# adatage_nat_gateway (Resource)

A NAT gateway: instances in its subnets reach the internet through it without a public IP of their own, and nothing from the internet reaches them.

## Example Usage

```terraform
resource "adatage_nat_gateway" "out" {
  network_id = adatage_network.main.id
  region     = "eu-central-01"
  name       = "out"
  subnet_ids = [adatage_subnet.app.id]
}
```

## Schema

### Required

- `name` (String) The name of the gateway, unique in the network: lowercase letters, numbers and hyphens.
- `network_id` (String) The network the gateway belongs to; a network has one. (changing it replaces the resource)
- `region` (String) The region, for example eu-central-01. (changing it replaces the resource)
- `subnet_ids` (List of String) The subnets whose instances use the gateway.

### Optional

- `description` (String) What the resource is for.
- `labels` (Map of String) Labels to find and group the resource by.

### Read-Only

- `create_time` (String) When it was created.
- `etag` (String) Changes with every change of the resource.
- `external_addresses` (List of String) The addresses the gateway translates to.
- `id` (String) The id.
- `state` (String) pending, active, deleting or failed.

## Import

```shell
terraform import adatage_nat_gateway.example ID
```
