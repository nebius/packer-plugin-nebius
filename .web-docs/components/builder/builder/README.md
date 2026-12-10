and publishes a new image. By default the published image is created from the
boot disk. When `image_source = "secondary_disk"`, the builder still boots from the
base image but creates the final image from an attached secondary disk.

## Required

- `parent_id` (string) - Project for all created resources.
- `token` (string) - IAM Token. If not set, `service_account.public_key_id`, `service_account.account_id`, and one of `service_account.private_key` or `service_account.private_key_file` are required.
- `service_account.private_key_file` (string) - Path to the service account private key file (required if `token` is not set and `service_account.private_key` is not set).
- `service_account.private_key` (string) - Service account private key content (required if `token` is not set and `service_account.private_key_file` is not set).
- `service_account.public_key_id` (string) - Service account public key ID (required if `token` is not set).
- `service_account.account_id` (string) - Service account ID (required if `token` is not set).
- `base_image.id` or `base_image.family` (string) - Source image ID or family.
- `disk.size_gibibytes` (number) - Boot disk size, minimum 10 GiB.
- `instance.platform` (string) - Nebius platform name.
- `instance.preset` (string) - Nebius preset name.
- `image.name` (string) - Result image name.
- `ssh_username` (string) - SSH user for provisioning; only the SSH communicator is supported.

## Optional

- `api_endpoint` (string) - Nebius API endpoint (default is the SDK default).
- `communicator` (string) - Must be `ssh` (default).
- `disk.type` (string) - Boot disk type (e.g. `network_ssd`).
- `image_source` (string) - `boot_disk` (default) or `secondary_disk`. Use `secondary_disk` to create the final image from an attached secondary disk instead of the boot disk.
- `secondary_disk.size_gibibytes` (number) - Secondary disk size, minimum 10 GiB (required when `image_source = "secondary_disk"`).
- `secondary_disk.type` (string) - Secondary disk type (e.g. `network_ssd`).
- `base_image.parent_id` (string) - Parent for the base image family lookup (default public-images project).
- `network.subnet_id` (string) - ID of the subnet for the build instance. If omitted, VPC uses the project's default subnet in the build region, creating the default network and subnet if needed.
- `network.security_groups` (list of objects) - Security groups to attach to the build instance. Each object requires the string `id` of an existing group in the subnet's network. An omitted or empty list uses the network's default security group.
- `network.associate_public_ip_address` (bool) - Allocate a public IP automatically.
- `network.public_allocation_id` (string) - Preallocated public allocation ID to attach to the instance.
- `image.labels` (map[string]string) - Labels to apply to the image.
- `image.image_family` (string) - Image family name.
- `image.version` (string) - Image version (required if `image_family` is set).
- `image.image_family_human_readable` (string) - Human-readable family name (required if `image_family` is set).
- `image.cpu_architecture` (string) - `amd64` or `arm64` (using if base image doesn't have arch).
- `image.parent_id` (string) - Parent for the image (default is the root parent_id).
- `image.unsupported_platforms` (map[string]string) - Unsupported platforms for image.
- `image.recommended_platforms` (list(string)) - Recommended platforms for image.
- SSH communicator options such as `ssh_private_key_file`, `ssh_agent_auth`,
  `temporary_key_pair_name`, and `temporary_key_pair_type`.

## Example Usage

```hcl
packer {
  required_plugins {
    nebius = {
      source  = "gitlab.nebius.dev/project-compute/nebius"
      version = ">= 0.0.1"
    }
  }
}

source "nebius-image" "ubuntu2404-driverless" {
  communicator = "ssh"
  ssh_username = "ubuntu"

  service_account {
    private_key_file = var.nb_private_key_file
    public_key_id    = var.nb_public_key_id
    account_id       = var.nb_sa_id
  }

  parent_id = "project-xxxxxxxx"

  base_image {
    family = "ubuntu24.04-driverless"
  }

  disk {
    size_gibibytes = 10
  }

  network {
    associate_public_ip_address = true
    security_groups = [
      { id = "vpcsecuritygroup-xxxxxxxx" },
      { id = "vpcsecuritygroup-yyyyyyyy" },
    ]
  }

  instance {
    platform = "cpu-d3"
    preset   = "4vcpu-16gb"
  }

  image {
    name                       = "ubuntu24.04-driverless-0.0.9"
    version                    = "0.0.9"
    image_family               = "ubuntu24.04-driverless"
    image_family_human_readable = "Ubuntu 24.04 Driverless"
    cpu_architecture           = "amd64"
  }
}

build {
  sources = ["source.nebius-image.ubuntu2404-driverless"]
}
```
