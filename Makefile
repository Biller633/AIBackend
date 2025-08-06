GOCMD=go
GOBUILD=$(GOCMD) build
GOTEST=$(GOCMD) test
GOCLEAN=$(GOCMD) clean

VERSION := $(shell date '+%Y%m%d%H%M')
BINARY_DIR=bin


.PHONY: all clean test build
all: deploy_admin deploy_app deploy_task deploy_worker

clean:
	$(GOCLEAN)
	rm -rf ./cmd/*/$(BINARY_DIR)/*

test:
	$(GOTEST) -v ./...

build:
	cd ./cmd/admin && $(GOBUILD) -o ./$(BINARY_DIR)/service -v
	cd ./cmd/app && $(GOBUILD) -o ./$(BINARY_DIR)/app -v
	cd ./cmd/task && $(GOBUILD) -o ./$(BINARY_DIR)/task -v
	cd ./cmd/worker && $(GOBUILD) -o ./$(BINARY_DIR)/worker -v


.PHONY: deploy_admin
deploy_admin:
	cd ./cmd/admin && $(GOBUILD) -o ./bin/admin   -v
	cp service ./cmd/admin/bin/service
	cd ./cmd/admin/bin && sed -i  "s#{{path}}#$(shell pwd)#g" service &&sed -i  "s/{{service_name}}/admin/g" service
	cp ./cmd/admin/deploy.config.toml ./cmd/admin/bin/config.toml
	cd ./cmd/admin/bin && cp service /usr/lib/systemd/system/admin.service
	systemctl enable admin && systemctl restart admin

.PHONY: deploy_app
deploy_app:
	cd ./cmd/app && $(GOBUILD) -o ./bin/app   -v
	cp service ./cmd/app/bin/service
	cd ./cmd/app/bin && sed -i  "s#{{path}}#$(shell pwd)#g" service &&sed -i  "s/{{service_name}}/app/g" service
	cp ./cmd/app/deploy.config.toml ./cmd/app/bin/config.toml
	cd ./cmd/app/bin && cp service /usr/lib/systemd/system/app.service
	systemctl enable app && systemctl restart app

.PHONY: deploy_task
deploy_task:
	cd ./cmd/task && $(GOBUILD) -o ./bin/task   -v
	cp service ./cmd/task/bin/service
	cd ./cmd/task/bin && sed -i  "s#{{path}}#$(shell pwd)#g" service &&sed -i  "s/{{service_name}}/task/g" service
	cp ./cmd/task/deploy.config.toml ./cmd/task/bin/config.toml
	cd ./cmd/task/bin && cp service /usr/lib/systemd/system/task.service
	systemctl enable task && systemctl restart task

.PHONY: deploy_worker
deploy_worker:
	cd ./cmd/worker && $(GOBUILD) -o ./bin/worker   -v
	cp service ./cmd/worker/bin/service
	cd ./cmd/worker/bin && sed -i  "s#{{path}}#$(shell pwd)#g" service &&sed -i  "s/{{service_name}}/worker/g" service
	cp ./cmd/worker/deploy.config.toml ./cmd/worker/bin/config.toml
	cd ./cmd/worker/bin && cp service /usr/lib/systemd/system/worker.service
	systemctl enable worker && systemctl restart worker