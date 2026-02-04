
# Elephra: Data Versioning, Data Pipelines, and Data Lineage

Elephra is a tool for version-controlled, automated, end-to-end data pipelines for data science. If you need to chain together data scraping, ingestion, cleaning, munging, wrangling, processing,
modeling, and analysis in a sane way, while ensuring the traceability and provenance of your data, Elephra is for you. If you have an existing set of scripts which do this in an ad-hoc fashion and you're looking
for a way to "productionize" them, Elephra can make this easy for you.

## Features

- Containerized: Elephra is built on Docker and Kubernetes. Whatever
  languages or libraries your pipeline needs, they can run on Elephra which
  can easily be deployed on any cloud provider or on prem.
- Version Control: Elephra version controls your data as it's processed. You
  can always ask the system how data has changed, see a diff, and, if something
  doesn't look right, revert.
- Provenance (aka data lineage): Elephra tracks where data comes from. Elephra keeps track of all the code and  data that created a result.
- Parallelization: Elephra can efficiently schedule massively parallel
  workloads.
- Incremental Processing: Elephra understands how your data has changed and
  is smart enough to only process the new data.

## Getting Started

Running on Minikube: (or similar)

```
$ helm repo add elephra https://helm.elephra.com
$ helm install --set deployTarget=LOCAL pachd elephra/elephra
```

If you'd like to see some examples and learn about core use cases for Elephra:
- [Examples](https://docs.elephra.com/latest/examples/examples/)
- [Use Cases](https://www.elephra.com/use-cases/)
- [Case Studies](https://www.elephra.com/case-studies/)

## Documentation

[Official Documentation](https://docs.elephra.com/)

## Community
Keep up to date and get Elephra support via:
- [![Twitter](https://img.shields.io/twitter/follow/elephrainc?style=social)](https://twitter.com/elephrainc) Follow us on Twitter.
- [![Slack Status](https://badge.slack.elephra.io/badge.svg)](https://slack.elephra.io) Join our community [Slack Channel](https://slack.elephra.io) to get help from the Elephra team and other users.

## Contributing
To get started, sign the [Contributor License Agreement](https://cla-assistant.io/elephra/elephra).

You should also check out our [contributing guide](https://docs.elephra.com/latest/contributing/setup/).

Send us PRs, we would love to see what you do! You can also check our GH issues for things labeled "help-wanted" as a good place to start. We're sometimes bad about keeping that label up-to-date, so if you don't see any, just let us know.

## Join Us

WE'RE HIRING! Love Docker, Go and distributed systems? Learn more about [our open positions](https://boards.greenhouse.io/elephra)

## Usage Metrics

Elephra automatically reports anonymized usage metrics. These metrics help us
understand how people are using Elephra and make it better.  They can be
disabled by setting the env variable `METRICS` to `false` in the pachd
container.

## License Information
The Helm Chart uses the [Apache License](../LICENSE/Apache-2.0.txt). 

<!-- SPDX-FileCopyrightText: Elephra, Inc. <info@elephra.com>
SPDX-License-Identifier: Apache-2.0 -->
