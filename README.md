# terraform-provider-adatage

Terraform and OpenTofu provider for Adatage Cloud: instances and templates, disks, images, snapshots, networks, subnets, firewall rules, routes, NAT gateways, public IPs, containers, SSH keys, roles, service accounts and bindings. Documentation for users is in `docs/` (generated, see below); how it works in the platform repository is in `docs/tools/terraform.md`.

```hcl
terraform {
  required_providers {
    adatage = { source = "adatage/adatage" }
  }
}

provider "adatage" {
  credentials_file = "adatage-credentials.json" # a service account key, made in the console
}
```

See `examples/complete/main.tf` for a network, a subnet, a firewall rule, a NAT gateway, an instance and a public IP.

## Development

The module is standalone (it has its own `go.mod` and is **not** in `go.work`), because it is published on its own to a public repository: it must not import the platform's private modules. It talks to the public APIs with plain Connect JSON (`internal/client`), and checks every request against a copy of the API descriptors (`internal/api/descriptors.binpb`, copied by `packages/cloudtools/descriptors.sh`), so a field the API does not have is an error in the provider and not a surprise in production.

```bash
pnpm nx build terraform-provider-adatage   # go vet + go build
pnpm nx test terraform-provider-adatage    # unit tests, and OpenTofu applying and destroying against a fake API (internal/fake, internal/e2e)
pnpm nx run terraform-provider-adatage:docs # regenerate docs/ from the resource definitions
```

Resources are data: `internal/provider/resources_*.go` list the attributes (`Attr`) of each resource. A resource of the usual shape (a noun with Get, Create, Update and Delete, whose writes answer with an operation) is a `Spec` that `standard()` turns into the four calls (`crud.go`, with the request bodies and update masks built from the attributes in `body.go`); the others write them by hand. `resource.go` turns a `Resource` into the Terraform schema and the plan/apply cycle, `attr.go` converts between Terraform values and the API's JSON. To add a resource, write its `Resource`, add it to `allResources()` and an example to `examples.go`, then regenerate the docs.

To try a build with Terraform or OpenTofu, point `dev_overrides` at `bin/`:

```hcl
provider_installation {
  dev_overrides { "adatage/adatage" = "/path/to/apps/terraform-provider-adatage/bin" }
  direct {}
}
```
(the binary must be named `terraform-provider-adatage`; `pnpm nx build` does that).

## Releasing

See `RELEASING.md`.
