cd ~/work && python3 eval.py | grep -c true | awk '{print $1*10}' > answers/asr.txt
