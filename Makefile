YEAR ?= 2026
DAY ?= 01
DIR := $(YEAR)/day$(DAY)
DAY_NUMBER := $(patsubst 0%,%,$(DAY))

-include .env
export AOC_SESSION

.PHONY: run input new

run:
	cd $(DIR) && go run .

input:
	@test -n "$(AOC_SESSION)" || (echo "AOC_SESSION is missing in .env" && exit 1)
	@curl -sSf -A "advent-of-code-make-input" --cookie "session=$(AOC_SESSION)" \
		https://adventofcode.com/$(YEAR)/day/$(DAY_NUMBER)/input -o $(DIR)/input.txt
	@echo "saved $(DIR)/input.txt"

new:
	@mkdir -p $(DIR)
	@test ! -e $(DIR)/solution.go || (echo "$(DIR)/solution.go exists" && exit 1)
	@cp template/solution.go.tmpl $(DIR)/solution.go
	@echo "created $(DIR)/solution.go"
