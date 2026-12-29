"use strict";
const $ = (s, from = document) => from.querySelector(s);
const items = new Map(); // id -> element
let token = sessionStorage.getItem("loca") || "";
let first = true;

async function enter() {
  const ticket = location.hash.slice(1);
  history.replaceState(null, "", "/");
  if (!ticket) return;
  const r = await fetch("/enter", { method: "POST", headers: { "X-Loca": ticket } });
  if (r.ok) sessionStorage.setItem("loca", (token = await r.text()));
}

function notice(text, bad) {
  const n = $("#notice");
  n.textContent = text;
  n.className = bad ? "bad" : "";
  n.hidden = !text;
}

async function act(verb, id, li) {
  li?.classList.add("busy");
  li?.querySelectorAll("button").forEach((b) => (b.disabled = true));
  let problem = "";
  try {
    const r = await fetch(`/do/${verb}?id=${encodeURIComponent(id)}`, { method: "POST", headers: { "X-Loca": token } });
    if (!r.ok) problem = (await r.text()).trim() || "No se ha podido hacer.";
  } catch {
    problem = "Se ha perdido el contacto con loca.";
  }
  li?.classList.remove("busy");
  li?.querySelectorAll("button").forEach((b) => (b.disabled = false));
  return problem;
}

function ask(li, text, yes, then) {
  const box = $(".ask", li);
  $("p", box).textContent = text;
  $(".yes", box).textContent = yes;
  box.hidden = false;
  $(".actions", li).hidden = true;
  $(".no", box).focus();
  box.scrollIntoView({ block: "nearest" });
  const close = () => {
    box.hidden = true;
    $(".actions", li).hidden = false;
  };
  $(".no", box).onclick = () => { close(); $(".stop", li).focus(); };
  $(".yes", box).onclick = () => { close(); then(); };
}

async function stop(li, t, verb) {
  const problem = await act(verb, t.id, li);
  if (!problem) return notice(`${t.name} está apagado.`);
  if (verb === "stop" && /K para forzar/.test(problem)) {
    return ask(li, `${t.name} no quiere cerrarse. Si lo cierras a la fuerza, puede perder lo que no haya guardado.`, "Cerrar a la fuerza", () => stop(li, t, "kill"));
  }
  notice(`No se ha podido apagar ${t.name}: ${problem}`, true);
}

function draw(t) {
  let li = items.get(t.id);
  if (!li) {
    li = $("#thing").content.firstElementChild.cloneNode(true);
    if (!first) li.classList.add("new");
    items.set(t.id, li);
  }
  $("img", li).src = "/art/" + t.art;
  $("h2", li).textContent = t.name;
  $(".what", li).textContent = t.off ? "Apagado" : t.what;
  $(".state", li).textContent = t.state;
  $(".shared", li).hidden = !t.shared || t.off || !t.mine;
  $("code", li).textContent = t.tech;
  li.classList.toggle("off", t.off);
  $(".open", li).hidden = !t.url;
  $(".stop", li).hidden = !t.stop || t.off;
  $(".start", li).hidden = !t.off;
  $(".open", li).onclick = async () => notice(await act("open", t.id, li), true);
  $(".start", li).onclick = async () => {
    const problem = await act("start", t.id, li);
    notice(problem ? `No se ha podido encender ${t.name}: ${problem}` : `${t.name} vuelve a estar en marcha.`, !!problem);
  };
  $(".stop", li).onclick = () => {
    const back = t.art.startsWith("0-") ? "Podrás volver a encenderlo desde aquí." : "Para volver a usarlo tendrás que abrirlo como la primera vez.";
    ask(li, `¿Apagar ${t.name}? Lo que dependa de él dejará de funcionar. ${back}`, "Sí, apagar", () => stop(li, t, "stop"));
  };
  return li;
}

// Moves only what changed, so focus and open questions survive.
function place(list, things) {
  things.map(draw).forEach((li, i) => list.children[i] !== li && list.insertBefore(li, list.children[i] || null));
}

function show({ things, awake, machine, docker }) {
  const ids = new Set(things.map((t) => t.id));
  for (const [id, li] of items) if (!ids.has(id)) { li.remove(); items.delete(id); }
  const mine = things.filter((t) => t.mine), rest = things.filter((t) => !t.mine);
  const on = mine.filter((t) => !t.off).length;
  $("#title").textContent = on === 0 ? "No tienes nada en marcha" : on === 1 ? "Tienes una cosa en marcha" : `Tienes ${on} cosas en marcha`;
  $("#hint").textContent = !docker ? "Docker no responde, así que puede faltar algo en la lista."
    : on === 0 ? "Cuando abras un programa que funcione por detrás, aparecerá aquí." : "Son programas que funcionan por detrás. Apaga los que no estés usando.";
  place($("#mine"), mine);
  place($("#rest"), rest);
  $("#system").hidden = !rest.length;
  $("#system > summary").textContent = rest.length === 1 ? "Y una cosa más del sistema" : `Y ${rest.length} cosas más del sistema`;
  $("#vigil").hidden = false;
  $("#vigil-name").textContent = `Que ${machine} no se duerma`;
  $("#awake").checked = awake;
  first = false;
}

$("#awake").onchange = async () => {
  const problem = await act("awake", "");
  if (problem) { $("#awake").checked = false; notice(`No se ha podido: ${problem}`, true); }
};

async function live() {
  const r = await fetch("/live", { headers: { "X-Loca": token } });
  if (r.status === 403) return false;
  const reader = r.body.pipeThrough(new TextDecoderStream()).getReader();
  for (let text = ""; ; ) {
    const { value, done } = await reader.read();
    if (done) return true;
    const lines = (text += value).split("\n");
    text = lines.pop();
    if (lines.length) show(JSON.parse(lines.pop()));
  }
}

(async () => {
  await enter();
  for (let lost = 0; lost < 5; lost++) {
    try {
      if (!(await live())) break;
      lost = 0;
    } catch { /* closed or asleep: try again */ }
    await new Promise((r) => setTimeout(r, 1500));
  }
  $("#title").textContent = "loca se ha cerrado";
  $("#hint").textContent = "Puedes cerrar esta ventana y volver a abrirla cuando quieras.";
  $("main").hidden = true;
})();
