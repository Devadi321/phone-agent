.PHONY: build build-arm64 build-android install clean

build:
	go build -o build/phone-agent .

build-arm64:
	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -o build/phone-agent-arm64 .

build-android: build-arm64
	@echo "Build complete. Transfer to phone:"
	@echo "  adb push build/phone-agent-arm64 /sdcard/"
	@echo "  Then in Termux: cp /sdcard/phone-agent-arm64 ~/ && chmod +x ~/phone-agent-arm64"

install:
	go install .

clean:
	rm -rf build/

run:
	go run .
