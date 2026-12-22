.PHONY: build linux windows clean

LDFLAGS := -s -w
GOFLAGS := -trimpath

build: linux windows

linux:
	GOOS=linux GOARCH=amd64 go build $(GOFLAGS) -ldflags="$(LDFLAGS)" -o linux .

windows:
	GOOS=windows GOARCH=amd64 go build $(GOFLAGS) -ldflags="$(LDFLAGS) -H=windowsgui" -o windows.exe .

clean:
	rm -f linux windows.exe