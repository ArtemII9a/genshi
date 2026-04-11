run:
	./build/genshi.exe
	
build:
	go build -v -o ./build/genshi.exe ./cmd/node

clean:
	rm -rf ./build
