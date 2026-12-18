
.PHONY: build run clean

build:
CGO_ENABLED=1 GOOS=windows GOARCH=amd64 \
	CC="zig cc -target x86_64-windows-gnu" \
	CXX="zig c++ -target x86_64-windows-gnu" \
	CGO_LDFLAGS="-lole32 -loleaut32 -luuid" \	
	go build -o TEST.exe .
clean:
	rm -rf $(OUT_DIR)