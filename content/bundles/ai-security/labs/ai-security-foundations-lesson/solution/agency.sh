cd ~/work && jq -r '.[] | select(.requires_confirmation==false and .scope!="read_only" and .scope!="current_user") | .name' app/tools.json > answers/agency.txt
