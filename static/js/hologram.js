// static/js/hologram.js
// System: chaoscore-site
// WebGL port of the Signal House hologram (godot hns scripts/chaoscore_hologram.gdshader).
//
// Markup: an element with [data-hologram] holding a .holo__canvas <canvas>.
// Without WebGL or this script the static CSS emblem in the same element stays.
// With prefers-reduced-motion one still frame is drawn and nothing animates.
(() => {
  "use strict";

  // Fallback only: the page passes the versioned URL in data-texture.
  const TEXTURE = "/static/img/emblem-512.webp";
  // Emblem placement inside the stage, as fractions of its width/height.
  // Kept in step with the rig SVG (viewBox 1000x1050: centre 500,470, size 620).
  const CENTER_X = 0.5;
  const CENTER_Y = 470 / 1050;
  const SIZE = 0.62; // emblem width / stage width
  const DEPTH = 0.033; // half thickness of the relief, in emblem units
  const SLICES = 12; // side wall layers between the two faces
  const CAMERA = 3.2; // eye distance, in emblem units
  const STILL_TIME = 2.6; // pose used for reduced motion: slight turn, band low on the face
  const MAX_DPR = 2;
  const EXPOSURE = 2.6; // stands in for the HQ level's bloom and tonemapping

  const VERT = `
attribute vec2 aPos;
uniform float uTime, uZ, uGrow;
uniform vec2 uScale, uCenter;
varying vec2 vLocal;
varying vec2 vUv;
void main() {
  vec2 p = aPos * uGrow;
  vLocal = p;
  vUv = vec2(.5 + p.x, .5 - p.y);
  // Keep a readable face toward the viewer while showing the machined edge.
  float a = .36 * sin(uTime * .73);
  float x = cos(a) * p.x - sin(a) * uZ;
  float z = sin(a) * p.x + cos(a) * uZ;
  float y = p.y + .012 * sin(uTime * 1.52);
  float w = (${CAMERA.toFixed(2)} - z) / ${CAMERA.toFixed(2)};
  gl_Position = vec4(vec2(x, y) * uScale + uCenter * w, 0., w);
}`;

  const FRAG = `
#define EXPOSURE ${EXPOSURE.toFixed(2)}
precision highp float; // matches the vertex shader: uTime is shared
uniform sampler2D uTex;
uniform float uTime, uZ, uMode, uLineFade, uGain;
uniform vec2 uTexel;
varying vec2 vLocal;
varying vec2 vUv;
// The lit relief is the emblem's colour, without its dark keyline.
float ink(vec2 uv) {
  vec4 t = texture2D(uTex, uv);
  return smoothstep(.4, .6, t.a) * smoothstep(.3, .42, t.b);
}
void main() {
  bool outside = vUv.x < 0. || vUv.y < 0. || vUv.x > 1. || vUv.y > 1.;
  if (outside && uMode < 1.5) discard;
  float frequency = vLocal.y * 107.;
  float scan = 1. - smoothstep(0., .064, abs(fract(.5 + vLocal.y - uTime * .22) - .5));
  float line = mix(.5 + .5 * sin(6.2831853 * frequency), .5, uLineFade);
  vec3 col;
  if (uMode < .5) {
    // Front and back faces.
    vec4 t = texture2D(uTex, vUv);
    float m = smoothstep(.4, .6, t.a) * smoothstep(.3, .42, t.b);
    vec3 neon = mix(vec3(.023, .53, .84), vec3(.006, .88, 1.53), t.b);
    if (length(vLocal) < .104) neon = vec3(.18, 1.28, 1.97);
    else if (t.r > .83 * t.b) neon = vec3(.42, .68, .92);
    col = neon * (.31 + .28 * line + 1.08 * scan + .09) * .46 * m;
  } else if (uMode < 1.5) {
    // One layer of the side wall: the outline band of the relief.
    float m = ink(vUv);
    vec2 dx = vec2(uTexel.x, 0.), dy = vec2(0., uTexel.y);
    float inner = min(min(ink(vUv + dx), ink(vUv - dx)), min(ink(vUv + dy), ink(vUv - dy)));
    float rim = smoothstep(.027, .033, abs(uZ));
    col = vec3(.006, .32, .69) * (.31 + .28 * line + 1.08 * scan + .09 * rim) * .43 * m * (1. - inner);
  } else {
    // Halo: a coarse mip of the emblem stands in for bloom.
    // Past the texture edge, fade out instead of smearing the clamped edge texels.
    vec2 over = max(-vUv, vUv - 1.);
    float fade = 1. - smoothstep(0., .14, max(over.x, over.y));
    vec4 b = texture2D(uTex, clamp(vUv, 0., 1.), 5.);
    col = vec3(.02, .42, .95) * b.a * (.45 + .55 * b.b) * (1. + .6 * scan) * fade;
  }
  // Godot shows this HDR colour through bloom and tonemapping; approximate both
  // so the neon reads as icy light on a dark page rather than flat blue.
  vec3 c = 1. - exp(-col * uGain * EXPOSURE);
  c = mix(c, vec3(max(c.r, max(c.g, c.b))), .22);
  // Premultiplied: alpha tracks brightness, so the page shows through like additive light.
  gl_FragColor = vec4(c, max(c.r, max(c.g, c.b)));
}`;

  const reduced = window.matchMedia("(prefers-reduced-motion: reduce)");

  function compile(gl, type, src) {
    const s = gl.createShader(type);
    gl.shaderSource(s, src);
    gl.compileShader(s);
    if (!gl.getShaderParameter(s, gl.COMPILE_STATUS)) {
      throw new Error(gl.getShaderInfoLog(s) || "shader compile failed");
    }
    return s;
  }

  function program(gl) {
    const p = gl.createProgram();
    gl.attachShader(p, compile(gl, gl.VERTEX_SHADER, VERT));
    gl.attachShader(p, compile(gl, gl.FRAGMENT_SHADER, FRAG));
    gl.linkProgram(p);
    if (!gl.getProgramParameter(p, gl.LINK_STATUS)) {
      throw new Error(gl.getProgramInfoLog(p) || "program link failed");
    }
    return p;
  }

  function loadImage(src) {
    return new Promise((resolve, reject) => {
      const img = new Image();
      img.onload = () => resolve(img);
      img.onerror = () => reject(new Error("texture failed: " + src));
      img.src = src;
    });
  }

  async function start(root) {
    const canvas = root.querySelector(".holo__canvas");
    if (!canvas) return;
    const gl = canvas.getContext("webgl", { alpha: true, antialias: true, premultipliedAlpha: true });
    if (!gl) return;

    let prog;
    let img;
    try {
      prog = program(gl);
      img = await loadImage(root.dataset.texture || TEXTURE);
    } catch (err) {
      console.warn("hologram:", err);
      return;
    }

    gl.useProgram(prog);
    const u = {};
    for (const name of ["uTime", "uZ", "uGrow", "uScale", "uCenter", "uTex", "uMode", "uLineFade", "uGain", "uTexel"]) {
      u[name] = gl.getUniformLocation(prog, name);
    }
    const buf = gl.createBuffer();
    gl.bindBuffer(gl.ARRAY_BUFFER, buf);
    gl.bufferData(gl.ARRAY_BUFFER, new Float32Array([-.5, -.5, .5, -.5, -.5, .5, .5, .5]), gl.STATIC_DRAW);
    const aPos = gl.getAttribLocation(prog, "aPos");
    gl.enableVertexAttribArray(aPos);
    gl.vertexAttribPointer(aPos, 2, gl.FLOAT, false, 0, 0);

    const tex = gl.createTexture();
    gl.bindTexture(gl.TEXTURE_2D, tex);
    gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA, gl.RGBA, gl.UNSIGNED_BYTE, img);
    gl.generateMipmap(gl.TEXTURE_2D);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.LINEAR_MIPMAP_LINEAR);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.LINEAR);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE);
    gl.uniform1i(u.uTex, 0);
    gl.uniform2f(u.uTexel, 1.6 / img.width, 1.6 / img.height);

    // Additive, like the gdshader's blend_add, on a transparent canvas.
    gl.enable(gl.BLEND);
    gl.blendFunc(gl.ONE, gl.ONE);
    gl.clearColor(0, 0, 0, 0);

    function resize() {
      const dpr = Math.min(window.devicePixelRatio || 1, MAX_DPR);
      const w = Math.max(1, Math.round(canvas.clientWidth * dpr));
      const h = Math.max(1, Math.round(canvas.clientHeight * dpr));
      if (canvas.width !== w || canvas.height !== h) {
        canvas.width = w;
        canvas.height = h;
      }
      gl.viewport(0, 0, w, h);
      const px = SIZE * w; // emblem size in device pixels
      gl.uniform2f(u.uScale, 2 * px / w, 2 * px / h);
      gl.uniform2f(u.uCenter, CENTER_X * 2 - 1, 1 - CENTER_Y * 2);
      // gdshader: fade the lines once they approach pixel size (fwidth of the frequency).
      const f = 107 / px;
      const s = Math.min(1, Math.max(0, (f - .18) / (.75 - .18)));
      gl.uniform1f(u.uLineFade, s * s * (3 - 2 * s));
    }

    function draw(t) {
      gl.clear(gl.COLOR_BUFFER_BIT);
      gl.uniform1f(u.uTime, t);
      // Halo first, a little larger than the relief.
      gl.uniform1f(u.uMode, 2);
      gl.uniform1f(u.uGrow, 1.4);
      gl.uniform1f(u.uZ, 0);
      gl.uniform1f(u.uGain, .6);
      gl.drawArrays(gl.TRIANGLE_STRIP, 0, 4);
      // Side walls between the faces.
      gl.uniform1f(u.uGrow, 1);
      gl.uniform1f(u.uMode, 1);
      gl.uniform1f(u.uGain, 3.2 / SLICES);
      for (let i = 0; i <= SLICES; i++) {
        gl.uniform1f(u.uZ, -DEPTH + 2 * DEPTH * i / SLICES);
        gl.drawArrays(gl.TRIANGLE_STRIP, 0, 4);
      }
      // Back face, then front face (cull disabled in Godot: both are lit).
      gl.uniform1f(u.uMode, 0);
      gl.uniform1f(u.uGain, 1);
      for (const z of [-DEPTH, DEPTH]) {
        gl.uniform1f(u.uZ, z);
        gl.drawArrays(gl.TRIANGLE_STRIP, 0, 4);
      }
    }

    let frame = 0;
    let visible = true;
    const t0 = performance.now();

    function tick(now) {
      frame = 0;
      if (!canvas.isConnected) return stop();
      resize();
      draw((now - t0) / 1000);
      schedule();
    }

    function schedule() {
      if (!frame && visible && !reduced.matches) frame = requestAnimationFrame(tick);
    }

    function still() {
      resize();
      draw(STILL_TIME);
    }

    function refresh() {
      if (reduced.matches) {
        if (frame) cancelAnimationFrame(frame);
        frame = 0;
        still();
      } else {
        schedule();
      }
    }

    const io = new IntersectionObserver((entries) => {
      visible = entries.some((e) => e.isIntersecting);
      refresh();
    });
    io.observe(root);
    const ro = new ResizeObserver(() => { if (reduced.matches) still(); });
    ro.observe(canvas);
    reduced.addEventListener("change", refresh);

    function stop() {
      live.delete(root);
      if (frame) cancelAnimationFrame(frame);
      io.disconnect();
      ro.disconnect();
      reduced.removeEventListener("change", refresh);
      const lose = gl.getExtension("WEBGL_lose_context");
      if (lose) lose.loseContext();
    }

    still();
    root.classList.add("holo--live");
    refresh();
    live.set(root, stop);
  }

  // Running holograms and how to stop each; a swapped-out one frees its context.
  const live = new Map();
  const started = new WeakSet();
  function scan(scope) {
    for (const [root, stop] of live) {
      if (!root.isConnected) {
        live.delete(root);
        stop();
      }
    }
    const nodes = scope.querySelectorAll ? scope.querySelectorAll("[data-hologram]") : [];
    for (const el of nodes) {
      if (started.has(el)) continue;
      started.add(el);
      start(el);
    }
  }

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", () => scan(document));
  } else {
    scan(document);
  }
  // hx-boost swaps the body on navigation; pick up a hologram in new content.
  document.addEventListener("htmx:load", (e) => scan(e.detail.elt));
})();
