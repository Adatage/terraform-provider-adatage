---
page_title: "adatage_network Data Source - terraform-provider-adatage"
subcategory: ""
description: |-
  Finds a network of the project by name.
---

# adatage_network (Data Source)

Finds a network of the project by name.

## Example Usage

```terraform
data "adatage_network" "main" {
  name = "main"
}
```

## Schema

### Required

- `name` (String) 

### Read-Only

- `description` (String) 
- `id` (String) 
- `ipv6_ula_prefix` (String) 
- `mtu` (Number) 

