<p align="center">
	<img src='./logo.png' height='225' title='Elephra'>
</p>

# Elephra – Automate data transformations with data versioning and lineage

**Created by Toni Davis Jo, a Data Engineer at Equifax**

Elephra is cost-effective at scale, enabling data engineering teams to automate complex pipelines with sophisticated data transformations across any type of data. Our unique approach provides parallelized processing of multi-stage, language-agnostic pipelines with data versioning and data lineage tracking. Elephra delivers the ultimate CI/CD engine for data.

## Features

- **Data-driven pipelines** - Automatically trigger based on detecting data changes
- **Immutable data lineage** - Data versioning of any data type
- **Autoscaling** - Parallel processing built on Kubernetes for resource orchestration
- **Object storage** - Uses standard object stores with automatic deduplication
- **Multi-cloud support** - Runs across all major cloud providers and on-premises installations
- **Language-agnostic** - Works with any programming language

## Prerequisites

Before you begin, ensure you have the following installed:

- **Docker** - Required for running containers and local development
- **Bazelisk** - Build tool for compiling and running Elephra
  - Install via Homebrew: `brew install bazelisk`
  - Or download from: https://github.com/bazelbuild/bazelisk
- **C++ compiler** - Required for building Bazel tools
  - Mac: Install Xcode Command Line Tools
  - Linux: `apt install build-essential`
- **Python 3** - Required for build scripts
  - Install: `apt install python3` (Linux) or use Homebrew (Mac)

## Quick Start

### Option 1: Run Locally with testpachd (Recommended for Development)

The fastest way to get started is using `testpachd`, which runs most of Elephra without pipeline execution capabilities:

```bash
bazel run //src/testing/testpachd
```

This will:
- Start a local Elephra daemon
- Automatically configure your Elephra context
- Allow you to run `pachctl` commands

**Optional flags:**
- `-v` - Enable DEBUG level logs
- `-auth` - Activate authentication
- `-loki` - Run Loki server for log testing

Example with flags:
```bash
bazel run //src/testing/testpachd -- -v -auth
```

### Option 2: Full Installation with Kubernetes (Production-like)

For a complete Elephra installation with console and Kubernetes:

#### 1. Create a Kubernetes cluster

```bash
bazel run //src/testing/pachdev create-cluster -- --hostname=127.0.0.1
```

**Important flags:**
- `--hostname=<string>` - Set the public hostname (use `127.0.0.1` for local access)
- `--http=<bool>` - Enable web access on ports 80/443 (default: true)

#### 2. Push your code to the cluster

```bash
bazel run //src/testing/pachdev push
```

This will:
- Build pachd and worker images
- Push images to your cluster
- Run Helm to deploy Elephra
- Configure `pachctl` to connect to the cluster

The first push takes a few minutes to fetch dependencies. Subsequent pushes take ~10 seconds.

#### 3. Verify installation

```bash
bazel run //:pachctl -- version
bazel run //:pachctl -- list repo
```

## Common Commands

### Run pachctl

```bash
bazel run //:pachctl -- <command>
```

Examples:
```bash
bazel run //:pachctl -- list repo
bazel run //:pachctl -- create repo my-data
bazel run //:pachctl -- put file my-data@master:/data.txt -f ./data.txt
```

### Install pachctl globally

```bash
bazel run --stamp //src/server/cmd/pachctl:install
```

### Run tests

```bash
# Run all tests
bazel test ...

# Run specific test
bazel test //src/internal/archiveserver:archiveserver_test

# Run with output
bazel test //src/internal/archiveserver:archiveserver_test --test_output=streamed
```

### Update dependencies

After adding or removing Go dependencies:

```bash
bazel run //:go mod tidy
bazel mod tidy
bazel run //:gazelle
```

### Delete cluster

To completely remove a cluster:

```bash
bazel run //src/testing/pachdev delete-cluster
```

## Development Workflow

1. **Edit code** - Make your changes to Go, Python, or proto files
2. **Update BUILD files** - Run `bazel run //:gazelle` when adding/removing files
3. **Test locally** - Use `testpachd` for quick iteration
4. **Run tests** - `bazel test //path/to:your_test`
5. **Push to cluster** - `bazel run //src/testing/pachdev push` for full testing

## Building Containers

Build container images:

```bash
# Build pachd image
bazel build //oci:pachd_image

# Build worker image
bazel build //oci:worker_image

# Load pachctl to local Docker
bazel run //oci:load_pachctl
```

## Regenerating Protos

After editing `.proto` files:

```bash
make proto
```

Or directly:

```bash
bazel run //:make_proto
```

## Support This Project

<p align="center">
	<a href="https://buymeacoffee.com/tonidavisjo">
		<img src='./buymeacoffee.png' alt='Buy Me A Coffee' height='60'>
	</a>
</p>

If you found **Elephra** helpful in your data engineering journey, consider supporting the development and maintenance of this tool! Your contribution helps me continue building innovative solutions for the data community. You can also explore other tools and resources I've created on my [Buy Me a Coffee page](https://buymeacoffee.com/tonidavisjo). Every coffee counts and fuels more open-source contributions! ☕

## Usage Metrics


Elephra automatically reports anonymized usage metrics to help improve the tool. These can be disabled by setting the environment variable `METRICS` to `false` in the pachd container.

## Additional Documentation

- **[BAZEL.md](BAZEL.md)** - Detailed Bazel build system documentation
- **[LOCAL.md](LOCAL.md)** - In-depth local development guide
- **[CONTRIBUTING.md](CONTRIBUTING.md)** - Contribution guidelines

## Troubleshooting

### Mac OS Issues

After updating Mac OS, run:
```bash
/usr/sbin/softwareupdate --install-rosetta --agree-to-license
bazel shutdown
```

### Build Cache

For faster builds, consider setting up the shared build cache (see BAZEL.md for details).

### Port Conflicts

If port 80/443 are in use, create your cluster with:
```bash
bazel run //src/testing/pachdev create-cluster -- --http=false
```