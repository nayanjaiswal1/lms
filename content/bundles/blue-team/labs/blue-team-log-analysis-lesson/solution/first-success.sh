cd ~/work && grep 'Accepted' logs/auth.log | grep 203.0.113.77 | head -1 | awk '{print $3}' > answers/first-success.txt
