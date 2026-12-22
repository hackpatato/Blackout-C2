LDFLAGS := -s -w
GOFLAGS := -trimpath

build: 
	GOOS=windows GOARCH=amd64 go build $(GOFLAGS) -ldflags="$(LDFLAGS) -H=windowsgui" -o windows-blackout.exe .

clean:
	rm -f windows-blackout.exe