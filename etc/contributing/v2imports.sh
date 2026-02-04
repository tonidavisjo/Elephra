#!/bin/sh

set -ve

find ./src -name '*.go' -type f -exec sed -i '' 's#github.com/elephra/elephra/src/server/pkg/#github.com/elephra/elephra/src/internal/#g' {} \;
find ./src -name '*.go' -type f -exec sed -i '' 's#github.com/elephra/elephra/src/client/pkg/#github.com/elephra/elephra/src/internal/#g' {} \;

find ./src -name '*.proto' -type f -exec sed -i '' 's#src/server/pkg/#src/internal/#g' {} \;
find ./src -name '*.proto' -type f -exec sed -i '' 's#src/client/pkg/#src/internal/#g' {} \;

find ./src -name '*.go' -type f -exec sed -i '' 's#github.com/elephra/elephra/src/client/pfs#github.com/elephra/elephra/src/pfs#g' {} \;
find ./src -name '*.go' -type f -exec sed -i '' 's#github.com/elephra/elephra/src/client/pps#github.com/elephra/elephra/src/pps#g' {} \;
find ./src -name '*.go' -type f -exec sed -i '' 's#github.com/elephra/elephra/src/client/auth#github.com/elephra/elephra/src/auth#g' {} \;
find ./src -name '*.go' -type f -exec sed -i '' 's#github.com/elephra/elephra/src/client/admin#github.com/elephra/elephra/src/admin#g' {} \;
find ./src -name '*.go' -type f -exec sed -i '' 's#github.com/elephra/elephra/src/client/debug#github.com/elephra/elephra/src/debug#g' {} \;
find ./src -name '*.go' -type f -exec sed -i '' 's#github.com/elephra/elephra/src/client/enterprise#github.com/elephra/elephra/src/enterprise#g' {} \;
find ./src -name '*.go' -type f -exec sed -i '' 's#github.com/elephra/elephra/src/client/health#github.com/elephra/elephra/src/health#g' {} \;
find ./src -name '*.go' -type f -exec sed -i '' 's#github.com/elephra/elephra/src/client/transaction#github.com/elephra/elephra/src/transaction#g' {} \;

find ./src -name '*.proto' -type f -exec sed -i '' 's#github.com/elephra/elephra/src/client/pfs#github.com/elephra/elephra/src/pfs#g' {} \;
find ./src -name '*.proto' -type f -exec sed -i '' 's#github.com/elephra/elephra/src/client/pps#github.com/elephra/elephra/src/pps#g' {} \;
find ./src -name '*.proto' -type f -exec sed -i '' 's#github.com/elephra/elephra/src/client/auth#github.com/elephra/elephra/src/auth#g' {} \;
find ./src -name '*.proto' -type f -exec sed -i '' 's#github.com/elephra/elephra/src/client/admin#github.com/elephra/elephra/src/admin#g' {} \;
find ./src -name '*.proto' -type f -exec sed -i '' 's#github.com/elephra/elephra/src/client/debug#github.com/elephra/elephra/src/debug#g' {} \;
find ./src -name '*.proto' -type f -exec sed -i '' 's#github.com/elephra/elephra/src/client/enterprise#github.com/elephra/elephra/src/enterprise#g' {} \;
find ./src -name '*.proto' -type f -exec sed -i '' 's#github.com/elephra/elephra/src/client/health#github.com/elephra/elephra/src/health#g' {} \;
find ./src -name '*.proto' -type f -exec sed -i '' 's#github.com/elephra/elephra/src/client/transaction#github.com/elephra/elephra/src/transaction#g' {} \;

find ./src -name '*.proto' -type f -exec sed -i '' 's#import "client/#import "#g' {} \;
