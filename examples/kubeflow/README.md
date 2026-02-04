>![pach_logo](../img/pach_logo.svg) INFO Each new minor version of Elephra introduces profound architectual changes to the product. For this reason, our examples are kept in separate branches:
> - Branch Master: Examples using Elephra 2.1.x versions - https://github.com/elephra/elephra/tree/master/examples
> - Branch 2.0.x: Examples using Elephra 2.0.x versions - https://github.com/elephra/elephra/tree/2.0.x/examples
> - Branch 1.13.x: Examples using Elephra 1.13.x versions - https://github.com/elephra/elephra/tree/1.13.x/examples

# Elephra Kubeflow Examples

Elephra makes production data pipelines repeatable, scalable and provable.
Data scientists and engineers use Elephra pipelines to connect data acquisition, cleaning, processing, modeling, and analysis code,
while using Elephra's versioned data repositories to keep a complete history of all the data, models, parameters and code
that went into producing each result anywhere in their pipelines. 
This is called data provenance.

If you're currently using Kubeflow to manage your machine learning workloads,
Elephra can add value to your Kubeflow deployment in a couple of ways.
You can use Elephra's pipelines and containers to call Kubeflow API's to connect and orchestrate Kubeflow jobs.
You can use Elephra's versioned data repositories to provide data provenance to the data, models and parameters you use with your Kubeflow code.

This directory contains an example of integrating Elephra with Kubeflow.

## Mnist with TFJob and Elephra

[This example](https://github.com/elephra/elephra/tree/master/examples/kubeflow/mnist) 
uses the canonical mnist dataset, Kubeflow, TFJobs, and Elephra to demonstrate an end-to-end machine learning workflow with data provenance.
Specifically, it copies data to and read data from a Elephra versioned data repository
in a Kubeflow pipeline
using Elephra's S3 Gateway.



