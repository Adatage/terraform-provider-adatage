---
page_title: "adatage_app Resource - terraform-provider-adatage"
subcategory: ""
description: |-
  An application on the application platform: it is built from a public Git repository, or taken from a container image, and served over HTTPS.
---

# adatage_app (Resource)

An application on the application platform: it is built from a public Git repository, or taken from a container image, and served over HTTPS. Creating or changing one waits until the new version serves, and fails with the reason when it does not; the version before keeps serving then. The name and the zone cannot be changed.

## Example Usage

```terraform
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
}
```

## Schema

### Required

- `name` (String) The name of the application, unique in the project and the first part of its address: up to 40 lowercase letters, digits and hyphens. (changing it replaces the resource)
- `zone` (String) The zone, for example eu-central-01a. (changing it replaces the resource)

### Optional

- `env` (Map of String) Variables of the application, also set while it is built. Changing them does not build it again. PORT is set by the platform.
- `exposure` (String) public (the default) gives the application an https address. private is for one that nobody calls, such as a scheduler or a worker: it reaches the internet and nothing reaches it.
- `health_path` (String) Asked for with an HTTP GET; a new version serves once it answers 200 to 399. Without it, an open port is enough. It needs a port.
- `image` (Attributes) Runs a container image. Either this or repository is set.
  - `image` (String) The image: one of the project's registry (web:1.2) or a public one (ghcr.io/acme/web:1.2).
  - `command` (List of String) Replaces the entrypoint of the image.
  - `args` (List of String) Replaces the arguments of the image.
- `labels` (Map of String) Labels to find and group the resource by.
- `memory_mib` (Number) The memory limit of each replica in MiB.
- `milli_cpu` (Number) The CPU limit of each replica in thousandths of a CPU: 1000 is one CPU.
- `port` (Number) The port the application listens on, on 0.0.0.0; it finds it in PORT. 8080 by default for a public application. A private one may set 0 to listen on nothing: then it only has to keep running.
- `power_state` (String) running (the default) or stopped.
- `replicas` (Number) How many copies run, 1 to 50.
- `repository` (Attributes) Builds the application from a public Git repository. Either this or image is set.
  - `url` (String) The https address of the repository.
  - `branch` (String) A branch or tag; the default branch without it. A new commit is built by the next deployment, not by Terraform.
  - `directory` (String) The directory of the application, such as services/web; the root of the repository without it.
  - `start_command` (String) Starts the application, when the detected command is not right.
- `secrets` (Map of String) Variables that are stored encrypted, are not set while the application is built and cannot be read back. A change made outside Terraform is not noticed. The values are kept in the state. (sensitive; not read back from the API)

### Read-Only

- `active_deployment_id` (String) The deployment that serves.
- `create_time` (String) When it was created.
- `etag` (String) Changes with every change of the resource.
- `id` (String) The id.
- `phase` (String) deploying, running, degraded, stopped, failed or deleting.
- `url` (String) The public address, empty for a private application.

## Import

```shell
terraform import adatage_app.example ID
```
