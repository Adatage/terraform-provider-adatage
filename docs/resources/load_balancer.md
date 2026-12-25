---
page_title: "adatage_load_balancer Resource - terraform-provider-adatage"
subcategory: ""
description: |-
  A load balancer inside a network: one private address that spreads TCP and UDP connections over network interfaces.
---

# adatage_load_balancer (Resource)

A load balancer inside a network: one private address that spreads TCP and UDP connections over network interfaces. Backends see the address of the client, and the firewall rules that matter are those for the target port of the backends.

## Schema

### Required

- `name` (String) The name of the load balancer, unique in the project: lowercase letters, numbers and hyphens.
- `network_id` (String) The network of the load balancer. (changing it replaces the resource)
- `ports` (Attributes List) The ports of the address.
  - `port` (Number) The port of the address.
  - `target_port` (Number) The port on the backends, the same as port by default.
  - `protocol` (String) tcp or udp.
- `subnet_id` (String) The subnet its address is taken from. (changing it replaces the resource)

### Optional

- `backend_nic_ids` (List of String) The network interfaces the connections go to. Without any, connections are refused.
- `description` (String) What the resource is for.
- `health_check` (Attributes) With it, TCP ports send connections only to backends that accept them. Probes come from a reserved address of each backend's subnet; firewall rules do not apply to them.
  - `interval_seconds` (Number) Seconds between probes, 5 by default.
  - `timeout_seconds` (Number) Seconds a probe may take, 3 by default.
  - `healthy_threshold` (Number) Probes in a row that bring a backend back, 2 by default.
  - `unhealthy_threshold` (Number) Probes in a row that take a backend out, 3 by default.
- `ipv4_address` (String) The address; a free one of the subnet by default. (changing it replaces the resource)
- `labels` (Map of String) Labels to find and group the resource by.

### Read-Only

- `create_time` (String) When it was created.
- `etag` (String) Changes with every change of the resource.
- `id` (String) The id.
- `state` (String) pending, active, deleting or failed.

## Import

```shell
terraform import adatage_load_balancer.example ID
```
