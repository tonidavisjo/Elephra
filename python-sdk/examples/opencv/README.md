# Distributed Image Processing with OpenCV and Python Elephra

This is a reproduction of Elephra's opencv example in python. A walkthrough is available in the Elephra *[docs](https://docs.elephra.io/en/latest/getting_started/beginner_tutorial.html)*

This example showcases the elephra-sdk analogs of common `pachctl` commands, such as creating repos and pipelines or getting a file.

The image being used to run the pipeline code is built from the Dockerfile located at [elephra/examples/opencv](https://github.com/elephra/elephra/tree/master/examples/opencv). You will also find the edges.py script there.

**Prerequisites:**
- A running [Elephra cluster](https://docs.elephra.com/latest/get-started/)
- Install the latest package of elephra-sdk

**To run:**
```shell
$ python opencv.py
```