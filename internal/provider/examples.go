package provider

var Examples = map[string]string{
	"resource.network": `
resource "adatage_network" "main" {
  name   = "main"
  labels = { env = "prod" }
}`,
	"resource.subnet": `
resource "adatage_subnet" "app" {
  network_id = adatage_network.main.id
  region     = "eu-central-01"
  name       = "app"
  ip_stack   = "dual_stack"
  ipv4_cidr  = "10.20.0.0/24"
}`,
	"resource.firewall_rule": `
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
}`,
	"resource.route": `
resource "adatage_route" "default" {
  network_id       = adatage_network.main.id
  name             = "default"
  destination_cidr = "0.0.0.0/0"
  next_hop_type    = "nat_gateway"
  next_hop_id      = adatage_nat_gateway.out.id
}`,
	"resource.container": `
resource "adatage_container" "web" {
  zone      = "eu-central-01a"
  name      = "web"
  image     = "docker.io/library/nginx:1.27"
  subnet_id = adatage_subnet.app.id

  replicas   = 2
  milli_cpu  = 500
  memory_mib = 256

  env = {
    GREETING = "hello"
  }
}`,
	"resource.app": `
resource "adatage_app" "shop" {
  zone = "eu-central-01a"
  name = "shop"

  repository = {
    url    = "https://github.com/acme/shop"
    branch = "main"
  }

  port        = 3000
  health_path = "/healthz"
  replicas    = 2

  env     = { NODE_ENV = "production" }
  secrets = { DATABASE_URL = var.database_url }
}`,
	"resource.nat_gateway": `
resource "adatage_nat_gateway" "out" {
  network_id = adatage_network.main.id
  region     = "eu-central-01"
  name       = "out"
  subnet_ids = [adatage_subnet.app.id]
}`,
	"resource.public_ip": `
resource "adatage_public_ip" "web" {
  region = "eu-central-01"
  name   = "web"

  # translated 1:1 to the private address of an interface of an instance
  nic_id = adatage_instance.web.network_interface_ids[0]
}`,
	"resource.ssh_key": `
resource "adatage_ssh_key" "admin" {
  name       = "admin"
  public_key = file("~/.ssh/id_ed25519.pub")
}`,
	"resource.disk": `
resource "adatage_disk" "data" {
  zone     = "eu-central-01a"
  name     = "data"
  size_gib = 100
}`,
	"resource.image": `
resource "adatage_image" "debian" {
  name       = "debian-13"
  family     = "debian"
  os_type    = "linux"
  source_url = "https://cloud.debian.org/images/cloud/trixie/latest/debian-13-genericcloud-amd64.qcow2"
}`,
	"resource.snapshot": `
resource "adatage_snapshot" "before_upgrade" {
  name           = "before-upgrade"
  source_disk_id = adatage_disk.data.id
}`,
	"resource.instance": `
data "adatage_image" "debian" {
  family = "debian-13"
}

resource "adatage_instance" "web" {
  zone        = "eu-central-01a"
  name        = "web"
  series      = "general"
  vcpus       = 2
  memory_mib  = 4096
  ssh_key_ids = [adatage_ssh_key.admin.id]

  boot_disk          = { image_id = data.adatage_image.debian.id, size_gib = 20 }
  network_interfaces = [{ subnet_id = adatage_subnet.app.id }]
  attached_disks     = [{ disk_id = adatage_disk.data.id, device_name = "data" }]
}

# an instance made from a template: its shape, disks and interfaces come with it
resource "adatage_instance" "copy" {
  zone        = "eu-central-01a"
  name        = "web-copy"
  template_id = adatage_template.web.id
}`,
	"resource.template": `
# stop the instance first: a template is made from a stopped instance
resource "adatage_instance" "golden" {
  zone               = "eu-central-01a"
  name               = "golden"
  series             = "general"
  vcpus              = 2
  memory_mib         = 4096
  power_state        = "stopped"
  boot_disk          = { image_id = data.adatage_image.debian.id }
  network_interfaces = [{ subnet_id = adatage_subnet.app.id }]
}

resource "adatage_template" "web" {
  name               = "web"
  source_instance_id = adatage_instance.golden.id
}`,
	"resource.iam_role": `
resource "adatage_iam_role" "reader" {
  slug        = "instance-reader"
  name        = "Instance reader"
  permissions = ["compute.instances.get", "compute.instances.list"]
}`,
	"resource.service_account": `
resource "adatage_service_account" "ci" {
  display_name = "ci"
  description  = "Deploys from the pipeline"
}`,
	"resource.service_account_key": `
resource "adatage_service_account_key" "ci" {
  service_account_id = adatage_service_account.ci.id
}

# the credentials file for the provider or a program
output "ci_credentials" {
  value     = adatage_service_account_key.ci.credentials
  sensitive = true
}`,
	"resource.iam_binding": `
resource "adatage_iam_binding" "ci" {
  member_type = "service_account"
  member_id   = adatage_service_account.ci.id
  role        = adatage_iam_role.reader.slug
}`,
	"data.image": `
data "adatage_image" "debian" {
  family = "debian-13"
}`,
	"data.network": `
data "adatage_network" "main" {
  name = "main"
}`,
	"data.subnet": `
data "adatage_subnet" "app" {
  network_id = data.adatage_network.main.id
  name       = "app"
}`,
}
