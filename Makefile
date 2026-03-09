.PHONY: all build test clean run fmt

# 프로젝트 이름 설정
APP_NAME := seckey-gen

all: clean fmt test build

# 소스 코드 포매팅
fmt:
	@echo "Formatting code..."
	@go fmt ./...

# 빌드
build:
	@echo "Building $(APP_NAME)..."
	@go build -o $(APP_NAME) main.go
	@echo "Build complete. Executable: $(APP_NAME)"

# 테스트 실행
test:
	@echo "Running tests..."
	@go test -v ./...

# 실행 파일 및 캐시 정리
clean:
	@echo "Cleaning up..."
	@go clean
	@rm -f $(APP_NAME)
	@echo "Clean complete."

# 기본 실행
run: build
	@./$(APP_NAME)
