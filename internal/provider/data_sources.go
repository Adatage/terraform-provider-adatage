package provider

import (
	"context"
	"errors"
	"fmt"

	"github.com/Adatage/terraform-provider-adatage/internal/client"
)

func listAll(ctx context.Context, c *client.Client, service, method, field string, body map[string]any) ([]map[string]any, error) {
	var out []map[string]any
	for {
		res, err := c.Call(ctx, service, method, body)
		if err != nil {
			return nil, err
		}
		for _, it := range asList(res[field]) {
			if m, ok := it.(map[string]any); ok {
				out = append(out, m)
			}
		}
		next, _ := res["nextPageToken"].(string)
		if next == "" {
			return out, nil
		}
		body["pageToken"] = next
	}
}

func imageDataSource() *DataSource {
	return &DataSource{
		Name: "image",
		Desc: "Finds a ready image by name, or the newest ready image of a family. Public images of the platform are included.",
		Attrs: []Attr{
			{Name: "id", Kind: String, Computed: true, Path: "imageId"},
			{Name: "name", Kind: String, Optional: true, Computed: true, Desc: "The name of the image."},
			{Name: "family", Kind: String, Optional: true, Computed: true, Desc: "The family; the newest ready image of it is found."},
			{Name: "os_type", Kind: String, Computed: true, Path: "osType", Enum: "OS_TYPE_"},
			{Name: "architecture", Kind: String, Computed: true, Enum: "ARCHITECTURE_"},
			{Name: "min_disk_gib", Kind: Int, Computed: true, Path: "minDiskGib"},
			{Name: "public", Kind: Bool, Computed: true},
		},
		Read: func(ctx context.Context, c *client.Client, cfg Values) (map[string]any, error) {
			if cfg.Str("name") == "" && cfg.Str("family") == "" {
				return nil, errors.New("set name or family")
			}
			body := map[string]any{"projectId": c.Project, "includePublic": true, "pageSize": 100}
			if cfg.Str("family") != "" {
				body["family"] = cfg.Str("family")
			}
			list, err := listAll(ctx, c, svcImage, "ListImages", "images", body)
			if err != nil {
				return nil, err
			}
			var found map[string]any
			for _, m := range list {
				if str(m, "state") != "STORAGE_STATE_READY" || (cfg.Str("name") != "" && str(m, "name") != cfg.Str("name")) {
					continue
				}
				if found == nil || str(m, "createTime") > str(found, "createTime") {
					found = m
				}
			}
			if found == nil {
				return nil, errors.New("no ready image matches")
			}

			return found, nil
		},
	}
}

func networkDataSource() *DataSource {
	return &DataSource{
		Name: "network",
		Desc: "Finds a network of the project by name.",
		Attrs: []Attr{
			{Name: "id", Kind: String, Computed: true, Path: "networkId"},
			{Name: "name", Kind: String, Required: true},
			{Name: "description", Kind: String, Computed: true},
			{Name: "mtu", Kind: Int, Computed: true},
			{Name: "ipv6_ula_prefix", Kind: String, Computed: true},
		},
		Read: func(ctx context.Context, c *client.Client, cfg Values) (map[string]any, error) {
			list, err := listAll(ctx, c, svcNetwork, "ListNetworks", "networks", map[string]any{"projectId": c.Project, "pageSize": 100})
			if err != nil {
				return nil, err
			}
			for _, m := range list {
				if str(m, "name") == cfg.Str("name") {
					return m, nil
				}
			}

			return nil, fmt.Errorf("no network named %q", cfg.Str("name"))
		},
	}
}

func subnetDataSource() *DataSource {
	return &DataSource{
		Name: "subnet",
		Desc: "Finds a subnet of a network by name.",
		Attrs: []Attr{
			{Name: "id", Kind: String, Computed: true, Path: "subnetId"},
			{Name: "network_id", Kind: String, Required: true},
			{Name: "name", Kind: String, Required: true},
			{Name: "region", Kind: String, Computed: true},
			{Name: "ipv4_cidr", Kind: String, Computed: true},
			{Name: "gateway_ipv4", Kind: String, Computed: true},
			{Name: "ip_stack", Kind: String, Computed: true, Path: "ipStack", Enum: "IP_STACK_"},
		},
		Read: func(ctx context.Context, c *client.Client, cfg Values) (map[string]any, error) {
			list, err := listAll(ctx, c, svcSubnet, "ListSubnets", "subnets", map[string]any{"projectId": c.Project, "networkId": cfg.Str("network_id"), "pageSize": 100})
			if err != nil {
				return nil, err
			}
			for _, m := range list {
				if str(m, "name") == cfg.Str("name") {
					return m, nil
				}
			}

			return nil, fmt.Errorf("no subnet named %q in the network", cfg.Str("name"))
		},
	}
}

func allDataSources() []*DataSource {
	return []*DataSource{imageDataSource(), networkDataSource(), subnetDataSource()}
}

func allResources() []*Resource {
	return []*Resource{
		instanceResource(), templateResource(), sshKeyResource(),
		diskResource(), imageResource(), snapshotResource(),
		networkResource(), subnetResource(), firewallRuleResource(), routeResource(), natGatewayResource(), loadBalancerResource(), publicIPResource(),
		iamRoleResource(), serviceAccountResource(), serviceAccountKeyResource(), iamBindingResource(),
		containerResource(), appResource(),
	}
}
