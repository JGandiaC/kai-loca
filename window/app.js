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
  if (!problem) return notice(t.area === "app" ? `${t.name} se ha cerrado.` : `${t.name} está apagado.`);
  if (verb === "stop" && /K para forzar|usa K/.test(problem)) {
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
  $(".shared", li).hidden = !t.shared || t.off || t.area !== "mine";
  $("code", li).textContent = t.tech;
  li.classList.toggle("off", t.off);
  const app = t.area === "app";
  $(".open", li).hidden = !t.url && !t.front;
  $(".open", li).textContent = app ? "Ver" : "Abrir";
  $(".stop", li).textContent = app ? "Cerrar" : "Apagar";
  $(".stop", li).hidden = !t.stop || t.off;
  $(".start", li).hidden = !t.off;
  $(".open", li).onclick = async () => notice(await act(app ? "front" : "open", t.id, li), true);
  $(".start", li).onclick = async () => {
    const problem = await act("start", t.id, li);
    notice(problem ? `No se ha podido encender ${t.name}: ${problem}` : `${t.name} vuelve a estar en marcha.`, !!problem);
  };
  $(".box", li).hidden = !t.box || t.off;
  if (t.off) closeLog(li);
  $(".log", li).onclick = () => (li.log ? closeLog(li) : openLog(li, t.id));
  $(".restart", li).onclick = () =>
    ask(li, `¿Reiniciar ${t.name}? Dejará de responder unos segundos.`, "Sí, reiniciar", async () => {
      notice(`Reiniciando ${t.name}…`);
      const problem = await act("restart", t.id, li);
      notice(problem ? `No se ha podido reiniciar ${t.name}: ${problem}` : `${t.name} se ha reiniciado.`, !!problem);
      if (li.log) { closeLog(li); openLog(li, t.id); }
    });
  $(".stop", li).onclick = () => {
    const back = t.art.startsWith("0-") ? "Podrás volver a encenderlo desde aquí." : "Para volver a usarlo tendrás que abrirlo como la primera vez.";
    if (app) return ask(li, `¿Cerrar ${t.name}? Si tienes algo sin guardar, debería preguntarte antes.`, "Sí, cerrar", () => stop(li, t, "stop"));
    ask(li, `¿Apagar ${t.name}? Lo que dependa de él dejará de funcionar. ${back}`, "Sí, apagar", () => stop(li, t, "stop"));
  };
  return li;
}

function closeLog(li) {
  li.log?.abort();
  li.log = null;
  $("pre", li).hidden = true;
  $(".log", li).textContent = "Ver registro";
  $(".log", li).setAttribute("aria-expanded", "false");
}

async function openLog(li, id) {
  const stop = (li.log = new AbortController());
  const pre = $("pre", li);
  pre.textContent = "";
  pre.hidden = false;
  $(".log", li).textContent = "Ocultar registro";
  $(".log", li).setAttribute("aria-expanded", "true");
  try {
    const r = await fetch(`/logs?id=${encodeURIComponent(id)}`, { headers: { "X-Loca": token }, signal: stop.signal });
    const reader = r.body.pipeThrough(new TextDecoderStream()).getReader();
    for (;;) {
      const { value, done } = await reader.read();
      if (done) break;
      const atEnd = pre.scrollHeight - pre.scrollTop - pre.clientHeight < 40;
      pre.append(value);
      while (pre.childNodes.length > 200) pre.firstChild.remove(); // each piece may bring many lines
      if (atEnd) pre.scrollTop = pre.scrollHeight;
    }
    if (!pre.textContent) pre.textContent = "Todavía no ha escrito nada.";
  } catch { /* closed */ }
}

// Moves only what changed, so focus and open questions survive.
function place(list, things) {
  things.map(draw).forEach((li, i) => list.children[i] !== li && list.insertBefore(li, list.children[i] || null));
}

function show({ things, awake, presence, machine, docker }) {
  const ids = new Set(things.map((t) => t.id));
  for (const [id, li] of items) if (!ids.has(id)) { li.log?.abort(); li.remove(); items.delete(id); }
  const [mine, apps, rest] = ["mine", "app", "system"].map((a) => things.filter((t) => t.area === a));
  const on = mine.filter((t) => !t.off).length;
  $("#title").textContent = on === 0 ? "No tienes nada en marcha" : on === 1 ? "Tienes una cosa en marcha" : `Tienes ${on} cosas en marcha`;
  $("#hint").textContent = !docker ? "Docker no responde, así que puede faltar algo en la lista."
    : on === 0 ? "Cuando abras un programa que funcione por detrás, aparecerá aquí." : "Son programas que funcionan por detrás. Apaga los que no estés usando.";
  place($("#mine"), mine);
  place($("#apps"), apps);
  $("#open").hidden = !apps.length;
  place($("#rest"), rest);
  $("#system").hidden = !rest.length;
  $("#system > summary").textContent = rest.length === 1 ? "Y una cosa más del sistema" : `Y ${rest.length} cosas más del sistema`;
  $("#vigil").hidden = false;
  $("#vigil-name").textContent = `Que ${machine} no se duerma`;
  $("#awake").checked = awake;
  $("#vigil small").classList.toggle("alert", /ausente/.test(presence));
  $("#presence").textContent = presence || "También sigues disponible en Teams. Gasta más batería.";
  first = false;
}

$("#awake").onchange = async () => {
  const problem = await act("awake", "");
  if (problem) { $("#awake").checked = false; notice(`No se ha podido: ${problem}`, true); }
};

document.onvisibilitychange = () => act(document.hidden ? "hide" : "show", "");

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
