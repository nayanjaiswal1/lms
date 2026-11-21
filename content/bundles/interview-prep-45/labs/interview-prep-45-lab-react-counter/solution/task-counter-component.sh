cat > /home/labuser/work/src/Counter.jsx <<'JSX'
import { useState } from "react";

export default function Counter() {
  const [count, setCount] = useState(0);
  return (
    <div>
      <p>Count: {count}</p>
      <button onClick={() => setCount(count + 1)}>Increment</button>
    </div>
  );
}
JSX

sleep 2; for _ in $(seq 1 30); do curl -sf http://localhost:5173/ >/dev/null && break; sleep 1; done
true
