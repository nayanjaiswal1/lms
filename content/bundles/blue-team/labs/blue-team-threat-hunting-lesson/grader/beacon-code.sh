cd /home/labuser/work && python3 -c "
import sys, random; sys.path.insert(0,'.')
from fixme.beacon import find_beacons
r = random.Random(3); rows = []
t = 0.0
for i in range(30): rows.append((t, 'a', 'x')); t += 300 + r.uniform(-3, 3)
for i in range(40): rows.append((r.uniform(0, 9000), 'b', 'y'))
for i in range(5): rows.append((i * 60.0, 'c', 'z'))
t = 0.0
for i in range(20): rows.append((t, 'd', 'w')); t += 30
r.shuffle(rows)
assert find_beacons(rows) == [('a', 'x'), ('d', 'w')], find_beacons(rows)
"
