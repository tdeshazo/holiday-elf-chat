const messagesEl = document.getElementById("messages");
let emptyStateEl = document.getElementById("empty-state");
const statusTextEl = document.getElementById("status-text");
const statusDotEl = document.getElementById("status-dot");
const elfImg = document.querySelector(".elf");
const CANNED_MESSAGES_URL = "/static/data/cannedMessages.json";

let emptyRemoved = false;
let cannedMessages = [];

function renderMarkdown(text) {
  const escaped = text.replace(/[&<>"']/g, (char) => {
    switch (char) {
      case "&":
        return "&amp;";
      case "<":
        return "&lt;";
      case ">":
        return "&gt;";
      case '"':
        return "&quot;";
      case "'":
        return "&#39;";
      default:
        return char;
    }
  });

  let html = escaped;
  html = html.replace(/(\*\*|__)(.+?)\1/g, "<strong>$2</strong>");
  html = html.replace(/(^|[^*_])(\*)([^*\n]+?)\*(?!\*)/g, "$1<em>$3</em>");
  html = html.replace(/(^|[^*_])_([^_\n]+?)_(?!_)/g, "$1<em>$2</em>");
  return html.replace(/\n/g, "<br>");
}

function setStatus(text, tone) {
  statusTextEl.textContent = text;
  statusDotEl.className = "status-dot " + tone;
}

function ensureEmptyState() {
  if (document.getElementById("empty-state")) return;
  const empty = document.createElement("div");
  empty.id = "empty-state";
  empty.className = "empty";
  empty.innerHTML =
    "<p>Waiting for the first message</p><p class=\"muted\">Send from the sender page to populate the feed.</p>";
  messagesEl.appendChild(empty);
  emptyStateEl = empty;
  emptyRemoved = false;
}

function dropEmptyState() {
  if (!emptyRemoved && emptyStateEl) {
    emptyStateEl.remove();
    emptyRemoved = true;
  }
}

function formatTime() {
  const now = new Date();
  return now.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" });
}

function addMessage(text, id) {
  dropEmptyState();

  const item = document.createElement("article");
  item.className = "message incoming";

  const bubble = document.createElement("div");
  bubble.className = "bubble";
  bubble.innerHTML = renderMarkdown(text);

  const meta = document.createElement("p");
  meta.className = "meta";
  const bits = [];
  // if (id) bits.push("Message #" + id);
  bits.push(formatTime());
  meta.textContent = bits.join(" • ");

  item.appendChild(bubble);
  item.appendChild(meta);
  messagesEl.appendChild(item);
  messagesEl.scrollTop = messagesEl.scrollHeight;
}

function addSystem(text) {
  dropEmptyState();

  const item = document.createElement("article");
  item.className = "message system";

  const bubble = document.createElement("div");
  bubble.className = "bubble";
  bubble.innerHTML = renderMarkdown(text);

  const meta = document.createElement("p");
  meta.className = "meta";
  meta.textContent = formatTime();

  item.appendChild(bubble);
  item.appendChild(meta);
  messagesEl.appendChild(item);
  messagesEl.scrollTop = messagesEl.scrollHeight;
}

const es = new EventSource("/events");

es.onopen = () => {
  setStatus("Connected", "online");
  addSystem("Connected to stream");
};

es.addEventListener("message", (e) => {
  addMessage(e.data, e.lastEventId);
});

es.onerror = () => {
  setStatus("Reconnecting…", "warn");
  addSystem("Connection interrupted. Attempting to reconnect.");
};

async function loadCannedMessages() {
  try {
    const res = await fetch(CANNED_MESSAGES_URL, { cache: "force-cache" });
    if (!res.ok) throw new Error("Bad response: " + res.status);
    const data = await res.json();
    if (Array.isArray(data)) {
      cannedMessages = data;
    }
  } catch (err) {
    console.error("Failed to load canned messages", err);
  }
}

loadCannedMessages();

function randomMessage() {
  if (!cannedMessages.length) return "The elves are thinking…";
  return cannedMessages[Math.floor(Math.random() * cannedMessages.length)];
}

if (elfImg) {
  elfImg.addEventListener("pointerdown", () => {
    addMessage(randomMessage());
  });
}
