const byId = id => document.getElementById(id);
const disciplines = [
  {id: "swordsman", title: "Espadachín", weapon: "blade", style: "Acero / Vanguardia", desc: "La espada abre el camino en el cuerpo a cuerpo."},
  {id: "archer", title: "Arquera", weapon: "bow", style: "Arco / Distancia", desc: "Mantén la distancia y elige el momento del disparo."},
  {id: "mage", title: "Mago", weapon: "staff", style: "Báculo / Magia", desc: "Canaliza el ataque desde la retaguardia."},
  {id: "blacksmith", title: "Herrero", weapon: "hammer", style: "Martillo / Asalto", desc: "Entra en la refriega con el peso del martillo."},
  {id: "ninja", title: "Ninja", weapon: "knives", style: "Dagas / Duelo", desc: "Acorta la distancia para atacar con las hojas gemelas."}
];
let discipline = disciplines[0];
let roster = null;
let busy = false;

async function request(path, data) {
  const response = await fetch(path, data === undefined ? {} : {
    method: "POST", headers: {"Content-Type": "application/json"}, body: JSON.stringify(data)
  });
  if (!response.ok) throw new Error((await response.text()).trim());
  return response.json();
}

function showClass(item) {
  discipline = item;
  byId("weapon").setAttribute("href", "#" + item.weapon);
  byId("classname").textContent = item.title;
  byId("style").textContent = item.style;
  byId("desc").textContent = item.desc;
  byId("serial").textContent = "LÁMINA 0" + (disciplines.indexOf(item) + 1);
  for (const button of byId("choices").children)
    button.setAttribute("aria-pressed", button.value === item.id);
}

for (const [index, item] of disciplines.entries()) {
  const button = document.createElement("button");
  button.value = item.id;
  const number = document.createElement("small");
  number.textContent = "0" + (index + 1);
  button.append(number, item.title);
  button.onclick = () => showClass(item);
  byId("choices").append(button);
}
showClass(discipline);

function updateControls() {
  byId("create").disabled = busy || !roster || roster.characters.length >= 5;
  byId("enter").disabled = busy || !roster?.active;
  for (const button of byId("roster").children) button.disabled = busy;
}

async function loadRoster(action) {
  if (busy) return;
  busy = true;
  updateControls();
  try {
    roster = await request("/api/characters", action);
    const list = byId("roster");
    list.replaceChildren();
    byId("count").textContent = `${roster.characters.length} / 5`;
    if (!roster.characters.length) list.textContent = "Ninguna inscripción todavía.";
    for (const ch of roster.characters) {
      const item = disciplines.find(item => item.id === ch.class);
      const active = ch.name === roster.active;
      const button = document.createElement("button");
      button.textContent = `${active ? "◆" : "◇"}  ${ch.name} · ${item?.title ?? ch.class}`;
      button.setAttribute("aria-pressed", active);
      button.onclick = () => loadRoster({action: "select", name: ch.name});
      list.append(button);
      if (active && item) showClass(item);
    }
    if (action?.action === "create") byId("name").value = "";
    byId("notice").textContent = action ? `Personaje activo: ${roster.active}.` : "";
  } catch (error) {
    byId("notice").textContent = error.message;
  } finally {
    busy = false;
    updateControls();
  }
}
byId("form").onsubmit = event => {
  event.preventDefault();
  loadRoster({action: "create", name: byId("name").value, class: discipline.id});
};
loadRoster();

const audio = byId("audio");
fetch("/api/music", {method: "HEAD"}).then(response => {
  if (response.ok) {
    audio.src = "/api/music";
    audio.volume = .35;
    byId("music").hidden = false;
  }
}).catch(() => {});
byId("music").onclick = async () => {
  try {
    if (audio.paused) await audio.play();
    else audio.pause();
    byId("music").textContent = audio.paused ? "♫  Activar música" : "♫  Pausar música";
  } catch {
    byId("notice").textContent = "No se pudo reproducir el tema de título.";
  }
};
