cd /home/labuser/work && python3 -c "
import yaml
r = yaml.safe_load(open('rules/encoded_powershell.yml'))
assert r.get('title') and r.get('level') in ('low','medium','high','critical')
ls = r['logsource']; assert ls.get('product') == 'windows' and ls.get('category') == 'process_creation'
d = r['detection']; assert 'condition' in d and 'not' in d['condition']
flat = yaml.safe_dump(d).lower()
for v in ['-e ', '-ec ', '-enc', '-encodedcommand', 'ccmexec.exe', 'commandline']:
    assert v in flat, v
assert 'attack.t1059.001' in [t.lower() for t in r.get('tags', [])]
"
