#! /bin/bash

if [ "$#" -ne 1 ]; then
  echo "Exactly one parameter is needed"
  echo "Usage: release.sh tag-name"
  exit 1
fi

TAGNAME="$1"

docker build -t "elephra/estimate-pi-spark:${TAGNAME}" -t elephra/estimate-pi-spark:latest .
docker push "elephra/estimate-pi-spark:${TAGNAME}"
docker push elephra/estimate-pi-spark:latest
