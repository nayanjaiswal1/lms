cd ~/work && sed -i 's/--dport 3306 -j ACCEPT/--dport 3306 -s 10.0.0.0\/24 -j ACCEPT/' rules.v4
