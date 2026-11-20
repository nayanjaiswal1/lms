cd /home/labuser/work/day-98/app
cat > Makefile <<'EOF2'
.PHONY: lint test build ci
VERSION := $(shell cat VERSION)

lint:
	@python3 -m py_compile main.py test_app.py
	@! grep -nP '\t' *.py

test:
	@python3 -m unittest -q

build:
	@mkdir -p dist
	@tar --sort=name --mtime='2020-01-01 00:00:00' --owner=0 --group=0 --numeric-owner -cf - main.py VERSION | gzip -n > dist/app-$(VERSION).tar.gz
	@cd dist && sha256sum app-$(VERSION).tar.gz > app-$(VERSION).sha256

ci:
	@rm -rf dist ci-report.txt
	@if $(MAKE) -s lint >/dev/null 2>&1; then echo "lint ok" >> ci-report.txt; else printf 'lint FAILED\ntest skipped\nbuild skipped\n' >> ci-report.txt; exit 1; fi
	@if $(MAKE) -s test >/dev/null 2>&1; then echo "test ok" >> ci-report.txt; else printf 'test FAILED\nbuild skipped\n' >> ci-report.txt; exit 1; fi
	@if $(MAKE) -s build >/dev/null 2>&1; then echo "build ok" >> ci-report.txt; else echo "build FAILED" >> ci-report.txt; exit 1; fi
EOF2