# Variáveis (fáceis de ajustar)
TEST_DIR=./test/unit/...
FUZZ_TEST_DIR=./test/unit/domain/entity/...




# --------------------------------------------------------
# Targets principais
# --------------------------------------------------------

tests: 
	@echo "==> Running all unit tests"
	go test $(TEST_DIR) -race

# Executa fuzz tests (procura funções prefixadas com 'Fuzz')
fuzz:
	@echo "==> Running fuzz tests"
	go test $(FUZZ_TEST_DIR) -fuzz=Fuzz -fuzztime=5s

# Limpeza de cache de testes (boa prática às vezes)
clean:
	@echo "==> Cleaning test cache"
	go clean -testcache
