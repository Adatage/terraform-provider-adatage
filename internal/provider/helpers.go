package provider

import (
	"context"
	"crypto/rand"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/Adatage/terraform-provider-adatage/internal/client"
)

const (
	svcInstance       = "cloud.compute.v1.InstanceService"
	svcTemplate       = "cloud.compute.v1.TemplateService"
	svcSshKey         = "cloud.compute.v1.SshKeyService"
	svcCatalog        = "cloud.compute.v1.CatalogService"
	svcDisk           = "cloud.blockstorage.v1.DiskService"
	svcImage          = "cloud.blockstorage.v1.ImageService"
	svcSnapshot       = "cloud.blockstorage.v1.SnapshotService"
	svcNetwork        = "cloud.network.v1.NetworkService"
	svcSubnet         = "cloud.network.v1.SubnetService"
	svcFirewall       = "cloud.network.v1.FirewallRuleService"
	svcRoute          = "cloud.network.v1.RouteService"
	svcNatGateway     = "cloud.network.v1.NatGatewayService"
	svcLoadBalancer   = "cloud.network.v1.LoadBalancerService"
	svcPublicIP       = "cloud.network.v1.PublicIpService"
	svcRole           = "cloud.iam.v1.RoleService"
	svcBinding        = "cloud.iam.v1.BindingService"
	svcServiceAccount = "cloud.iam.v1.ServiceAccountService"
	svcZone           = "cloud.fleet.v1.ZoneService"
)

type states struct {
	path   string
	ready  []string
	failed []string
}

func pollUntil(ctx context.Context, fn func() (bool, error)) error {
	for {
		done, err := fn()
		if err != nil || done {
			return err
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("gave up waiting: %w", ctx.Err())
		case <-pollEvery():
		}
	}
}

// pollInterval is how long to wait between two looks at a resource; the tests make it short.
var pollInterval = 3 * time.Second

func pollEvery() <-chan time.Time { return time.After(pollInterval) }

func waitState(ctx context.Context, get func() (map[string]any, error), s states) error {
	return pollUntil(ctx, func() (bool, error) {
		obj, err := get()
		if err != nil {
			return false, err
		}
		v, _ := lookup(obj, s.path)
		state, _ := v.(string)
		if slices.Contains(s.failed, state) {
			msg, _ := obj["failureMessage"].(string)
			if msg == "" {
				msg, _ = obj["message"].(string)
			}

			return false, fmt.Errorf("it is in state %s %s", state, msg)
		}

		return slices.Contains(s.ready, state), nil
	})
}

func waitGone(ctx context.Context, get func() (map[string]any, error)) error {
	return pollUntil(ctx, func() (bool, error) {
		_, err := get()
		if client.IsNotFound(err) {
			return true, nil
		}

		return false, err
	})
}

func lastSegment(s string) string {
	if i := strings.LastIndex(s, "/"); i >= 0 {
		return s[i+1:]
	}

	return s
}

func ids(kv ...any) Values {
	out := Values{}
	for i := 0; i+1 < len(kv); i += 2 {
		out[kv[i].(string)] = kv[i+1]
	}

	return out
}

func str(obj map[string]any, path string) string {
	v, _ := lookup(obj, path)
	switch x := v.(type) {
	case string:
		return x
	case float64:
		return fmt.Sprintf("%.0f", x)
	}

	return ""
}

func strList(l []string) []any {
	out := make([]any, 0, len(l))
	for _, s := range l {
		out = append(out, s)
	}

	return out
}

// requestID is a new UUID: the API treats a repeated request with the same ID as the same request, so a retry after a lost answer does not
// make a second resource.
func requestID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80

	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

func idAttr(path string) Attr {
	return Attr{Name: "id", Desc: "The id.", Kind: String, Computed: true, Stable: true, Path: path}
}

func createdAttr() Attr {
	return Attr{Name: "create_time", Desc: "When it was created.", Kind: String, Computed: true, Stable: true, Path: "createTime"}
}

func etagAttr() Attr {
	return Attr{Name: "etag", Desc: "Changes with every change of the resource.", Kind: String, Computed: true}
}

func labelsAttr() Attr {
	return Attr{Name: "labels", Kind: StringMap, Optional: true, Desc: "Labels to find and group the resource by."}
}

func descriptionAttr() Attr {
	return Attr{Name: "description", Kind: String, Optional: true, Desc: "What the resource is for."}
}

func nameAttr(desc string) Attr {
	return Attr{Name: "name", Kind: String, Required: true, Desc: desc}
}

func merge(prior, plan Values) Values {
	out := Values{}
	for k, v := range prior {
		out[k] = v
	}
	for k, v := range plan {
		if !isUnknown(v) {
			out[k] = v
		}
	}

	return out
}

func asStrings(x any) []string {
	var out []string
	for _, v := range asList(x) {
		if s, ok := v.(string); ok {
			out = append(out, s)
		}
	}

	return out
}
