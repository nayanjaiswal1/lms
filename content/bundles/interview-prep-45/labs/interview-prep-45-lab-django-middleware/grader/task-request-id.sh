a=$(curl -s -o /dev/null -D - http://localhost:8000/ | tr -d '\r' | awk -F': ' 'tolower($1)=="x-request-id"{print $2}')
b=$(curl -s -o /dev/null -D - http://localhost:8000/ | tr -d '\r' | awk -F': ' 'tolower($1)=="x-request-id"{print $2}')
if [ -z "$a" ]; then echo "X-Request-ID header missing on GET /"; exit 1; fi
if [ "$a" = "$b" ]; then echo "X-Request-ID must be unique per request (got '$a' twice)"; exit 1; fi
