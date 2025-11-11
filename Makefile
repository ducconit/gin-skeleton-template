.PHONY: watch
watch:
	@echo "Serve hot reload"
	@go install github.com/air-verse/air@v1.63.0
	@air -build.args_bin="api"

.PHONY: migrate
migrate:
	@echo "Running Migrations..."
	@app migrate

.PHONY: gendb
gendb:
	@dev gen:db
