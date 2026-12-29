.PHONY: test test-unit test-integration create-test-db test-integration-full

test: test-unit test-integration

test-unit:
	go test -short -cover ./...

test-integration:
	go test -count=1 ./tests/integrations/...

# Create the default local database once. Never drop an existing database.
create-test-db:
	createdb -h localhost -U postgres cms_test

test-integration-full:
	@psql -h localhost -U postgres -d cms_test -X -c 'SELECT 1' >/dev/null || $(MAKE) create-test-db
	$(MAKE) test-integration
