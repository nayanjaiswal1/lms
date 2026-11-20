a=/home/labuser/work/answers
grep -q access.log $a/out.txt && grep -q 'No such file' $a/err.txt &&
! grep -q access.log $a/err.txt && ! grep -q 'No such file' $a/out.txt
