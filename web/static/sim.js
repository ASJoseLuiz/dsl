const canvas = document.getElementById('sim');
const ctx = canvas.getContext('2d');

const SIM_W = 1920;
const SIM_H = 1080;

function resize() {
  canvas.width = window.innerWidth;
  canvas.height = window.innerHeight;
}
resize();
window.addEventListener('resize', resize);

const source = new EventSource('/stream');

source.onmessage = (e) => {
  const frame = JSON.parse(e.data);
  ctx.clearRect(0, 0, canvas.width, canvas.height);

  const sx = canvas.width / SIM_W;
  const sy = canvas.height / SIM_H;
  const sr = Math.min(sx, sy);

  for (const p of frame.Particles) {
    const x = p.X * sx;
    const y = p.Y * sy;
    const r = (p.Radius ?? 6) * sr;

    ctx.beginPath();
    ctx.arc(x, y, r, 0, Math.PI * 2);
    ctx.fillStyle = '#7F77DD';
    ctx.fill();
    ctx.strokeStyle = 'rgba(255,255,255,0.35)';
    ctx.lineWidth = 1;
    ctx.stroke();
  }
};

source.onerror = (err) => {
  console.error('SSE error:', err);
};
