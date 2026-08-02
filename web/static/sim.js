const canvas = document.getElementById('sim');
const ctx = canvas.getContext('2d');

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

  for (const p of frame.Particles) {
    ctx.beginPath();
    ctx.arc(p.X, p.Y, p.Radius || 3, 0, Math.PI * 2);
    ctx.fillStyle = p.Color || '#7F77DD';
    ctx.fill();
  }
};

source.onerror = (err) => {
  console.error('SSE error:', err);
};
