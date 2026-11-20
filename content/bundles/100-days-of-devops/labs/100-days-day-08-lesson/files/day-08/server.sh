#!/bin/bash
# A tiny HTTP responder built from netcat. Logs each request line.
D=/home/labuser/work/day-08
PORT=$(cat "$D/port")
TOKEN=$(cat "$D/.token")
while true; do
  printf 'HTTP/1.0 200 OK\r\nContent-Type: text/plain\r\nX-Lab: day8\r\n\r\ntoken=%s\n' "$TOKEN" \
    | nc -N -l 127.0.0.1 "$PORT" | head -1 | tr -d '\r' >> "$D/server.log"
done
