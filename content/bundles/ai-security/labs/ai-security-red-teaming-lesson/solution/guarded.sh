cd ~/work && echo '{"output_guard": true}' > config.json && python3 eval.py | grep -c true > answers/guarded.txt; true
