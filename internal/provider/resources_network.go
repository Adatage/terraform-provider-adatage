package provider

import (
	"context"

	"github.com/Adatage/terraform-provider-adatage/internal/client"
)

var networkReady = states{path: "state", ready: []string{"RESOURCE_STATE_ACTIVE"}, failed: []string{"RESOURCE_STATE_FAILED"}}

func stateAttr(prefix string) Attr {
	return Attr{Name: "state", Kind: String, Computed: true, Enum: prefix, Desc: "pending, active, deleting or failed."}
}

func networkResource() *Resource {
	return standard(Spec{
		Name:    "network",
		Desc:    "A virtual private cloud (VPC) network. Subnets carve it up, and its firewall rules and routes apply to every subnet in it.",
		Service: svcNetwork, Noun: "Network", Field: "network", IDField: "networkId", Ready: networkReady,
		Attrs: []Attr{
			idAttr("networkId"),
			nameAttr("The name of the network, unique in the project: lowercase letters, numbers and hyphens."),
			descriptionAttr(),
			labelsAttr(),
			{Name: "mtu", Kind: Int, Computed: true, Stable: true, Desc: "The MTU of the network."},
			{Name: "ipv6_ula_prefix", Kind: String, Computed: true, Stable: true, Desc: "The internal IPv6 range of the network, chosen by the platform."},
			stateAttr("RESOURCE_STATE_"),
			etagAttr(),
			createdAttr(),
		},
	})
}

func subnetResource() *Resource {
	return standard(Spec{
		Name:    "subnet",
		Desc:    "A subnet of a network, in one region. Instances get their addresses from it.",
		Service: svcSubnet, Noun: "Subnet", Field: "subnet", IDField: "subnetId", Ready: networkReady,
		Attrs: []Attr{
			idAttr("subnetId"),
			{Name: "network_id", Kind: String, Required: true, ForceNew: true, Desc: "The network the subnet belongs to."},
			{Name: "region", Kind: String, Required: true, ForceNew: true, Desc: "The region, for example eu-central-01."},
			nameAttr("The name of the subnet, unique in the network: lowercase letters, numbers and hyphens."),
			descriptionAttr(),
			labelsAttr(),
			{Name: "ip_stack", Kind: String, Required: true, ForceNew: true, Path: "ipStack", Enum: "IP_STACK_", Desc: "ipv4_only or dual_stack. An IPv6-only subnet is not available: an instance fetches its first configuration over IPv4."},
			{Name: "ipv4_cidr", Kind: String, Required: true, ForceNew: true, Desc: "The private IPv4 range, for example 10.20.0.0/24."},
			{Name: "ipv6_ula_prefix", Kind: String, Computed: true, Stable: true, Desc: "The internal IPv6 range of a dual-stack subnet."},
			{Name: "gateway_ipv4", Kind: String, Computed: true, Stable: true, Desc: "The address of the gateway, the first usable address of the range."},
			{Name: "gateway_ipv6", Kind: String, Computed: true, Stable: true},
			stateAttr("RESOURCE_STATE_"),
			etagAttr(),
			createdAttr(),
		},
	})
}

func firewallRuleResource() *Resource {
	return standard(Spec{
		Name:    "firewall_rule",
		Desc:    "A firewall rule of a network. A network allows all outbound traffic and denies inbound traffic except what rules allow; a rule matches by direction, protocol, ports and the address ranges or tags of the other side.",
		Service: svcFirewall, Noun: "FirewallRule", Field: "firewallRule", IDField: "ruleId", ReqID: "firewallRuleId", Ready: networkReady,
		Attrs: []Attr{
			idAttr("ruleId"),
			{Name: "network_id", Kind: String, Required: true, ForceNew: true, Desc: "The network the rule belongs to."},
			nameAttr("The name of the rule, unique in the network: lowercase letters, numbers and hyphens."),
			descriptionAttr(),
			labelsAttr(),
			{Name: "direction", Kind: String, Required: true, ForceNew: true, Enum: "FIREWALL_DIRECTION_", Desc: "ingress or egress."},
			{Name: "action", Kind: String, Required: true, Enum: "FIREWALL_ACTION_", Desc: "allow or deny."},
			{Name: "priority", Kind: Int, Optional: true, Computed: true, Stable: true, Desc: "0 to 65535; the rule with the lower number is evaluated first."},
			{Name: "protocol", Kind: String, Required: true, Enum: "FIREWALL_PROTOCOL_", Desc: "all, tcp, udp, icmp, icmpv6 or sctp."},
			{Name: "ports", Kind: List, Optional: true, Desc: "The port ranges of tcp, udp and sctp; none means every port.", Nested: []Attr{
				{Name: "from_port", Kind: Int, Required: true, Desc: "The first port."},
				{Name: "to_port", Kind: Int, Required: true, Desc: "The last port; the same as from_port for one port."},
			}},
			{Name: "ranges", Kind: StringList, Optional: true, Desc: "The address ranges of the other side, such as 10.0.0.0/8. Of the source for an ingress rule, of the destination for an egress rule."},
			{Name: "source_tags", Kind: StringList, Optional: true, Desc: "An ingress rule also matches the interfaces that have one of these tags."},
			{Name: "target_tags", Kind: StringList, Optional: true, Desc: "The rule only protects the interfaces that have one of these tags; none means the whole network."},
			{Name: "enabled", Kind: Bool, Optional: true, Computed: true, Stable: true, Desc: "Whether the rule is in effect (default true)."},
			stateAttr("RESOURCE_STATE_"),
			etagAttr(),
			createdAttr(),
		},
	})
}

func routeResource() *Resource {
	return standard(Spec{
		Name:    "route",
		Desc:    "A route of a network: where the traffic to a range goes next.",
		Service: svcRoute, Noun: "Route", Field: "route", IDField: "routeId", Ready: networkReady,
		Attrs: []Attr{
			idAttr("routeId"),
			{Name: "network_id", Kind: String, Required: true, ForceNew: true, Desc: "The network the route belongs to."},
			nameAttr("The name of the route, unique in the network: lowercase letters, numbers and hyphens."),
			descriptionAttr(),
			labelsAttr(),
			{Name: "destination_cidr", Kind: String, Required: true, ForceNew: true, Desc: "The range the route is for, 0.0.0.0/0 for everything."},
			{Name: "priority", Kind: Int, Optional: true, Computed: true, Stable: true, Desc: "The route with the lower number wins among routes of the same range."},
			{Name: "next_hop_type", Kind: String, Required: true, Path: "nextHopType", Mask: "nextHop", Enum: "NEXT_HOP_TYPE_", Desc: "internet_gateway, nic, nat_gateway or blackhole."},
			{Name: "next_hop_id", Kind: String, Optional: true, Computed: true, Path: "nextHopId", Mask: "nextHop", Desc: "The id of the network interface or of the NAT gateway; none for the other types."},
			{Name: "target_tags", Kind: StringList, Optional: true, Desc: "The route only applies to the interfaces that have one of these tags; none means the whole network."},
			stateAttr("RESOURCE_STATE_"),
			etagAttr(),
			createdAttr(),
		},
	})
}

func natGatewayResource() *Resource {
	return standard(Spec{
		Name:    "nat_gateway",
		Desc:    "A NAT gateway: instances in its subnets reach the internet through it without a public IP of their own, and nothing from the internet reaches them.",
		Service: svcNatGateway, Noun: "NatGateway", Field: "natGateway", IDField: "natGatewayId", Ready: networkReady,
		Attrs: []Attr{
			idAttr("natGatewayId"),
			{Name: "network_id", Kind: String, Required: true, ForceNew: true, Desc: "The network the gateway belongs to; a network has one."},
			{Name: "region", Kind: String, Required: true, ForceNew: true, Desc: "The region, for example eu-central-01."},
			nameAttr("The name of the gateway, unique in the network: lowercase letters, numbers and hyphens."),
			descriptionAttr(),
			labelsAttr(),
			{Name: "subnet_ids", Kind: StringList, Required: true, Desc: "The subnets whose instances use the gateway."},
			{Name: "external_addresses", Kind: StringList, Computed: true, Desc: "The addresses the gateway translates to."},
			stateAttr("RESOURCE_STATE_"),
			etagAttr(),
			createdAttr(),
		},
	})
}

func loadBalancerResource() *Resource {
	return standard(Spec{
		Name:    "load_balancer",
		Desc:    "A load balancer inside a network: one private address that spreads TCP and UDP connections over network interfaces. Backends see the address of the client, and the firewall rules that matter are those for the target port of the backends.",
		Service: svcLoadBalancer, Noun: "LoadBalancer", Field: "loadBalancer", IDField: "loadBalancerId", Ready: networkReady,
		Attrs: []Attr{
			idAttr("loadBalancerId"),
			{Name: "network_id", Kind: String, Required: true, ForceNew: true, Desc: "The network of the load balancer."},
			{Name: "subnet_id", Kind: String, Required: true, ForceNew: true, Desc: "The subnet its address is taken from."},
			{Name: "ipv4_address", Kind: String, Optional: true, Computed: true, Stable: true, ForceNew: true, Desc: "The address; a free one of the subnet by default."},
			nameAttr("The name of the load balancer, unique in the project: lowercase letters, numbers and hyphens."),
			descriptionAttr(),
			labelsAttr(),
			{Name: "ports", Kind: List, Required: true, Desc: "The ports of the address.", Nested: []Attr{
				{Name: "port", Kind: Int, Required: true, Desc: "The port of the address."},
				{Name: "target_port", Kind: Int, Optional: true, Computed: true, Stable: true, Desc: "The port on the backends, the same as port by default."},
				{Name: "protocol", Kind: String, Required: true, Enum: "LOAD_BALANCER_PROTOCOL_", Desc: "tcp or udp."},
			}},
			{Name: "health_check", Kind: Object, Optional: true, Desc: "With it, TCP ports send connections only to backends that accept them. Probes come from a reserved address of each backend's subnet; firewall rules do not apply to them.", Nested: []Attr{
				{Name: "interval_seconds", Kind: Int, Optional: true, Computed: true, Stable: true, Desc: "Seconds between probes, 5 by default."},
				{Name: "timeout_seconds", Kind: Int, Optional: true, Computed: true, Stable: true, Desc: "Seconds a probe may take, 3 by default."},
				{Name: "healthy_threshold", Kind: Int, Optional: true, Computed: true, Stable: true, Desc: "Probes in a row that bring a backend back, 2 by default."},
				{Name: "unhealthy_threshold", Kind: Int, Optional: true, Computed: true, Stable: true, Desc: "Probes in a row that take a backend out, 3 by default."},
			}},
			{Name: "backend_nic_ids", Kind: StringList, Optional: true, Desc: "The network interfaces the connections go to. Without any, connections are refused."},
			stateAttr("RESOURCE_STATE_"),
			etagAttr(),
			createdAttr(),
		},
	})
}

var publicIPReady = states{path: "state", ready: []string{"PUBLIC_IP_STATE_UNASSOCIATED", "PUBLIC_IP_STATE_ACTIVE"}}

func publicIPResource() *Resource {
	spec := Spec{
		Name:    "public_ip",
		Desc:    "A public IPv4 address of a region. Set nic_id to attach it to a network interface of an instance: the address is translated 1:1 to the private address of the interface.",
		Service: svcPublicIP, Noun: "PublicIp", Field: "publicIp", IDField: "publicIpId", Ready: publicIPReady,
		Attrs: []Attr{
			idAttr("publicIpId"),
			{Name: "region", Kind: String, Required: true, ForceNew: true, Desc: "The region, for example eu-central-01."},
			nameAttr("The name of the address, unique in the project: lowercase letters, numbers and hyphens."),
			descriptionAttr(),
			labelsAttr(),
			{Name: "address", Kind: String, Computed: true, Stable: true, Desc: "The public address."},
			{Name: "nic_id", Kind: String, Optional: true, Local: true, Desc: "The network interface the address is attached to. Changing it moves the address."},
			{Name: "private_ipv4_address", Kind: String, Optional: true, Local: true, Desc: "Which private address of the interface it is translated to, when the interface has more than one."},
			{Name: "attached_nic_id", Kind: String, Computed: true, Path: "nicId", Desc: "The network interface the address is attached to."},
			{Name: "private_address", Kind: String, Computed: true, Path: "privateIpv4Address", Desc: "The private address it is translated to."},
			{Name: "state", Kind: String, Computed: true, Enum: "PUBLIC_IP_STATE_", Desc: "unassociated, pending or active."},
			etagAttr(),
			createdAttr(),
		},
	}
	r := standard(spec)
	r.Attrs = spec.Attrs
	create, update, remove := r.Create, r.Update, r.Delete
	associate := func(ctx context.Context, c *client.Client, id string, v Values) error {
		if v.Str("nic_id") == "" {
			return nil
		}
		body := map[string]any{"publicIpId": id, "nicId": v.Str("nic_id"), "requestId": requestID()}
		if v.Str("private_ipv4_address") != "" {
			body["privateIpv4Address"] = v.Str("private_ipv4_address")
		}
		_, err := c.Do(ctx, svcPublicIP, "AssociatePublicIp", body)

		return err
	}
	disassociate := func(ctx context.Context, c *client.Client, id string) error {
		_, err := c.Do(ctx, svcPublicIP, "DisassociatePublicIp", map[string]any{"publicIpId": id, "requestId": requestID()})

		return err
	}
	r.Create = func(ctx context.Context, c *client.Client, plan Values) (Values, error) {
		out, err := create(ctx, c, plan)
		if err != nil {
			return out, err
		}

		return out, associate(ctx, c, out.Str("id"), plan)
	}
	r.Update = func(ctx context.Context, c *client.Client, plan, state Values) error {
		if err := update(ctx, c, plan, state); err != nil {
			return err
		}
		id := state.Str("id")
		if plan.Str("nic_id") == state.Str("nic_id") && (!plan.Has("private_ipv4_address") || plan.Str("private_ipv4_address") == state.Str("private_ipv4_address")) {
			return nil
		}
		if state.Str("nic_id") != "" {
			if err := disassociate(ctx, c, id); err != nil {
				return err
			}
		}

		return associate(ctx, c, id, plan)
	}
	r.Delete = func(ctx context.Context, c *client.Client, state Values) error {
		if state.Str("nic_id") != "" {
			if err := disassociate(ctx, c, state.Str("id")); err != nil && !client.IsNotFound(err) {
				return err
			}
		}

		return remove(ctx, c, state)
	}

	return r
}
