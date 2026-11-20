cd /home/labuser/work/day-98/app
cat > Makefile <<'EOF2'
.PHONY: lint test build ci
VERSION := $(shell cat VERSION)

lint:
	@python3 -m py_compile main.py test_app.py
	@! grep -nP '\t' *.py

test:
	@python3 -m unittest -q
EOF2
