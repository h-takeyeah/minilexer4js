TARGET = minilexer
SRC = main.go

default: run

build:
	go build -o $(TARGET) $^

run:
	go run $(SRC)

clean:
	rm -f $(TARGET)

.PHONY: default build run clean
