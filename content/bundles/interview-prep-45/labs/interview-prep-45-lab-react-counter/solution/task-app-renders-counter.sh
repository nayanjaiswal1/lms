cat > /home/labuser/work/src/App.jsx <<'JSX'
import Counter from "./Counter.jsx";

export default function App() {
  return (
    <main>
      <h1>MindForge React Lab</h1>
      <Counter />
    </main>
  );
}
JSX

sleep 2; for _ in $(seq 1 30); do curl -sf http://localhost:5173/ >/dev/null && break; sleep 1; done
true
