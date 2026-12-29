// Package e2e runs the provider with OpenTofu against the fake API: the real plugin protocol, the real schemas and the real plan
// checks of the framework, which is where "provider produced an inconsistent result" shows up.
package e2e

import (
	"context"
	"fmt"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Adatage/terraform-provider-adatage/internal/fake"
)

const configTemplate = `
terraform {
  required_providers {
    adatage = { source = "adatage/adatage" }
  }
}

provider "adatage" {
  project      = "42"
  access_token = "test"
  api_url      = "@API@"
}

resource "adatage_ssh_key" "admin" {
  name       = "admin"
  public_key = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIPlaceholderPlaceholderPlaceholder1234 admin"
}

resource "adatage_network" "main" {
  name        = "main"
  description = "the main network"
  labels      = { env = "@ENV@" }
}

resource "adatage_subnet" "web" {
  network_id  = adatage_network.main.id
  region      = "eu-central-01"
  name        = "web"
  description = "@NOTE@"
  ip_stack   = "dual_stack"
  ipv4_cidr  = "10.20.0.0/24"
}

resource "adatage_firewall_rule" "ssh" {
  network_id = adatage_network.main.id
  name       = "ssh"
  direction  = "ingress"
  action     = "allow"
  protocol   = "tcp"
  priority   = 1000
  ports = [{ from_port = 22, to_port = @PORT@ }]
  ranges = ["0.0.0.0/0"]
}

resource "adatage_nat_gateway" "out" {
  network_id  = adatage_network.main.id
  region      = "eu-central-01"
  name        = "out"
  description = "@NOTE@"
  subnet_ids = [adatage_subnet.web.id]
}

resource "adatage_route" "default" {
  network_id       = adatage_network.main.id
  name             = "default"
  destination_cidr = "0.0.0.0/0"
  priority         = @PRIORITY@
  next_hop_type    = "nat_gateway"
  next_hop_id      = adatage_nat_gateway.out.id
}

resource "adatage_public_ip" "web" {
  region      = "eu-central-01"
  name        = "web"
  description = "@NOTE@"
  nic_id = adatage_instance.source.network_interface_ids[0]
}

resource "adatage_image" "debian" {
  name        = "debian"
  family      = "debian"
  description = "@NOTE@"
  os_type     = "linux"
  source_url = "https://example.com/debian.qcow2"
}

resource "adatage_disk" "data" {
  zone        = "eu-central-01a"
  name        = "data"
  description = "@NOTE@"
  size_gib    = @SIZE@
}

resource "adatage_instance" "source" {
  zone        = "eu-central-01a"
  name        = "source"
  series      = "general"
  vcpus       = @VCPUS@
  memory_mib  = 2048
  power_state = "@POWER@"
  ssh_key_ids = [adatage_ssh_key.admin.id]
  user_data   = "#cloud-config\n"
  boot_disk          = { image_id = adatage_image.debian.id, size_gib = 20 }
  network_interfaces = [{ subnet_id = adatage_subnet.web.id }]
  attached_disks     = @DISKS@
}

resource "adatage_template" "web" {
  name               = "web"
  description        = "@NOTE@"
  source_instance_id = adatage_instance.source.id
}

resource "adatage_instance" "copy" {
  zone        = "eu-central-01a"
  name        = "copy"
  template_id = adatage_template.web.id
}

resource "adatage_iam_role" "reader" {
  slug        = "reader"
  name        = "Reader @NOTE@"
  description = "@NOTE@"
  permissions = @PERMS@
}

resource "adatage_service_account" "ci" {
  display_name = "ci @NOTE@"
  description  = "@NOTE@"
}

resource "adatage_service_account_key" "ci" {
  service_account_id = adatage_service_account.ci.id
}

resource "adatage_iam_binding" "ci" {
  member_type = "service_account"
  member_id   = adatage_service_account.ci.id
  role        = adatage_iam_role.reader.slug
}

resource "adatage_load_balancer" "front" {
  network_id = adatage_network.main.id
  subnet_id  = adatage_subnet.web.id
  name       = "front"
  ports      = [{ port = 80, protocol = "tcp" }]
  health_check = { interval_seconds = 10 }
}

resource "adatage_container" "web" {
  zone      = "eu-central-01a"
  name      = "web"
  image     = "nginx:1.27"
  subnet_id = adatage_subnet.web.id
  ports     = [{ port = 80 }]
  health_check = { port = 80 }
}

resource "adatage_app" "shop" {
  zone = "eu-central-01a"
  name = "shop"
  @APP@
}

data "adatage_image" "family" {
  family     = "debian"
  depends_on = [adatage_image.debian]
}

output "image_id" { value = data.adatage_image.family.id }
`

type run struct {
	t   *testing.T
	dir string
	env []string
	api *fake.Server
	url string
}

func (r *run) tofu(args ...string) (string, int) {
	r.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "tofu", args...)
	cmd.Dir, cmd.Env = r.dir, r.env
	out, err := cmd.CombinedOutput()
	code := 0
	if ctx.Err() != nil {
		calls := r.api.Calls()
		if len(calls) > 15 {
			calls = calls[len(calls)-15:]
		}
		r.t.Fatalf("tofu %v did not finish in 2 minutes; the last calls to the API were:\n%s\n\nits output:\n%s", args, strings.Join(calls, "\n"), out)
	}
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			r.t.Fatalf("tofu %v: %v", args, err)
		}
	}

	return string(out), code
}

func (r *run) must(args ...string) string {
	r.t.Helper()
	out, code := r.tofu(args...)
	if code != 0 {
		r.t.Fatalf("tofu %v exited with %d:\n%s", args, code, out)
	}

	return out
}

// start builds the provider and serves the fake API to it.
func start(t *testing.T) *run {
	t.Helper()
	if _, err := exec.LookPath("tofu"); err != nil {
		t.Skip("OpenTofu is not installed")
	}
	if testing.Short() {
		t.Skip("builds the provider")
	}
	work := t.TempDir()
	bin := filepath.Join(work, "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	build := exec.Command("go", "build", "-o", filepath.Join(bin, "terraform-provider-adatage"), "../..")
	build.Env = append(os.Environ(), "GOWORK=off")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	rc := filepath.Join(work, "tofurc")
	if err := os.WriteFile(rc, []byte(fmt.Sprintf("provider_installation {\n  dev_overrides {\n    \"adatage/adatage\" = %q\n  }\n  direct {}\n}\n", bin)), 0o644); err != nil {
		t.Fatal(err)
	}

	api := fake.New()
	srv := httptest.NewServer(api)
	t.Cleanup(srv.Close)

	dir := filepath.Join(work, "config")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	return &run{t: t, url: srv.URL, api: api, dir: dir, env: append(os.Environ(), "TF_CLI_CONFIG_FILE="+rc, "TF_IN_AUTOMATION=1", "TF_DATA_DIR="+filepath.Join(work, "data"), "ADATAGE_PROJECT=42")}
}

// TestFailedFirstBuild checks that an app whose first build fails stays known, so that destroy removes it.
func TestFailedFirstBuild(t *testing.T) {
	r := start(t)
	cfg := `terraform {
  required_providers {
    adatage = { source = "adatage/adatage" }
  }
}
provider "adatage" {
  api_url      = "` + r.url + `"
  project      = "42"
  access_token = "test"
}
resource "adatage_app" "shop" {
  zone       = "eu-central-01a"
  name       = "shop"
  repository = { url = "https://github.com/acme/shop", branch = "broken" }
}
`
	if err := os.WriteFile(filepath.Join(r.dir, "main.tf"), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, code := r.tofu("apply", "-auto-approve", "-no-color", "-input=false"); code == 0 || !strings.Contains(out, "The build failed.") {
		t.Fatalf("a failed first build should fail the apply with its reason (exit %d):\n%s", code, out)
	}
	if n := r.api.Count("App"); n != 1 {
		t.Fatalf("apps = %d, want the one that failed", n)
	}
	r.must("destroy", "-auto-approve", "-no-color", "-input=false")
	if n := r.api.Count("App"); n != 0 {
		t.Errorf("%d apps are left after destroy", n)
	}
}

func TestApplyChangeAndDestroy(t *testing.T) {
	r := start(t)
	api, dir := r.api, r.dir
	type step struct {
		env, note, power, disks, perms, app string
		port, size, vcpus, priority         int
	}
	write := func(st step) {
		cfg := strings.NewReplacer("@API@", r.url, "@ENV@", st.env, "@NOTE@", st.note, "@POWER@", st.power, "@DISKS@", st.disks, "@PERMS@", st.perms, "@APP@", st.app,
			"@PORT@", fmt.Sprint(st.port), "@SIZE@", fmt.Sprint(st.size), "@VCPUS@", fmt.Sprint(st.vcpus), "@PRIORITY@", fmt.Sprint(st.priority)).Replace(configTemplate)
		if err := os.WriteFile(filepath.Join(dir, "main.tf"), []byte(cfg), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	attached := `[{ disk_id = adatage_disk.data.id, device_name = "data" }]`
	first := step{env: "prod", note: "first", power: "stopped", disks: attached, perms: `["compute.instances.get", "compute.instances.list"]`, port: 22, size: 10, vcpus: 2, priority: 100,
		app: `repository = { url = "https://github.com/acme/shop" }
  port = 3000
  env = { MODE = "a" }
  secrets = { TOKEN = "one", OLD = "x" }`}
	write(first)
	out := r.must("apply", "-auto-approve", "-no-color", "-input=false")
	if !strings.Contains(out, "Apply complete! Resources: 19 added") {
		t.Fatalf("first apply:\n%s", out)
	}
	if n := api.Count("Instance"); n != 2 {
		t.Errorf("instances = %d, want 2 (the source and the one made from the template)", n)
	}
	if out, code := r.tofu("plan", "-detailed-exitcode", "-no-color", "-input=false"); code != 0 {
		saved := r.env
		r.env = append(append([]string{}, saved...), "TF_LOG=debug")
		dbg, _ := r.tofu("plan", "-input=false", "-no-color")
		r.env = saved
		var st string
		for _, l := range strings.Split(dbg, "\n") {
			if strings.Contains(l, "Detected value change") || strings.Contains(l, "Marking Computed") {
				st += l + "\n"
			}
		}
		t.Fatalf("a second plan wants changes (exit %d), so the provider's state differs from its plan:\n%s\nstate of the copy:\n%s", code, out, st)
	}

	second := first
	second.env, second.note, second.port, second.size, second.vcpus, second.priority = "staging", "second", 2222, 20, 4, 200
	second.perms = `["compute.instances.get"]`
	second.app = `image = { image = "ghcr.io/acme/shop:2" }
  port = 3000
  secrets = { TOKEN = "two" }
  power_state = "stopped"`
	write(second)
	out = r.must("apply", "-auto-approve", "-no-color", "-input=false")
	for _, want := range []string{"adatage_network.main will be updated in-place", "adatage_firewall_rule.ssh will be updated in-place", "adatage_instance.source will be updated in-place", "adatage_disk.data will be updated in-place",
		"adatage_subnet.web will be updated in-place", "adatage_nat_gateway.out will be updated in-place", "adatage_route.default will be updated in-place", "adatage_public_ip.web will be updated in-place",
		"adatage_image.debian will be updated in-place", "adatage_template.web will be updated in-place", "adatage_iam_role.reader will be updated in-place", "adatage_service_account.ci will be updated in-place", "adatage_app.shop will be updated in-place"} {
		if !strings.Contains(out, want) {
			t.Errorf("the change did not %q:\n%s", want, out)
		}
	}
	if out, code := r.tofu("plan", "-detailed-exitcode", "-no-color", "-input=false"); code != 0 {
		t.Fatalf("a plan after the change wants changes (exit %d):\n%s", code, out)
	}

	third := second
	third.power, third.disks = "running", "[]"
	write(third)
	out = r.must("apply", "-auto-approve", "-no-color", "-input=false")
	if !strings.Contains(out, "adatage_instance.source will be updated in-place") || strings.Contains(out, "must be replaced") {
		t.Errorf("powering on and detaching a disk should change the instance in place:\n%s", out)
	}
	if out, code := r.tofu("plan", "-detailed-exitcode", "-no-color", "-input=false"); code != 0 {
		t.Fatalf("a plan after the power change wants changes (exit %d):\n%s", code, out)
	}
	calls := strings.Join(api.Calls(), " ")
	for _, want := range []string{"StartInstance", "RemoveInstanceDisk", "CreateTemplate", "AssociatePublicIp"} {
		if !strings.Contains(calls, want) {
			t.Errorf("no %s call was made; the calls were %s", want, calls)
		}
	}

	app := api.One("App")
	if s := fmt.Sprint(app["spec"], app["status"]); strings.Contains(s, "repository") || strings.Contains(s, "MODE") || strings.Contains(s, "OLD") || !strings.Contains(s, "TOKEN") || !strings.Contains(s, "ghcr.io/acme/shop:2") || !strings.Contains(s, "DESIRED_STATE_STOPPED") {
		t.Errorf("the app was not changed as asked: %s", s)
	}
	broken := third
	broken.app = `repository = { url = "https://github.com/acme/shop", branch = "broken" }`
	write(broken)
	if out, code := r.tofu("apply", "-auto-approve", "-no-color", "-input=false"); code == 0 || !strings.Contains(out, "The build failed.") {
		t.Errorf("a failed build should fail the apply with its reason (exit %d):\n%s", code, out)
	}

	r.must("destroy", "-auto-approve", "-no-color", "-input=false")
	for _, noun := range []string{"Instance", "Template", "Disk", "Network", "Subnet", "PublicIp", "NatGateway", "Role", "ServiceAccount", "SshKey", "Image", "LoadBalancer", "Container", "App"} {
		if n := api.Count(noun); n != 0 {
			t.Errorf("%d %s are left after destroy", n, noun)
		}
	}
}
