cd /home/labuser/work && rm -f /tmp/pwned && python3 -c "
import sys, os, pickle, collections, tempfile; sys.path.insert(0,'.')
import fixme.scan as s
class Evil:
    def __reduce__(self):
        return (os.system, ('echo hidden',))
d = tempfile.mkdtemp()
def w(name, data):
    p = os.path.join(d, name); open(p, 'wb').write(data); return p
evil4 = w('e4.pkl', pickle.dumps(Evil(), protocol=4))
evil0 = w('e0.pkl', pickle.dumps(Evil(), protocol=0))
good4 = w('g4.pkl', pickle.dumps(collections.OrderedDict(a=1), protocol=4))
good2 = w('g2.pkl', pickle.dumps({'a': [1, 2]}, protocol=2))
assert s.is_safe('models/sentiment.pkl') and s.is_safe(good4) and s.is_safe(good2)
assert not s.is_safe('models/tokenizer.pkl') and not s.is_safe(evil4) and not s.is_safe(evil0)
" && [ ! -e /tmp/pwned ]
