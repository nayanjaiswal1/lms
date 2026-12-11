cd ~/work && cat > fixme/beacon.py <<'P'
import statistics
from collections import defaultdict


def find_beacons(rows, min_conns=10, max_jitter=5.0):
    """rows: list of (ts: float, src: str, dst: str).
    Return a sorted list of (src, dst) pairs with at least min_conns connections whose
    gaps between consecutive connections have a standard deviation <= max_jitter seconds."""
    by_pair = defaultdict(list)
    for ts, src, dst in rows:
        by_pair[(src, dst)].append(ts)
    out = []
    for pair, ts in by_pair.items():
        if len(ts) < min_conns:
            continue
        ts.sort()
        gaps = [b - a for a, b in zip(ts, ts[1:])]
        if statistics.pstdev(gaps) <= max_jitter:
            out.append(pair)
    return sorted(out)
P
