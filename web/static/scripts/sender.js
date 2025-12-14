import { makeLogger } from "./common.js";

const log = makeLogger("log");
const msgInput = document.getElementById("msg");
const sendBtn = document.getElementById("send");

async function send() {
  const text = msgInput.value.trim();
  if (!text) return;

  const res = await fetch("/send", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ text }),
  });

  if (!res.ok) {
    log("[send error] " + res.status);
    return;
  }

  log('[sent] "' + text + '"');
  msgInput.value = "";
  msgInput.focus();
}

sendBtn.onclick = send;
msgInput.addEventListener("keydown", (e) => {
  if ((e.ctrlKey || e.metaKey) && e.key === "Enter") {
    e.preventDefault();
    send();
  }
});
