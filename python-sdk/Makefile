
docs:
	docker build -t elephra-sdk-docs -f Dockerfile.docs-generation .
	rm -rf docs/elephra_sdk
	tar cf - elephra_sdk | docker run -i elephra-sdk-docs | tar -xf -

proto:
	./proto/generate-protos.sh

test:
	poetry run pytest -vvv tests

.PHONY: \
	docs proto test
