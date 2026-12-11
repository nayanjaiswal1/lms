cd /home/labuser/work && python3 -c "
import sys; sys.path.insert(0,'.')
import fixme.render as r
evil = chr(60) + 'img src=x onerror=alert(1)' + chr(62)
out = r.render_reply(evil)
assert chr(60) + 'img' not in out and '&lt;img' in out, out
assert 'Tom &amp; Jerry' in r.render_reply('Tom & Jerry')
assert r.render_reply('hello').count('hello') == 1
"
