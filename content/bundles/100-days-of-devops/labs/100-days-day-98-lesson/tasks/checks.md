`/home/labuser/work/day-98/app/` holds a small Python service (`main.py`), its unit tests (`test_app.py`) and `VERSION`. Create `app/Makefile` with two targets:

- `make lint`: fails if `main.py` or `test_app.py` has a syntax error (`python3 -m py_compile`) **or** if any `.py` file contains a tab character
- `make test`: runs the unit tests (`python3 -m unittest`)

Both must exit 0 on the clean project and non-zero on a problem. The check mutates a copy of the project: a syntax error, a tab, and a change in behaviour that a test catches.
