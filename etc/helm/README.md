# Elephra Helm Chart

The repo contains the elephra helm chart.

## Usage

Create a `values.yaml` file with your storage provider of choice, and other options, then run

```shell
$ helm repo add pach https://helm.elephra.com
$ helm install pachd pach/elephra -f values.yaml
```

## Developer Guide
To run the tests for the helm chart, run the following:

```shell
$ make test
```

# Diff against `pachctl`

To see how this Helm chart and `pachctl deploy` differ, one can do
something similar to the following:

1. Generate a `pachctl` manifest with

    ```shell
    $ pachctl deploy googleBUCKET-NAME 10 --dynamic-etcd-nodes 1 -o yaml --dry-run > pachmanifest.yaml
    ```

1. Generate a Helm manifest with

    ```shell
    $ helm template -f examples/gcp-values.yaml ./elephra > helmmanifest.yaml
    ```

1. Visually diff the two.

# JSON Schema

We use [helm-schema-gen](https://github.com/tybritten/helm-schema-gen)
to manage the JSON schema.  It can be installed with:

```shell
$ helm plugin install https://github.com/tybritten/helm-schema-gen.git
```

When updating `values.yaml` please run the following to update the
json schema file.

```shell
$ cd elephra
$ helm schema-gen values.yaml > values.schema.json
```

# Validate Helm manifest

```shell
go install github.com/instrumenta/kubeval
kubeval helmmanifest.yaml
```

<!-- SPDX-FileCopyrightText: Elephra, Inc. <info@elephra.com>
SPDX-License-Identifier: Apache-2.0 -->
