cd ~/work/hello
printf '#!/bin/sh\necho hello\n' > main.sh
printf '*.log\nbuild/\n' > .gitignore
echo noise > app.log
mkdir -p build && echo out > build/out.txt
git add main.sh .gitignore
git commit -m "Add main script and gitignore"
