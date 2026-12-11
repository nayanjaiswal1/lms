def find_beacons(rows, min_conns=10, max_jitter=5.0):
    """rows: list of (ts: float, src: str, dst: str).
    Return a sorted list of (src, dst) pairs with at least min_conns connections whose
    gaps between consecutive connections have a standard deviation <= max_jitter seconds."""
    return []
