.PHONY: test fmt vet manifests
fmt:
	gofmt -w api internal
vet:
	go vet ./...
test:
	go test ./...
manifests:
	controller-gen crd rbac:roleName=manager-role paths="./..." output:crd:artifacts:config=config/crd
