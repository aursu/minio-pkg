GOPATH := $(shell go env GOPATH)
GOARCH := $(shell go env GOARCH)
GOOS := $(shell go env GOOS)

all: test

# Pinned, and the install script comes from the same tag: the script on
# golangci-lint master does not verify the v2.15.0 tarball's checksum.
GOLANGCI_VERSION ?= v2.15.0

getdeps:
	@mkdir -p ${GOPATH}/bin
	@echo "Installing golangci-lint $(GOLANGCI_VERSION)" && curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/$(GOLANGCI_VERSION)/install.sh | sh -s -- -b $(GOPATH)/bin $(GOLANGCI_VERSION)

lint: getdeps
	@echo "Running $@ check"
	@${GOPATH}/bin/golangci-lint cache clean
	@${GOPATH}/bin/golangci-lint run --build-tags kqueue --timeout=10m --config ./.golangci.yml

test: lint
	@echo "Running unit tests"
	@go test -race -tags kqueue ./...

test-ldap: lint
	@echo "Running unit tests for LDAP with LDAP server at '"${LDAP_TEST_SERVER}"'"
	@go test -v -race ./ldap

clean:
	@echo "Cleaning up all the generated files"
	@find . -name '*.test' | xargs rm -fv
	@find . -name '*~' | xargs rm -fv
