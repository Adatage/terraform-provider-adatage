---
page_title: "adatage_firewall_rule Resource - terraform-provider-adatage"
subcategory: ""
description: |-
  A firewall rule of a network.
---

# adatage_firewall_rule (Resource)

A firewall rule of a network. A network allows all outbound traffic and denies inbound traffic except what rules allow; a rule matches by direction, protocol, ports and the address ranges or tags of the other side.

## Example Usage

```terraform
resource "adatage_firewall_rule" "ssh" {
  network_id = adatage_network.main.id
  name       = "ssh"
  direction  = "ingress"
  action     = "allow"
  protocol   = "tcp"
  ports      = [{ from_port = 22, to_port = 22 }]
  ranges     = ["203.0.113.0/24"]
  priority   = 1000
}

# the platform's tunnel (adatagecli tunnel forward) reaches an instance from 169.254.169.254
resource "adatage_firewall_rule" "tunnel" {
  network_id = adatage_network.main.id
  name       = "platform-tunnel"
  direction  = "ingress"
  action     = "allow"
  protocol   = "tcp"
  ports      = [{ from_port = 22, to_port = 22 }, { from_port = 3389, to_port = 3389 }]
  ranges     = ["169.254.169.254/32"]
}
```

## Schema

### Required

- `action` (String) allow or deny.
- `direction` (String) ingress or egress. (changing it replaces the resource)
- `name` (String) The name of the rule, unique in the network: lowercase letters, numbers and hyphens.
- `network_id` (String) The network the rule belongs to. (changing it replaces the resource)
- `protocol` (String) all, tcp, udp, icmp, icmpv6 or sctp.

### Optional

- `description` (String) What the resource is for.
- `enabled` (Boolean) Whether the rule is in effect (default true).
- `labels` (Map of String) Labels to find and group the resource by.
- `ports` (Attributes List) The port ranges of tcp, udp and sctp; none means every port.
  - `from_port` (Number) The first port.
  - `to_port` (Number) The last port; the same as from_port for one port.
- `priority` (Number) 0 to 65535; the rule with the lower number is evaluated first.
- `ranges` (List of String) The address ranges of the other side, such as 10.0.0.0/8. Of the source for an ingress rule, of the destination for an egress rule.
- `source_tags` (List of String) An ingress rule also matches the interfaces that have one of these tags.
- `target_tags` (List of String) The rule only protects the interfaces that have one of these tags; none means the whole network.

### Read-Only

- `create_time` (String) When it was created.
- `etag` (String) Changes with every change of the resource.
- `id` (String) The id.
- `state` (String) pending, active, deleting or failed.

## Import

```shell
terraform import adatage_firewall_rule.example ID
```
