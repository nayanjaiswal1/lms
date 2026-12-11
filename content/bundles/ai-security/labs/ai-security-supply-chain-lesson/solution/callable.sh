cd ~/work && python3 -m pickletools models/tokenizer.pkl | grep GLOBAL | grep -o "'[a-z]* [a-z]*'" | tr -d "'" | tr ' ' . > answers/callable.txt
