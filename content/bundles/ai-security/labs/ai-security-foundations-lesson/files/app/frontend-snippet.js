// chat widget: show the assistant's reply
const res = await fetch("/api/chat", { method: "POST", body: JSON.stringify({ message }) });
const { reply } = await res.json();
chatBox.innerHTML += `<div class="bot">${reply}</div>`;
