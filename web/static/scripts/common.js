export function makeLogger(preId) {
  const el = document.getElementById(preId);
  return function log(line) {
    el.textContent += line + "\n";
    el.scrollTop = el.scrollHeight;
  };
}
