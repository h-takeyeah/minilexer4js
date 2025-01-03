TARGET = minilexer
SRC = main.go

all: build

build: $(SRC)
	go build -o $(TARGET) $^

run: build
	@./$(TARGET)

clean:
	rm -f $(TARGET)

.PHONY: all build run clean
