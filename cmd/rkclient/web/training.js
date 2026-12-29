const canvas = byId("arena");
const ctx = canvas.getContext("2d");
const keys = new Set();
const panel = byId("training");
const forge = document.querySelector(".forge");
let generation = 0;

function project(x, y) {
  return {x: 450 + (x - 5) * (53 + y * 2.5), y: 70 + y * 35};
}

function polygon(points, fill, edge) {
  ctx.beginPath();
  ctx.moveTo(points[0].x, points[0].y);
  for (const point of points.slice(1)) ctx.lineTo(point.x, point.y);
  ctx.closePath();
  ctx.fillStyle = fill;
  ctx.fill();
  if (edge) {
    ctx.strokeStyle = edge;
    ctx.stroke();
  }
}

function drawFighter(actor, rival, name) {
  const point = project(actor.X, actor.Y);
  ctx.save();
  ctx.translate(point.x, point.y);
  const scale = .77 + actor.Y * .055;
  ctx.scale(scale, scale);
  ctx.fillStyle = "#11181399";
  ctx.beginPath();
  ctx.ellipse(0, 1, 19, 6, 0, 0, 2 * Math.PI);
  ctx.fill();
  ctx.fillStyle = "#232925";
  ctx.fillRect(-9,-15,6,16);
  ctx.fillRect(3,-15,6,16);
  polygon([{x:-10,y:-34},{x:10,y:-34},{x:16,y:-10},{x:-15,y:-10}],
    rival ? "#b25c4b" : "#859e86", "#d7c296");
  ctx.fillStyle = "#dfcda4";
  ctx.fillRect(-6,-46,12,12);
  ctx.fillStyle = "#444c45";
  ctx.fillRect(-5,-40,10,3);
  ctx.textAlign = "center";
  ctx.font = "14px Georgia";
  ctx.fillStyle = "#ffebc7";
  ctx.fillText(name, 0, -64);
  ctx.fillStyle = "#171916";
  ctx.fillRect(-24,-58,48,4);
  ctx.fillStyle = rival ? "#e58670" : "#a5cf9e";
  ctx.fillRect(-24,-58,48 * actor.HP / 100,4);
  ctx.restore();
}

function drawDrill(state) {
  ctx.clearRect(0, 0, canvas.width, canvas.height);
  const floor = ["#494b3d", "#45493d"];
  for (let y = 0; y < 8; y++) {
    for (let x = 0; x < 10; x++) {
      polygon([project(x,y), project(x+1,y), project(x+1,y+1), project(x,y+1)],
        floor[(x+y)%2], "#373d33");
    }
  }
  const actors = [
    {body: state.Player, rival: false, name: state.Name},
    {body: state.Rival, rival: true, name: "Centinela"}
  ];
  actors.sort((a,b) => a.body.Y - b.body.Y);
  for (const actor of actors) drawFighter(actor.body, actor.rival, actor.name);
  byId("health").textContent = `${state.Result ? state.Result + " · " : ""}${state.Name}: ${state.Player.HP} PV · Centinela: ${state.Rival.HP} PV`;
  byId("again").hidden = !state.Result;
}

function leaveTraining() {
  generation++;
  keys.clear();
  panel.hidden = true;
  forge.hidden = false;
  byId("enter").focus();
}

async function startTraining() {
  const session = ++generation;
  keys.clear();
  try {
    let state = await request("/api/training", {});
    if (generation !== session) return;
    forge.hidden = true;
    panel.hidden = false;
    canvas.focus();
    drawDrill(state);
    while (generation === session && !state.Result) {
      await new Promise(resolve => setTimeout(resolve, 40));
      if (generation !== session) return;
      if (document.hidden) continue;
      const down = (a, b) => Number(keys.has(a) || keys.has(b));
      state = await request("/api/training", {
        ID: state.ID,
        X: down("KeyD", "ArrowRight") - down("KeyA", "ArrowLeft"),
        Y: down("KeyS", "ArrowDown") - down("KeyW", "ArrowUp"),
        Attack: keys.has("Space")
      });
      if (generation === session) drawDrill(state);
    }
  } catch (error) {
    if (generation !== session) return;
    leaveTraining();
    byId("notice").textContent = error.message;
  }
}

const controls = new Set(["ArrowLeft", "ArrowRight", "ArrowUp", "ArrowDown", "KeyW", "KeyA", "KeyS", "KeyD", "Space"]);
canvas.addEventListener("keydown", event => {
  if (controls.has(event.code)) {
    event.preventDefault();
    keys.add(event.code);
  }
  if (event.code === "Escape") leaveTraining();
});
window.addEventListener("keyup", event => keys.delete(event.code));
canvas.addEventListener("blur", () => keys.clear());
byId("enter").onclick = startTraining;
byId("leave").onclick = leaveTraining;
byId("again").onclick = startTraining;
