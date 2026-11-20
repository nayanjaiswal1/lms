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
EOF2
