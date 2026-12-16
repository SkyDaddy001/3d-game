import { createRagdoll, stepRagdoll, frameOf, RAG_POINTS, PART_FRAMES } from '../static/ragdoll.js';
const pts = { pelvis: [0, 10, 0], chest: [0, 22, 0], head: [0, 32, 0], shL: [-8.2, 21, 0], shR: [8.2, 21, 0],
  handL: [-8.2, 10, 0], handR: [8.2, 10, 0], hipL: [-3.1, 10, 0], hipR: [3.1, 10, 0], footL: [-3.1, 1.5, 0], footR: [3.1, 1.5, 0] };
let seed = 1; const rand = () => (seed = (seed * 16807) % 2147483647) / 2147483647;
const wall = { minX: 80, maxX: 120, minZ: -100, maxZ: 100, top: 80 };
let fails = 0;
for (const [label, boxes, vel] of [['open field', [], [170, 150, 0]], ['into a wall', [wall], [400, 120, 0]]]) {
  const rd = createRagdoll(pts, vel, rand);
  let maxStretch = 0, minY = Infinity, inside = 0;
  for (let t = 0; t < 4; t += 1 / 60) {
    stepRagdoll(rd, 1 / 60, boxes);
    for (const [a, b, len] of rd.sticks) maxStretch = Math.max(maxStretch, Math.abs(Math.hypot(...rd.p[a].map((v, i) => v - rd.p[b][i])) - len) / len);
    for (const n of RAG_POINTS) { minY = Math.min(minY, rd.p[n][1]); const p = rd.p[n]; if (boxes.length && p[0] > wall.minX + 0.5 && p[0] < wall.maxX - 0.5 && p[1] < wall.top - 0.5) inside++; }
  }
  const ys = RAG_POINTS.map(n => rd.p[n][1]), xs = RAG_POINTS.map(n => rd.p[n][0]);
  const speed = Math.max(...RAG_POINTS.map(n => Math.hypot(...rd.p[n].map((v, i) => v - rd.prev[n][i])))) * 60;
  let ortho = 0;
  for (const part of Object.keys(PART_FRAMES)) { const f = frameOf(rd, part); const d = (a, b) => a[0] * b[0] + a[1] * b[1] + a[2] * b[2];
    ortho = Math.max(ortho, Math.abs(d(f.x, f.y)), Math.abs(d(f.y, f.z)), Math.abs(d(f.x, f.z)), Math.abs(d(f.x, f.x) - 1)); }
  console.log(`${label}: final y ${Math.min(...ys).toFixed(1)}..${Math.max(...ys).toFixed(1)}, x ${Math.min(...xs).toFixed(0)}..${Math.max(...xs).toFixed(0)}, speed ${speed.toFixed(1)}, worst stretch ${(maxStretch * 100).toFixed(1)}%, min y ${minY.toFixed(2)}, steps inside wall ${inside}, frame error ${ortho.toExponential(1)}`);
  if (Math.max(...ys) > 16 || speed > 5 || minY < 1.4 || inside > 0 || ortho > 1e-6) fails++;
}
console.log(fails ? 'FAIL' : 'PASS');
if (fails) process.exit(1);
