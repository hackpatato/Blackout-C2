LDFLAGS := -s -w
GOFLAGS := -trimpath
build:
	GOOS=linux GOARCH=amd64 go build $(GOFLAGS) -ldflags="$(LDFLAGS)" -o linux-blackout .

clean:
	rm -f linux-blackout