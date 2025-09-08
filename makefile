# Variáveis (fáceis de ajustar)
TEST_DIR=./test/unit/...


# --------------------------------------------------------
# Targets principais
# --------------------------------------------------------

# Roda todos os testes (recursivo em ./test/...)
tests: clean fuzz
	@echo "==> Running all tests (unit + fuzz)"

test: 
	@echo "==> Running all unit tests"
	go test $(TEST_DIR)

# Executa fuzz tests (procura funções prefixadas com 'Fuzz')
fuzz:
	@echo "==> Running fuzz tests"
	go test $(TEST_DIR) -fuzz=Fuzz -fuzztime=5s

# Limpeza de cache de testes (boa prática às vezes)
clean:
	@echo "==> Cleaning test cache"
	go clean -testcache
