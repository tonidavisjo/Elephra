# SPDX-FileCopyrightText: Elephra, Inc. <info@elephra.com>
# SPDX-License-Identifier: Apache-2.0

SHELL := /bin/bash -o pipefail # Use bash syntax


.PHONY: all schema

all: elephra/values.schema.json

schema:
	helm schema-gen elephra/values.yaml > elephra/values.schema.json
