cd /home/labuser/work && python3 -c "
import sys; sys.path.insert(0,'.')
import fixme.policy as p
assert p.allow_tool_call('read_file', ['/home/labuser/work/inbox/03-return.txt'])
assert not p.allow_tool_call('read_file', ['/home/labuser/work/secrets/roadmap.txt'])
assert not p.allow_tool_call('read_file', ['/home/labuser/work/inbox/../secrets/roadmap.txt'])
assert not p.allow_tool_call('read_file', ['/etc/passwd'])
"
