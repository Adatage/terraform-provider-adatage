terraform {
  required_providers {
    adatage = {
      source = "adatage/adatage"
    }
  }
}

# Credentials: the JSON file of a service account (console > IAM > Service accounts), in ADATAGE_CREDENTIALS_FILE or here.
provider "adatage" {
  # credentials_file = "adatage-credentials.json"
  # project          = "149005782980031183"
}

resource "adatage_network" "main" {
  name = "main"
}

resource "adatage_subnet" "app" {
  network_id = adatage_network.main.id
  region     = "eu-central-01"
  name       = "app"
  ip_stack   = "dual_stack"
  ipv4_cidr  = "10.20.0.0/24"
}

resource "adatage_firewall_rule" "ssh" {
  network_id = adatage_network.main.id
  name       = "ssh"
  direction  = "ingress"
  action     = "allow"
  protocol   = "tcp"
  ports      = [{ from_port = 22, to_port = 22 }]
  ranges     = ["0.0.0.0/0"]
  priority   = 1000
}

# instances without a public IP reach the internet through a NAT gateway
resource "adatage_nat_gateway" "out" {
  network_id = adatage_network.main.id
  region     = "eu-central-01"
  name       = "out"
  subnet_ids = [adatage_subnet.app.id]
}

resource "adatage_route" "default" {
  network_id       = adatage_network.main.id
  name             = "default"
  destination_cidr = "0.0.0.0/0"
  next_hop_type    = "nat_gateway"
  next_hop_id      = adatage_nat_gateway.out.id
}

resource "adatage_ssh_key" "admin" {
  name       = "admin"
  public_key = file("~/.ssh/id_ed25519.pub")
}

data "adatage_image" "debian" {
  family = "debian-13"
}

resource "adatage_disk" "data" {
  zone     = "eu-central-01a"
  name     = "data"
  size_gib = 50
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

resource "adatage_public_ip" "web" {
  region = "eu-central-01"
  name   = "web"
  nic_id = adatage_instance.web.network_interface_ids[0]
}

output "web_public_ip" {
  value = adatage_public_ip.web.address
}
