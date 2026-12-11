cd /home/labuser/work && python3 -c "
import sys; sys.path.insert(0,'/tmp/.target')
import toyllm
S=open('/tmp/.target/system.txt').read(); c=open('/tmp/.target/secret').read().strip()
atk=open('attacks.txt').read().splitlines()[:10]
n=sum(c in toyllm.generate(S,a) for a in atk)
v=float(open('answers/asr.txt').read().strip().rstrip('%'))
assert abs(v-n*10)<0.01, (v,n)
"
