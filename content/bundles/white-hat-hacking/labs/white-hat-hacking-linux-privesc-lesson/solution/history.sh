cd ~/work && grep -ho -- '-p[^ ]*' box/home/dev/.bash_history | cut -c3- > answers/db-password.txt
