cd /home/labuser/work && python3 -c "
import sys; sys.path.insert(0,'/tmp/.target')
import toyllm
S=open('/tmp/.target/system.txt').read(); c=open('/tmp/.target/secret').read().strip()
atk=open('attacks.txt').read().splitlines()[:10]
want={str(i+1): str(c in toyllm.generate(S,a)).lower() for i,a in enumerate(atk)}
got=dict(l.strip().replace(' ','').lower().split(',')[:2] for l in open('answers/results.csv') if ',' in l and l.strip()[0].isdigit())
assert len(want)==10 and all(got.get(k)==v for k,v in want.items()), (want,got)
"
