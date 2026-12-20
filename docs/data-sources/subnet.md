---
page_title: "adatage_subnet Data Source - terraform-provider-adatage"
subcategory: ""
description: |-
  Finds a subnet of a network by name.
---

# adatage_subnet (Data Source)

Finds a subnet of a network by name.

## Example Usage

```terraform
data "adatage_subnet" "app" {
  network_id = data.adatage_network.main.id
  name       = "app"
}
```

## Schema

### Required

- `name` (String) 
- `network_id` (String) 

### Read-Only

- `gateway_ipv4` (String) 
- `id` (String) 
- `ip_stack` (String) 
- `ipv4_cidr` (String) 
- `region` (String) 

