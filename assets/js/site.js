// Keep deep links such as /#experience when changing language.
const languageLinks = document.querySelectorAll(".languages a")
function syncLanguageLinks() {
  for (const link of languageLinks) link.hash = location.hash
}
syncLanguageLinks()
window.addEventListener("hashchange", syncLanguageLinks)

const toggle = document.getElementById("theme")
toggle.hidden = false
toggle.addEventListener("click", () => {
  preference = document.documentElement.classList.contains("dark") ? "light" : "dark"
  try { localStorage.setItem("theme", preference) } catch {}
  applyTheme()
  if (wave) animateWave()
})

// Project a folded sheet of points. Only draw frames during short transitions.
const wave = document.getElementById("wave")
const ctx = wave?.getContext("2d")
const reducedMotion = matchMedia("(prefers-reduced-motion: reduce)")
let phase = 0
let frame

function drawWave() {
  const w = wave.clientWidth
  const h = wave.clientHeight
  const scale = Math.min(devicePixelRatio, 2)
  if (!w || !h) return
  if (wave.width !== Math.round(w * scale) || wave.height !== Math.round(h * scale)) {
    wave.width = Math.round(w * scale)
    wave.height = Math.round(h * scale)
  }
  ctx.setTransform(scale, 0, 0, scale, 0, 0)
  ctx.clearRect(0, 0, w, h)
  const style = getComputedStyle(wave)
  const columns = Math.max(50, Math.round(w / 7))
  const radius = Math.min(1, w / 480)
  for (let j = 0; j <= 30; j++) {
    const v = j / 30
    ctx.fillStyle = style.getPropertyValue("--chart-" + (5 - Math.floor(v * 4.9)))
    for (let i = 0; i <= columns; i++) {
      const u = i / columns
      const angle = 8.6 * u + 2.9 * v + phase
      const depth = (1 + Math.cos(angle)) / 2
      const x = u * .90 + v * .095
      const y = .68 - .36 * u + .215 * Math.sin(angle) + .22 * (v - .5)
      ctx.globalAlpha = Math.pow(Math.sin(Math.PI * u), .65) * (.36 + .64 * depth)
      ctx.beginPath()
      ctx.arc(x * w, y * h, (.95 + depth * 1.5) * radius, 0, Math.PI * 2)
      ctx.fill()
    }
  }
}

function animateWave() {
  cancelAnimationFrame(frame)
  const start = performance.now()
  const from = phase
  function tick(now) {
    const t = reducedMotion.matches ? 1 : Math.min(1, Math.max(0, now - start) / 1600)
    phase = from + 1.6 * (1 - (1 - t) ** 3)
    drawWave()
    if (t < 1) frame = requestAnimationFrame(tick)
  }
  frame = requestAnimationFrame(tick)
}

if (wave) {
  new ResizeObserver(drawWave).observe(wave)
  animateWave()
}
