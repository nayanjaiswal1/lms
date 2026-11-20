f=/home/labuser/work/answers/headers.txt
grep -q 'HTTP/1.[01] 200' $f && grep -qi '^Server: SimpleHTTP' $f && ! grep -q '<h1>' $f
