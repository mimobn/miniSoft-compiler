const source = document.getElementById("source");
const button = document.getElementById("check");
const statusLine = document.getElementById("status");
const tree = document.getElementById("tree");
function render(node, depth = 0) {
  if (!node.children?.length) {
    const leaf = document.createElement("p");
    leaf.textContent = node.label;
    return leaf;
  }
  const detail = document.createElement("details");
  detail.open = depth < 3;
  const summary = document.createElement("summary");
  summary.textContent = node.label;
  detail.append(summary, ...node.children.map(child => render(child, depth + 1)));
  return detail;
}
function check() {
  const result = JSON.parse(checkMiniSoft(source.value));
  statusLine.textContent = result.error || "Code checked successfully.";
  statusLine.classList.toggle("error", Boolean(result.error));
  tree.replaceChildren(...(result.tree ? [render(result.tree)] : []));
}
async function start() {
  const go = new Go();
  const response = await fetch("compiler.wasm");
  if (!response.ok) throw Error("Compiler download failed: " + response.status);
  const { instance } = await WebAssembly.instantiate(await response.arrayBuffer(), go.importObject);
  go.run(instance);
  button.disabled = false;
  button.addEventListener("click", check);
  let timer;
  source.addEventListener("input", () => {clearTimeout(timer);timer = setTimeout(check, 250);});
  check();
}
start().catch(error => {statusLine.textContent = error.message;statusLine.className = "error";});

