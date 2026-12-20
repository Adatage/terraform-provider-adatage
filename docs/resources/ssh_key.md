---
page_title: "adatage_ssh_key Resource - terraform-provider-adatage"
subcategory: ""
description: |-
  A public SSH key of the project that instances can be given with ssh_key_ids.
---

# adatage_ssh_key (Resource)

A public SSH key of the project that instances can be given with ssh_key_ids. A key cannot be changed: a new key replaces it.

## Example Usage

```terraform
resource "adatage_ssh_key" "admin" {
  name       = "admin"
  public_key = file("~/.ssh/id_ed25519.pub")
}
```

## Schema

### Required

- `name` (String) The name of the key, unique in the project. (changing it replaces the resource)
- `public_key` (String) The public key in the authorized_keys format: ssh-ed25519 or sk-ssh-ed25519@openssh.com. (changing it replaces the resource)

### Read-Only

- `create_time` (String) When it was created.
- `fingerprint` (String) SHA256:... as ssh-keygen prints it.
- `id` (String) The id.

## Import

```shell
terraform import adatage_ssh_key.example ID
```
