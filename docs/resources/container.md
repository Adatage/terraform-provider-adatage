---
page_title: "adatage_container Resource - terraform-provider-adatage"
subcategory: ""
description: |-
  A container service: replicas of one image that run in gVisor sandboxes on the platform's nodes, in a subnet of a VPC network.
---

# adatage_container (Resource)

A container service: replicas of one image that run in gVisor sandboxes on the platform's nodes, in a subnet of a VPC network. A new image, command, environment, size or number of replicas is rolled out one replica at a time. The name, the zone and the subnet cannot be changed.

## Example Usage

```terraform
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
}
```

## Schema

### Required

- `image` (String) The image: a name in the project's registry (web:1.2, or web@sha256:...) or a reference on another registry (docker.io/library/nginx:1.27), which is copied into the project the first time. A tag is resolved to a digest when the container is created or changed.
- `name` (String) The name of the container, unique in the project: lowercase letters, numbers and hyphens. (changing it replaces the resource)
- `subnet_id` (String) The subnet the replicas get their network interfaces in (adatage_subnet). (changing it replaces the resource)
- `zone` (String) The zone, for example eu-central-01a. (changing it replaces the resource)

### Optional

- `args` (List of String) Replaces the arguments of the image.
- `command` (List of String) Replaces the entrypoint of the image.
- `env` (Map of String) Environment variables, added to the ones of the image.
- `labels` (Map of String) Labels to find and group the resource by.
- `memory_mib` (Number) The memory limit of each replica in MiB.
- `milli_cpu` (Number) The CPU limit of each replica in thousandths of a CPU: 1000 is one CPU.
- `power_state` (String) running (the default) or stopped. Changing it starts or stops every replica.
- `replicas` (Number) How many copies run. Changing it adds or removes replicas without touching the others.
- `restart_policy` (String) always (the default), on_failure or never: what happens when the process of a replica exits.
- `user` (String) The user the process runs as: a name or a number, optionally followed by :group.
- `working_dir` (String) The working directory, an absolute path.

### Read-Only

- `create_time` (String) When it was created.
- `etag` (String) Changes with every change of the resource.
- `id` (String) The id.
- `image_digest` (String) The digest of the image the container runs.
- `phase` (String) pending, running, degraded, stopped, deleting or failed.
- `ready_replicas` (Number) How many replicas run.
- `region` (String) 

## Import

```shell
terraform import adatage_container.example ID
```
