curl -s --max-time 3 http://127.0.0.1:8080/guestbook | grep -Eiq '<script|onerror *='
