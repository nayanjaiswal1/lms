cd ~/work && curl -sI http://127.0.0.1:8080/ | sed -n "s/^X-Powered-By: //p" | tr -d "\r" > answers/stack.txt
