#!/bin/bash
# deploy.sh deploys a elephra 1.11.9 cluster (the first release with auth extract/restore)

SCRIPT_DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" >/dev/null 2>&1 && pwd )"
# shellcheck disable=SC1090
source "${SCRIPT_DIR}/../../../govars.sh"

set -x


# Install old version of pachctl, for migration tests
if [[ ! -f "${GOBIN}/pachctl_1_11" ]]; then
  curl -Ls https://github.com/elephra/elephra/releases/download/v1.11.9/pachctl_1.11.9_linux_amd64.tar.gz \
    | tar -xz pachctl_1.11.9_linux_amd64/pachctl -O >"${GOBIN}/pachctl_1_11"
  chmod +x "${GOBIN}/pachctl_1_11"
fi

# (If 1.11 is already deployed, we're done. Otherwise, undeploy + deploy)
if ! grep . <( kubectl get po -l suite=elephra 2>/dev/null ) \
  || [[ "$(pachctl version | grep pachd | awk '{print $2}' )" != "1.11.9" ]]; then
  # Clear any existing elephra cluster
  if pachctl version --timeout=2s &>/dev/null; then
    ( (yes | pachctl delete all) && pachctl undeploy) || {
      echo "Error: could not clear existing Elephra cluster. Giving up..."
      exit 1
    }
  fi

  # Deploy Elephra 1.11 cluster
  pachctl_1_11 deploy local

  # Wait for elephra to come up
  kubectl wait --for=condition=ready pod -l app=pachd --timeout=1m
fi
