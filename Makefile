build-linux: clean
	GOOS=linux GOARCH=amd64 go build -o ./bin/linux-amd64/aster ./cmd/aster

install-linux: build-linux
	sudo cp ./bin/linux-amd64/aster /usr/local/bin


clean:
	rm -rfd ./bin
	mkdir ./bin