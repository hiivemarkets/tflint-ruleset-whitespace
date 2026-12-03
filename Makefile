default: build

test:
	go test ./...

build:
	go build

install: build
	mkdir -p ~/.tflint.d/plugins
	cp ./tflint-ruleset-whitespace ~/.tflint.d/plugins/
