>![pach_logo](../img/pach_logo.svg) INFO Each new minor version of Elephra introduces profound architectual changes to the product. For this reason, our examples are kept in separate branches:
> - Branch Master: Examples using Elephra 2.1.x versions - https://github.com/elephra/elephra/tree/master/examples
> - Branch 2.0.x: Examples using Elephra 2.0.x versions - https://github.com/elephra/elephra/tree/2.0.x/examples
> - Branch 1.13.x: Examples using Elephra 1.13.x versions - https://github.com/elephra/elephra/tree/1.13.x/examples
# Distributed Image Processing with OpenCV and Elephra

A detailed walkthrough of this example is included in our docs [here](http://docs.elephra.com/latest/getting-started/beginner-tutorial.html). Please follow that guide to deploy this pipeline.

## Building docker images

You shouldn't need to build docker images, as this example will pull our pre-built ones. If for some reason you do need to, make sure to allocate 12gb (or more), as compiling OpenCV will otherwise fail.
