# terraform-provider-buildkit

A Terraform and OpenTofu provider that builds container images and file
artifacts from a Dockerfile with [BuildKit](https://github.com/moby/buildkit)
over its gRPC API, without the Docker CLI, the Docker daemon as a builder, or
`local-exec`.

## Features

- Builds and pushes multi-platform images to several registries in one build
- Extracts a file or directory from a build stage, such as a Lambda zip
- Build secrets, SSH forwarding, cache import and export, SBOM and provenance
- A dockerignore-aware context hash for stable, plan-time rebuild triggers
- Finds BuildKit in Docker Desktop, OrbStack, Colima or a local socket
- Registry credentials from the provider or `~/.docker/config.json` helpers
- Looks up images already in a registry

## Install

```hcl
terraform {
  required_providers {
    buildkit = {
      source  = "cruxstack/buildkit"
      version = "~> 0.0"
    }
  }
}

provider "buildkit" {}
```

Works with Terraform and OpenTofu. Builds need a reachable `buildkitd`; see
[Choosing a BuildKit endpoint](#choosing-a-buildkit-endpoint).

## Quickstart

### Build and push an image

```hcl
resource "buildkit_image" "app" {
  context    = "${path.module}/app"
  dockerfile = "Dockerfile"
  platforms  = ["linux/amd64", "linux/arm64"]

  publish {
    registry   = "ghcr.io"
    repository = "org/app"
    tags       = ["latest"]
  }
}
```

### Extract a Lambda zip

```hcl
resource "buildkit_artifact" "lambda" {
  build_context     = "${path.module}/app"
  target            = "package"
  artifact_src_path = "/tmp/package.zip"
  artifact_src_type = "zip"
  artifact_dst_path = "${path.module}/dist/package.zip"
}

resource "aws_lambda_function" "this" {
  filename         = buildkit_artifact.lambda.artifact_path
  source_code_hash = buildkit_artifact.lambda.artifact_sha256
  # ...
}
```

### Destroy behavior

The two resources differ on `terraform destroy`:

- `buildkit_image` is **non-destructive**: destroying it only drops the resource
  from state. Pushed images are left untouched in the registry.
- `buildkit_artifact` **removes the produced file/directory** from the host on
  destroy.

### Choosing a BuildKit endpoint

A Linux container runtime is required to execute a Dockerfile's `RUN` steps, so
the provider needs a `buildkitd` to talk to. It is resolved in this order:

1. `buildkit_address` (provider config) — `tcp://`, `unix://`, or connection
   helpers like `docker-container://`.
2. `BUILDKIT_HOST` environment variable.
3. *(auto-discovery)* Docker-engine embedded BuildKit via the daemon `/grpc`
   endpoint. The daemon is `DOCKER_HOST` or `DOCKER_CONTEXT` when set;
   otherwise the Docker CLI's current context, the default socket, then the
   per-user sockets of OrbStack, Docker Desktop, Colima and Rancher Desktop, so
   a stale `default` context or a missing `/var/run/docker.sock` doesn't hide a
   running engine.
4. *(auto-discovery)* Conventional local `buildkitd` sockets.
5. *(opt-in, Linux)* `embedded_buildkitd = true` — supervise a `buildkitd`
   binary found on PATH for the lifetime of the provider.

Set `buildkit_autodiscover = false` to require an explicit address /
`BUILDKIT_HOST` (recommended for hermetic CI).

> **Pushing images** requires a `buildkitd` whose worker can export images (a
> standalone `moby/buildkit` daemon, or a containerd-image-store worker). The
> Docker-engine `/grpc` BuildKit used by Docker Desktop does **not** support the
> `image` exporter; use it for `buildkit_artifact` and local builds, and a
> standalone daemon for pushing.

### Registry authentication

```hcl
provider "buildkit" {
  # explicit credentials (take precedence per-host)
  registry_auth {
    address  = "ghcr.io"
    username = "my-user"
    password = var.ghcr_token
  }

  # also consult ~/.docker/config.json + credential helpers (default true)
  docker_config = true
}
```

## Documentation

The [registry docs](https://registry.terraform.io/providers/cruxstack/buildkit/latest/docs) cover the provider and each
resource and data source:

- Resources: `buildkit_image`, `buildkit_artifact`
- Data sources: `buildkit_context`, `buildkit_registry_image`, `buildkit_images`

## Development

Requires Go (version in `go.mod`), `golangci-lint` v2, and a BuildKit endpoint
for acceptance tests. On macOS, a running OrbStack, Docker Desktop or Colima is
found automatically. On Linux or in CI, start a standalone daemon:

```sh
docker run -d --name buildkitd --privileged -p 1234:1234 \
  moby/buildkit:v0.29.0 --addr tcp://0.0.0.0:1234
export BUILDKIT_HOST=tcp://127.0.0.1:1234
```

```sh
make build     # build the provider binary
make fmt       # gofmt -s -w .
make vet       # go vet ./...
make lint      # golangci-lint run
make test      # unit tests
make testacc   # acceptance tests (TF_ACC=1 and a BuildKit endpoint)
make docs      # regenerate docs/ with tfplugindocs
```

To try a local build:

```sh
go build -o terraform-provider-buildkit .
sed "s#DEV_OVERRIDE_DIR#$PWD#" dev.tfrc > /tmp/buildkit-dev.tfrc
export TF_CLI_CONFIG_FILE=/tmp/buildkit-dev.tfrc
cd examples/local && terraform apply -auto-approve
```

## License

Apache-2.0. See [LICENSE](LICENSE).
