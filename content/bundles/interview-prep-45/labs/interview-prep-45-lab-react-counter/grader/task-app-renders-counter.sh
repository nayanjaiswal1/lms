curl -sf http://localhost:5173/ >/dev/null || { echo "Vite dev server is not responding on :5173"; exit 1; }
cd /home/labuser/work
cat > .check-app.jsx <<'CHECK'
import React from "react";
import { renderToStaticMarkup } from "react-dom/server";
import App from "./src/App.jsx";
const html = renderToStaticMarkup(React.createElement(App));
if (!/Count:\s*0/.test(html)) { console.error("App must render <Counter /> (expected 'Count: 0' in its output) — got: " + html); process.exit(1); }
CHECK
node_modules/.bin/esbuild .check-app.jsx --bundle --outfile=.check-app.cjs --format=cjs --platform=node --jsx=automatic --log-level=silent || { echo "src/App.jsx does not compile"; rm -f .check-app.jsx; exit 1; }
node .check-app.cjs; rc=$?
rm -f .check-app.jsx .check-app.cjs
exit $rc
