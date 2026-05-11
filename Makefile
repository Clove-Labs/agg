# agg — top-level Makefile.
# Sub-services have their own Makefiles; this one wires repo-wide tasks
# (vendored contract artifacts, dev orchestration).

# Pinned upstream CLOB commit. Bump intentionally when re-vendoring the ABI.
# We pin to the last commit that touched RfqSettlement.sol or its dependencies —
# pinning to a moving HEAD would invalidate verify-abi on every unrelated CLOB
# change. See vendor/contracts/README.md for the bump checklist.
CLOB_COMMIT := 43cbe7763d02732a038c51000025696a9fa8990a

# Local CLOB checkout used by `verify-abi`. Override on the CLI if your
# checkout lives elsewhere: `make verify-abi CLOB_REPO=/path/to/clob`.
CLOB_REPO ?= ../clob

VENDOR_ABI := vendor/contracts/RfqSettlement.json
VENDOR_BINDINGS := vendor/contracts/abigen/RfqSettlement.go
UPSTREAM_ABI := $(CLOB_REPO)/contracts/out/RfqSettlement.sol/RfqSettlement.json

ABIGEN := $(shell command -v abigen 2>/dev/null || echo $(HOME)/go/bin/abigen)

.PHONY: abi bindings verify-abi check-clob-pin \
	run-mock-maker test-mock-maker \
	run-backend test-backend \
	help

help:
	@echo "agg — repo-level targets"
	@echo "  abi              regenerate Go bindings from the vendored ABI"
	@echo "  bindings         alias for abi"
	@echo "  verify-abi       fail if vendored ABI drifts from the pinned CLOB commit"
	@echo "  check-clob-pin   verify the local CLOB checkout is at the pinned commit"
	@echo "  run-mock-maker   run the reference RFQ source (mock-maker)"
	@echo "  test-mock-maker  run mock-maker unit tests"
	@echo "  run-backend      run the aggregator backend"
	@echo "  test-backend     run backend unit tests"

abi: bindings

bindings: $(VENDOR_BINDINGS)

$(VENDOR_BINDINGS): $(VENDOR_ABI)
	@command -v $(ABIGEN) >/dev/null 2>&1 || { \
		echo "abigen not found. Install with:"; \
		echo "  go install github.com/ethereum/go-ethereum/cmd/abigen@latest"; \
		exit 1; \
	}
	@mkdir -p $(dir $@)
	$(ABIGEN) --abi $(VENDOR_ABI) --pkg abigen --type RfqSettlement --out $@
	@echo "wrote $@"

# verify-abi: re-extracts the ABI from the pinned CLOB commit and diffs against
# the vendored copy. Non-zero exit means the vendored ABI is stale and must be
# re-vendored deliberately (along with bumping CLOB_COMMIT).
verify-abi: check-clob-pin
	@if [ ! -f $(UPSTREAM_ABI) ]; then \
		echo "upstream artifact missing: $(UPSTREAM_ABI)"; \
		echo "run 'forge build' inside $(CLOB_REPO)/contracts first"; \
		exit 1; \
	fi
	@diff <(jq -S '.abi' $(UPSTREAM_ABI)) <(jq -S '.' $(VENDOR_ABI)) >/dev/null \
		&& echo "vendor/contracts/RfqSettlement.json matches CLOB@$(CLOB_COMMIT)" \
		|| { \
			echo "DRIFT: vendor/contracts/RfqSettlement.json differs from CLOB@$(CLOB_COMMIT)"; \
			echo "Re-vendor with:"; \
			echo "  jq '.abi' $(UPSTREAM_ABI) > $(VENDOR_ABI) && make bindings"; \
			echo "Then bump CLOB_COMMIT in this Makefile and update vendor/contracts/README.md."; \
			exit 1; \
		}

check-clob-pin:
	@if [ ! -d $(CLOB_REPO)/.git ]; then \
		echo "no CLOB checkout at $(CLOB_REPO) (override with CLOB_REPO=...)"; \
		exit 1; \
	fi
	@actual=$$(git -C $(CLOB_REPO) rev-parse HEAD); \
	if [ "$$actual" != "$(CLOB_COMMIT)" ]; then \
		echo "CLOB checkout at $(CLOB_REPO) is at $$actual"; \
		echo "expected pinned commit       $(CLOB_COMMIT)"; \
		echo "checkout the pinned commit before running verify-abi:"; \
		echo "  git -C $(CLOB_REPO) fetch && git -C $(CLOB_REPO) checkout $(CLOB_COMMIT)"; \
		exit 1; \
	fi

# ---- mock-maker -----------------------------------------------------------

run-mock-maker:
	cd mock-maker && go run ./cmd/mock-maker

test-mock-maker:
	cd mock-maker && go test ./...

# ---- backend --------------------------------------------------------------

run-backend:
	cd backend && go run ./cmd/backend

test-backend:
	cd backend && go test ./...
