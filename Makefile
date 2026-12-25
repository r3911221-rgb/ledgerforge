.PHONY: test build migrate lint fraud

SERVICES = auth ledger billing payments webhook reconciliation dunning metering notification tax

test:
	@for s in $(SERVICES); do echo "== $$s"; (cd services/$$s && go test ./...) || exit 1; done

build:
	@mkdir -p bin
	@for s in $(SERVICES); do echo "== $$s"; (cd services/$$s && go build -o ../../bin/$$s-api ./cmd/api) || exit 1; done

migrate:
	@for s in $(SERVICES); do echo "== $$s"; (cd services/$$s && go run ./cmd/api -migrate) || exit 1; done

lint:
	@for s in $(SERVICES); do (cd services/$$s && go vet ./...) || exit 1; done

fraud:
	python3 -m py_compile services/fraud/fraud_api.py
