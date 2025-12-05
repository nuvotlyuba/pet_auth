MAKEFLAGS+=--silent


ifeq (${OS}, GNU/Linux)  # Если операционная система GNU/Linux
GREEN=\033[1;32m        # Ярко-зеленый цвет (жирный)
LGREEN=\033[0;32m       # Светло-зеленый цвет (нежирный)
YELLOW=\033[1;33m       # Ярко-желтый цвет (жирный)
ORANGE=\033[0;33m       # Оранжевый цвет (нежирный)
NC=\033[0m              # No Color - сброс цвета
endif


lint:
	@echo ">${YELLOW} Linting source files...${NC}"
	~/go/bin/golangci-lint run
	@echo ">${GREEN} Source files fine${NC}"

.PHONY: test

test: mockgen
	@echo ">${YELLOW} Running unit tests with race detection...${NC}"
	go test -race -v ./...
	@echo ">${GREEN} All tests passed${NC}"