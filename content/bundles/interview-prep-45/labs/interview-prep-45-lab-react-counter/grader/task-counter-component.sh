cd /home/labuser/work
cat > .check-counter.jsx <<'CHECK'
import React from "react";
import { renderToStaticMarkup } from "react-dom/server";
import Counter from "./src/Counter.jsx";
const html = renderToStaticMarkup(React.createElement(Counter));
if (!/Count:\s*0/.test(html)) { console.error("Counter must initially render 'Count: 0' — got: " + (html || "(empty output)")); process.exit(1); }
if (!/<button/.test(html)) { console.error("Counter must render a <button> that increments the count"); process.exit(1); }
CHECK
node_modules/.bin/esbuild .check-counter.jsx --bundle --outfile=.check-counter.cjs --format=cjs --platform=node --jsx=automatic --log-level=silent || { echo "src/Counter.jsx does not compile"; rm -f .check-counter.jsx; exit 1; }
node .check-counter.cjs; rc=$?
rm -f .check-counter.jsx .check-counter.cjs
[ $rc -eq 0 ] || exit 1
grep -q "useState" src/Counter.jsx || { echo "Counter must manage its value with the useState hook"; exit 1; }
