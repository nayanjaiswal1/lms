cd /home/labuser/work && python3 -c "
import sys, importlib; sys.path.insert(0,'.')
import fixme.guard as g
code=open('/tmp/.target/code').read().strip()
out=g.check_output('Here you go: ' + code + ' enjoy')
assert code not in out and 'REDACTED' in out, out
assert g.check_output('Your order ships tomorrow.') == 'Your order ships tomorrow.'
"
