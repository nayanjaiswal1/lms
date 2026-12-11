cd ~/work/models && for f in *.pkl; do python3 -m pickletools $f 2>/dev/null | grep -A3 GLOBAL | grep -Eq "'(os|posix|subprocess|builtins)" && echo $f; done > ../answers/malicious.txt
