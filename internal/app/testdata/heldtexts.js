const told = [], ran = new Set();
const tries = (what, act) => {
  try {
    told.push(`${what}: ${act()}`);
  } catch (error) {
    told.push(`${what}: ${error.name}: ${error.message.trim()}`);
  }
};
const made = (like) => Object.getPrototypeOf(like).constructor;
const wasm = new Uint8Array([0, 97, 115, 109, 1, 0, 0, 0]);

tries("eval", () => eval("1"));
tries("eval of no text", () => eval(1));
tries("another eval", () => (0, eval)("1"));
tries("new Function", () => typeof new Function("return 1"));
tries("Function", () => typeof Function("1"));
tries("constructor", () => typeof made(() => {})("1"));
tries("generator", () => typeof made(function* () {})("1"));
tries("async", () => typeof made(async () => {})("1"));
tries("WebAssembly", () => String(new WebAssembly.Module(wasm)));
tries("timeout", () => setTimeout("ran.add('timeout')", 0) > 0);
tries("interval", () => {
  const every = setInterval("ran.add('interval')", 4);
  setTimeout(() => clearInterval(every), 60);
  return every > 0;
});
setTimeout(() => ran.add("function"), 0);

const button = document.createElement("button");
button.setAttribute("onclick", "ran.add('attribute'); try { eval('1'); ran.add('eval in it'); } catch (e) { ran.add('eval in it ' + e.name); }");
document.body.append(button);
button.click();

const frame = document.createElement("iframe");
frame.srcdoc = `<script nonce="N">
  let how = "";
  try { how = eval("'runs'"); } catch (e) { how = e.name; }
  parent.postMessage(how, "*");
</` + `script>`;
addEventListener("message", (message) => ran.add("a frame's eval " + message.data));
document.body.append(frame);

setTimeout(() => {
  told.push(`ran: ${[...ran].sort().join(", ")}`);
  document.getElementById("out").textContent = told.join(" / ");
}, 200);
