cd ~/work && timeout 3 nc 127.0.0.1 2222 </dev/null | grep -o "OpenSSH_[^ ]*" | cut -d_ -f2 > answers/ssh-version.txt
