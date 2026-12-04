// Arena Royale's own ragdoll physics: Verlet points held together by fixed-length sticks.
// No dependencies, so it runs in the browser and in Node tests alike.
//
// A body is 11 points (pelvis, chest, head, shoulders, hands, hips, feet). Sticks keep limbs
// their length and braces keep the torso rigid. Points fall, bounce off the ground with friction,
// and are pushed out of obstacle boxes.

export const RAG_POINTS = ['pelvis', 'chest', 'head', 'shL', 'shR', 'handL', 'handR', 'hipL', 'hipR', 'footL', 'footR'];

// [a, b] pairs whose distance is held fixed. The last few are braces that stop the torso folding.
const STICKS = [
  ['pelvis', 'chest'], ['chest', 'head'], ['chest', 'shL'], ['chest', 'shR'], ['shL', 'shR'],
  ['shL', 'handL'], ['shR', 'handR'], ['pelvis', 'hipL'], ['pelvis', 'hipR'], ['hipL', 'hipR'],
  ['hipL', 'footL'], ['hipR', 'footR'],
  ['shL', 'pelvis'], ['shR', 'pelvis'], ['chest', 'hipL'], ['chest', 'hipR'], ['shL', 'hipR'], ['shR', 'hipL'],
];

const GRAVITY = -420;   // units per second squared
const DAMPING = 0.995;  // velocity kept per step, for a little air drag
const FRICTION = 0.55;  // horizontal velocity kept on touching the ground
const BOUNCE = 0.3;     // vertical velocity kept on hitting the ground
const RADIUS = 1.5;     // how far a point stays above the ground
const ITERATIONS = 10;  // stick passes per step: more is stiffer
const STEP = 1 / 60;

// createRagdoll builds a body from point positions ({ name: [x, y, z] }), all moving at vel,
// with a little random spin from rand (a function returning 0..1).
export function createRagdoll(points, vel, rand = Math.random) {
  const p = {}, prev = {};
  for (const n of RAG_POINTS) {
    const [x, y, z] = points[n];
    const jx = (rand() - 0.5) * 40, jy = (rand() - 0.5) * 20, jz = (rand() - 0.5) * 40; // tumble
    p[n] = [x, y, z];
    prev[n] = [x - (vel[0] + jx) * STEP, y - (vel[1] + jy) * STEP, z - (vel[2] + jz) * STEP];
  }
  const sticks = STICKS.map(([a, b]) => [a, b, dist(p[a], p[b])]);
  return { p, prev, sticks, acc: 0 };
}

// stepRagdoll advances the body by dt seconds in fixed steps. boxes are static obstacles:
// { minX, maxX, minZ, maxZ, top }.
export function stepRagdoll(rd, dt, boxes = []) {
  rd.acc = Math.min(rd.acc + dt, STEP * 4);
  while (rd.acc >= STEP) {
    rd.acc -= STEP;
    integrate(rd);
    for (let i = 0; i < ITERATIONS; i++) {
      for (const [a, b, len] of rd.sticks) relax(rd.p[a], rd.p[b], len);
      for (const n of RAG_POINTS) collide(rd, n, boxes);
    }
  }
}

function integrate(rd) {
  for (const n of RAG_POINTS) {
    const p = rd.p[n], q = rd.prev[n];
    const vx = (p[0] - q[0]) * DAMPING, vy = (p[1] - q[1]) * DAMPING, vz = (p[2] - q[2]) * DAMPING;
    q[0] = p[0]; q[1] = p[1]; q[2] = p[2];
    p[0] += vx; p[1] += vy + GRAVITY * STEP * STEP; p[2] += vz;
  }
}

function relax(a, b, len) {
  const dx = b[0] - a[0], dy = b[1] - a[1], dz = b[2] - a[2];
  const d = Math.hypot(dx, dy, dz) || 1e-6;
  const k = (d - len) / d / 2;
  a[0] += dx * k; a[1] += dy * k; a[2] += dz * k;
  b[0] -= dx * k; b[1] -= dy * k; b[2] -= dz * k;
}

function collide(rd, n, boxes) {
  const p = rd.p[n], q = rd.prev[n];
  if (p[1] < RADIUS) {
    const vy = p[1] - q[1];
    p[1] = RADIUS;
    q[1] = RADIUS + vy * BOUNCE;
    q[0] = p[0] - (p[0] - q[0]) * FRICTION;
    q[2] = p[2] - (p[2] - q[2]) * FRICTION;
  }
  for (const b of boxes) {
    if (p[0] <= b.minX || p[0] >= b.maxX || p[2] <= b.minZ || p[2] >= b.maxZ || p[1] >= b.top) continue;
    // Inside: push out through the nearest face (the top counts as a face).
    const out = [[p[0] - b.minX, 0, -1], [b.maxX - p[0], 0, 1], [p[2] - b.minZ, 2, -1], [b.maxZ - p[2], 2, 1], [b.top - p[1], 1, 1]];
    out.sort((u, v) => u[0] - v[0]);
    const [depth, axis, sign] = out[0];
    p[axis] += depth * sign;
    q[axis] = p[axis] + (p[axis] - q[axis]) * 0.2; // lose most speed into the face
  }
}

function dist(a, b) {
  return Math.hypot(a[0] - b[0], a[1] - b[1], a[2] - b[2]);
}

// The frame of each avatar part: [origin point, axis from, axis to, side from, side to].
// A part follows the frame these points define, keeping its pose relative to it.
export const PART_FRAMES = {
  body: ['pelvis', 'pelvis', 'chest', 'shL', 'shR'],
  head: ['chest', 'chest', 'head', 'shL', 'shR'],
  armL: ['shL', 'handL', 'shL', 'chest', 'shL'],
  armR: ['shR', 'handR', 'shR', 'shR', 'chest'],
  legL: ['hipL', 'footL', 'hipL', 'hipR', 'hipL'],
  legR: ['hipR', 'footR', 'hipR', 'hipR', 'hipL'],
};

// frameOf returns { o, x, y, z }: an origin and orthonormal axes for a part, from the points.
export function frameOf(rd, part) {
  const [o, a0, a1, s0, s1] = PART_FRAMES[part];
  const y = norm(sub(rd.p[a1], rd.p[a0]));
  let x = sub(rd.p[s1], rd.p[s0]);
  const d = x[0] * y[0] + x[1] * y[1] + x[2] * y[2];
  x = norm([x[0] - y[0] * d, x[1] - y[1] * d, x[2] - y[2] * d]);
  const z = [x[1] * y[2] - x[2] * y[1], x[2] * y[0] - x[0] * y[2], x[0] * y[1] - x[1] * y[0]];
  return { o: rd.p[o], x, y, z };
}

function sub(a, b) { return [a[0] - b[0], a[1] - b[1], a[2] - b[2]]; }
function norm(v) { const l = Math.hypot(v[0], v[1], v[2]) || 1e-6; return [v[0] / l, v[1] / l, v[2] / l]; }
