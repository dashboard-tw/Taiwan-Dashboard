// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import * as THREE from 'three'
import { OrbitControls } from 'three/examples/jsm/controls/OrbitControls.js'
import { Line2 } from 'three/examples/jsm/lines/Line2.js'
import { LineGeometry } from 'three/examples/jsm/lines/LineGeometry.js'
import { LineMaterial } from 'three/examples/jsm/lines/LineMaterial.js'
import { RoomEnvironment } from 'three/examples/jsm/environments/RoomEnvironment.js'
import { feature, mesh } from 'topojson-client'
import type { GeometryCollection, Topology } from 'topojson-specification'
import countries from 'world-atlas/countries-50m.json'

const RAD = Math.PI / 180
const EARTH_KM = 6371
const EARTH_SPIN = 7.2921159e-5
const TAIWAN_ID = '158'
const HOME_DISTANCE = 4.2

export function lonLat(lon: number, lat: number, r = 1, out = new THREE.Vector3()) {
  const a = lon * RAD
  const b = lat * RAD
  return out.set(r * Math.cos(b) * Math.cos(a), r * Math.sin(b), -r * Math.cos(b) * Math.sin(a))
}

function ecefToScene(x: number, y: number, z: number, out: THREE.Vector3) {
  return out.set(x / EARTH_KM, z / EARTH_KM, -y / EARTH_KM)
}

// sunDirection 用簡化的太陽位置公式，回傳場景座標的太陽方向
export function sunDirection(t: number, out = new THREE.Vector3()) {
  const d = t / 86400000 + 2440587.5 - 2451545.0
  const g = (357.529 + 0.98560028 * d) * RAD
  const q = 280.459 + 0.98564736 * d
  const L = (q + 1.915 * Math.sin(g) + 0.02 * Math.sin(2 * g)) * RAD
  const e = (23.439 - 0.00000036 * d) * RAD
  const ra = Math.atan2(Math.cos(e) * Math.sin(L), Math.cos(L))
  const dec = Math.asin(Math.sin(e) * Math.sin(L))
  const gmst = (280.46061837 + 360.98564736629 * d) * RAD
  return lonLat((ra - gmst) / RAD, dec / RAD, 1, out)
}

type Ring = number[][]

function polygons(geo: ReturnType<typeof feature>): Ring[][] {
  const out: Ring[][] = []
  for (const f of 'features' in geo ? geo.features : [geo]) {
    const gm = f.geometry
    if (gm?.type === 'Polygon') out.push(gm.coordinates)
    if (gm?.type === 'MultiPolygon') out.push(...gm.coordinates)
  }
  return out
}

function tracePolys(g: CanvasRenderingContext2D, polys: Ring[][], W: number, H: number) {
  g.beginPath()
  for (const poly of polys)
    for (const ring of poly) {
      ring.forEach(([lon, lat], k) => {
        const x = ((lon! + 180) / 360) * W
        const y = ((90 - lat!) / 180) * H
        if (k === 0) g.moveTo(x, y)
        else g.lineTo(x, y)
      })
      g.closePath()
    }
}

function traceLines(g: CanvasRenderingContext2D, lines: number[][][], W: number, H: number) {
  g.beginPath()
  for (const line of lines) {
    let px = 0
    line.forEach(([lon, lat], k) => {
      const x = ((lon! + 180) / 360) * W
      const y = ((90 - lat!) / 180) * H
      if (k === 0 || Math.abs(x - px) > W / 2) g.moveTo(x, y)
      else g.lineTo(x, y)
      px = x
    })
  }
}

// earthTextures 畫出地表顏色和陸地遮罩，陸地遮罩給海面反光用
function earthTextures() {
  const topo = countries as unknown as Topology
  const obj = topo.objects.countries as GeometryCollection
  const all = polygons(feature(topo, obj))
  const taiwan = polygons(
    feature(topo, { ...obj, geometries: obj.geometries.filter((g) => g.id === TAIWAN_ID) }),
  )
  const borders = mesh(topo, obj, (a, b) => a !== b).coordinates

  const W = 4096
  const H = 2048
  const c = document.createElement('canvas')
  c.width = W
  c.height = H
  const g = c.getContext('2d')!
  const ocean = g.createLinearGradient(0, 0, 0, H)
  ocean.addColorStop(0, '#0b2640')
  ocean.addColorStop(0.5, '#0d3150')
  ocean.addColorStop(1, '#0b2640')
  g.fillStyle = ocean
  g.fillRect(0, 0, W, H)
  g.strokeStyle = 'rgba(140, 190, 230, 0.08)'
  g.lineWidth = 1.5
  for (let lon = -180; lon <= 180; lon += 15) {
    const x = ((lon + 180) / 360) * W
    g.beginPath()
    g.moveTo(x, 0)
    g.lineTo(x, H)
    g.stroke()
  }
  for (let lat = -75; lat <= 75; lat += 15) {
    const y = ((90 - lat) / 180) * H
    g.beginPath()
    g.moveTo(0, y)
    g.lineTo(W, y)
    g.stroke()
  }
  tracePolys(g, all, W, H)
  const land = g.createLinearGradient(0, 0, 0, H)
  land.addColorStop(0, '#2a4a63')
  land.addColorStop(0.5, '#1f4058')
  land.addColorStop(1, '#2a4a63')
  g.fillStyle = land
  g.fill('evenodd')
  g.strokeStyle = 'rgba(150, 205, 240, 0.85)'
  g.lineWidth = 2.2
  g.stroke()
  traceLines(g, borders, W, H)
  g.strokeStyle = 'rgba(150, 205, 240, 0.4)'
  g.lineWidth = 1.4
  g.stroke()
  tracePolys(g, taiwan, W, H)
  g.fillStyle = '#d9b84a'
  g.fill()
  g.strokeStyle = '#fde68a'
  g.lineWidth = 2
  g.stroke()

  const m = document.createElement('canvas')
  m.width = 1024
  m.height = 512
  const mg = m.getContext('2d')!
  mg.fillStyle = '#000'
  mg.fillRect(0, 0, 1024, 512)
  tracePolys(mg, all, 1024, 512)
  mg.fillStyle = '#fff'
  mg.fill('evenodd')

  const day = new THREE.CanvasTexture(c)
  day.colorSpace = THREE.SRGBColorSpace
  day.anisotropy = 8
  return { day, mask: new THREE.CanvasTexture(m) }
}

function glowSprite(): THREE.CanvasTexture {
  const c = document.createElement('canvas')
  c.width = c.height = 64
  const g = c.getContext('2d')!
  const r = g.createRadialGradient(32, 32, 0, 32, 32, 32)
  r.addColorStop(0, 'rgba(255,255,255,1)')
  r.addColorStop(0.22, 'rgba(255,255,255,0.95)')
  r.addColorStop(0.45, 'rgba(255,255,255,0.28)')
  r.addColorStop(1, 'rgba(255,255,255,0)')
  g.fillStyle = r
  g.fillRect(0, 0, 64, 64)
  return new THREE.CanvasTexture(c)
}

function ringSprite(): THREE.CanvasTexture {
  const c = document.createElement('canvas')
  c.width = c.height = 128
  const g = c.getContext('2d')!
  g.strokeStyle = '#ffffff'
  g.lineWidth = 7
  g.beginPath()
  g.arc(64, 64, 50, 0, Math.PI * 2)
  g.stroke()
  g.lineWidth = 5
  for (let k = 0; k < 4; k++) {
    const a = (k * Math.PI) / 2
    g.beginPath()
    g.moveTo(64 + Math.cos(a) * 54, 64 + Math.sin(a) * 54)
    g.lineTo(64 + Math.cos(a) * 64, 64 + Math.sin(a) * 64)
    g.stroke()
  }
  return new THREE.CanvasTexture(c)
}

const EARTH_VS = `
varying vec2 vUv;
varying vec3 vNormal;
varying vec3 vWorld;
void main() {
  vUv = uv;
  vNormal = normalize((modelMatrix * vec4(normal, 0.0)).xyz);
  vec4 w = modelMatrix * vec4(position, 1.0);
  vWorld = w.xyz;
  gl_Position = projectionMatrix * viewMatrix * w;
}`

const EARTH_FS = `
uniform sampler2D day;
uniform sampler2D mask;
uniform vec3 sun;
varying vec2 vUv;
varying vec3 vNormal;
varying vec3 vWorld;
void main() {
  vec3 n = normalize(vNormal);
  vec3 v = normalize(cameraPosition - vWorld);
  vec3 base = texture2D(day, vUv).rgb;
  float landMask = texture2D(mask, vUv).r;
  float d = dot(n, sun);
  float lit = smoothstep(-0.18, 0.22, d);
  vec3 dayCol = base * (0.62 + 0.7 * max(d, 0.0));
  float lum = dot(base, vec3(0.299, 0.587, 0.114));
  vec3 nightCol = base * 0.26 + vec3(0.25, 0.62, 1.0) * smoothstep(0.32, 0.62, lum) * 0.5;
  vec3 col = mix(nightCol, dayCol, lit);
  vec3 h = normalize(sun + v);
  float spec = pow(max(dot(n, h), 0.0), 110.0) * (1.0 - landMask) * lit;
  col += vec3(0.75, 0.85, 1.0) * spec * 0.32;
  float dusk = exp(-pow(d / 0.12, 2.0));
  col += vec3(0.55, 0.25, 0.08) * dusk * 0.07;
  float rim = pow(1.0 - max(dot(n, v), 0.0), 3.0);
  col += vec3(0.25, 0.55, 1.0) * rim * (0.25 + 0.6 * lit);
  gl_FragColor = vec4(col, 1.0);
  #include <colorspace_fragment>
}`

const ATMOSPHERE_VS = `
varying vec3 vNormal;
varying vec3 vWorld;
void main() {
  vNormal = normalize((modelMatrix * vec4(normal, 0.0)).xyz);
  vec4 w = modelMatrix * vec4(position, 1.0);
  vWorld = w.xyz;
  gl_Position = projectionMatrix * viewMatrix * w;
}`

const ATMOSPHERE_FS = `
uniform vec3 sun;
varying vec3 vNormal;
varying vec3 vWorld;
void main() {
  vec3 n = normalize(vNormal);
  vec3 v = normalize(cameraPosition - vWorld);
  float g = clamp(-dot(n, v) / 0.34, 0.0, 1.0);
  float lit = 0.25 + 0.75 * smoothstep(-0.35, 0.4, dot(n, sun));
  gl_FragColor = vec4(vec3(0.32, 0.66, 1.0) * pow(g, 2.6) * 0.75 * lit, 1.0);
}`

const POINTS_VS = `
attribute vec3 next;
attribute vec3 color;
attribute float vis;
uniform float u;
uniform float size;
uniform float sel;
uniform float hideSel;
uniform float dim;
varying vec3 vColor;
void main() {
  float id = float(gl_VertexID);
  bool isSel = abs(id - sel) < 0.5;
  if (vis < 0.5 || (isSel && hideSel > 0.5)) {
    gl_Position = vec4(2.0, 2.0, 2.0, 1.0);
    gl_PointSize = 0.0;
    vColor = vec3(0.0);
    return;
  }
  vec4 mv = modelViewMatrix * vec4(mix(position, next, u), 1.0);
  float s = clamp(size * 0.6 / -mv.z, 2.6, 14.0);
  vColor = color * (isSel ? 1.0 : dim);
  if (isSel) { s *= 1.8; vColor = vec3(1.0); }
  gl_PointSize = s;
  gl_Position = projectionMatrix * mv;
}`

const POINTS_FS = `
uniform sampler2D map;
varying vec3 vColor;
void main() {
  vec4 t = texture2D(map, gl_PointCoord);
  gl_FragColor = vec4(vColor, 1.0) * t;
}`

const STARS_VS = `
attribute float mag;
attribute vec3 tint;
uniform float scale;
varying vec3 vTint;
varying float vMag;
void main() {
  vTint = tint;
  vMag = mag;
  gl_PointSize = (0.8 + mag * 2.2) * scale;
  gl_Position = projectionMatrix * modelViewMatrix * vec4(position, 1.0);
}`

const STARS_FS = `
varying vec3 vTint;
varying float vMag;
void main() {
  float d = length(gl_PointCoord - 0.5);
  float a = smoothstep(0.5, 0.0, d);
  gl_FragColor = vec4(vTint * a * (0.35 + vMag * 0.65), 1.0);
}`

interface Frame {
  t: number
  buf: Float32Array
}

export type FrameSource = (t: number) => Promise<Float32Array>

export class SatGlobe {
  private renderer: THREE.WebGLRenderer
  private scene = new THREE.Scene()
  private camera: THREE.PerspectiveCamera
  private controls: OrbitControls
  private earthMat: THREE.ShaderMaterial
  private atmoMat: THREE.ShaderMaterial
  private points: THREE.Points
  private pointsMat: THREE.ShaderMaterial
  private posAttr: THREE.BufferAttribute
  private nextAttr: THREE.BufferAttribute
  private colorAttr: THREE.BufferAttribute
  private visAttr: THREE.BufferAttribute
  private ring: Line2
  private ringMat: LineMaterial
  private trackPast: Line2
  private trackFuture: Line2
  private trackMats: LineMaterial[]
  private footprint: THREE.LineLoop
  private nadir: THREE.Line
  private marker: THREE.Sprite
  private home: THREE.Sprite
  private sunLight: THREE.DirectionalLight
  private model: THREE.Object3D | null = null
  private starsMat: THREE.ShaderMaterial
  private raf = 0
  private observer: ResizeObserver
  private down: { x: number; y: number } | null = null
  private el: HTMLElement
  private n = 0
  private frames: Frame[] = []
  private shown: [Frame, Frame] | null = null
  private pending = false
  private generation = 0
  private source: FrameSource | null = null
  private pick: number | null = null
  private ringT = 0
  private following = false
  private flying = 0
  private hoverAt = 0
  private stalled = false
  private tmp = new THREE.Vector3()
  private tmp2 = new THREE.Vector3()
  private satPos = new THREE.Vector3()
  private satVel = new THREE.Vector3()
  private sun = new THREE.Vector3()
  private lastSun = -Infinity
  private flyFrom = { target: new THREE.Vector3(), offset: new THREE.Vector3() }
  private flyTo = { target: new THREE.Vector3(), offset: new THREE.Vector3(), min: 1 }
  private flyStart = 0

  step = 2000
  clock: () => number = () => Date.now()
  onPick: ((i: number | null) => void) | null = null
  onHover: ((i: number | null, x: number, y: number) => void) | null = null
  onFollowEnd: (() => void) | null = null
  onStall: ((stalled: boolean) => void) | null = null

  constructor(el: HTMLElement) {
    this.el = el
    this.renderer = new THREE.WebGLRenderer({
      antialias: true,
      alpha: false,
      powerPreference: 'high-performance',
    })
    this.renderer.setPixelRatio(Math.min(window.devicePixelRatio, 2))
    this.renderer.setClearColor('#010309')
    el.appendChild(this.renderer.domElement)

    this.camera = new THREE.PerspectiveCamera(38, 1, 0.05, 400)
    this.camera.position.copy(lonLat(121, 18, HOME_DISTANCE))
    this.controls = new OrbitControls(this.camera, this.renderer.domElement)
    this.controls.enableDamping = true
    this.controls.dampingFactor = 0.08
    this.controls.enablePan = false
    this.controls.minDistance = 1.25
    this.controls.maxDistance = 18
    this.controls.rotateSpeed = 0.45
    this.controls.zoomSpeed = 0.9
    this.controls.addEventListener('start', () => {
      this.flying = 0
      this.controls.minDistance = this.flyTo.min
    })

    const tex = earthTextures()
    this.earthMat = new THREE.ShaderMaterial({
      uniforms: { day: { value: tex.day }, mask: { value: tex.mask }, sun: { value: this.sun } },
      vertexShader: EARTH_VS,
      fragmentShader: EARTH_FS,
    })
    this.scene.add(new THREE.Mesh(new THREE.SphereGeometry(1, 160, 120), this.earthMat))

    this.atmoMat = new THREE.ShaderMaterial({
      uniforms: { sun: { value: this.sun } },
      vertexShader: ATMOSPHERE_VS,
      fragmentShader: ATMOSPHERE_FS,
      side: THREE.BackSide,
      blending: THREE.AdditiveBlending,
      transparent: true,
      depthWrite: false,
    })
    this.scene.add(new THREE.Mesh(new THREE.SphereGeometry(1.06, 96, 64), this.atmoMat))

    const STARS = 5000
    const sp = new Float32Array(STARS * 3)
    const sm = new Float32Array(STARS)
    const st = new Float32Array(STARS * 3)
    const tints = [
      [0.75, 0.82, 1.0],
      [1.0, 1.0, 1.0],
      [1.0, 0.92, 0.8],
      [1.0, 0.8, 0.65],
    ]
    for (let i = 0; i < STARS; i++) {
      const v = this.tmp.randomDirection().multiplyScalar(150 + Math.random() * 80)
      sp.set([v.x, v.y, v.z], i * 3)
      sm[i] = Math.pow(Math.random(), 4)
      st.set(tints[Math.floor(Math.random() * tints.length)]!, i * 3)
    }
    const sg = new THREE.BufferGeometry()
    sg.setAttribute('position', new THREE.BufferAttribute(sp, 3))
    sg.setAttribute('mag', new THREE.BufferAttribute(sm, 1))
    sg.setAttribute('tint', new THREE.BufferAttribute(st, 3))
    this.starsMat = new THREE.ShaderMaterial({
      uniforms: { scale: { value: 1 } },
      vertexShader: STARS_VS,
      fragmentShader: STARS_FS,
      transparent: true,
      depthWrite: false,
      blending: THREE.AdditiveBlending,
    })
    this.scene.add(new THREE.Points(sg, this.starsMat))

    const geoRing = new THREE.BufferGeometry().setFromPoints(
      Array.from({ length: 361 }, (_, k) => lonLat(k, 0, 42164 / EARTH_KM)),
    )
    this.scene.add(
      new THREE.Line(
        geoRing,
        new THREE.LineBasicMaterial({ color: '#fb923c', transparent: true, opacity: 0.12 }),
      ),
    )

    const pg = new THREE.BufferGeometry()
    this.posAttr = new THREE.BufferAttribute(new Float32Array(3), 3)
    this.nextAttr = new THREE.BufferAttribute(new Float32Array(3), 3)
    this.colorAttr = new THREE.BufferAttribute(new Float32Array(3), 3)
    this.visAttr = new THREE.BufferAttribute(new Uint8Array(1), 1, true)
    pg.setAttribute('position', this.posAttr)
    pg.setAttribute('next', this.nextAttr)
    pg.setAttribute('color', this.colorAttr)
    pg.setAttribute('vis', this.visAttr)
    pg.setDrawRange(0, 0)
    this.pointsMat = new THREE.ShaderMaterial({
      uniforms: {
        u: { value: 0 },
        size: { value: 40 },
        sel: { value: -1 },
        hideSel: { value: 0 },
        dim: { value: 1 },
        map: { value: glowSprite() },
      },
      vertexShader: POINTS_VS,
      fragmentShader: POINTS_FS,
      transparent: true,
      depthWrite: false,
      blending: THREE.AdditiveBlending,
    })
    this.points = new THREE.Points(pg, this.pointsMat)
    this.points.frustumCulled = false
    this.scene.add(this.points)

    this.ringMat = new LineMaterial({
      color: 0xe0f2fe,
      linewidth: 1.6,
      transparent: true,
      opacity: 0.85,
      depthWrite: false,
    })
    this.ring = new Line2(new LineGeometry(), this.ringMat)
    this.ring.visible = false
    this.scene.add(this.ring)

    const past = new LineMaterial({
      color: 0x67e8f9,
      linewidth: 1.4,
      transparent: true,
      opacity: 0.45,
      dashed: true,
      dashSize: 0.012,
      gapSize: 0.01,
      depthWrite: false,
    })
    const future = new LineMaterial({
      color: 0x67e8f9,
      linewidth: 2.2,
      transparent: true,
      opacity: 0.9,
      depthWrite: false,
    })
    this.trackMats = [past, future]
    this.trackPast = new Line2(new LineGeometry(), past)
    this.trackFuture = new Line2(new LineGeometry(), future)
    this.trackPast.visible = this.trackFuture.visible = false
    this.scene.add(this.trackPast, this.trackFuture)

    const fp = new THREE.BufferGeometry()
    fp.setAttribute('position', new THREE.BufferAttribute(new Float32Array(128 * 3), 3))
    this.footprint = new THREE.LineLoop(
      fp,
      new THREE.LineBasicMaterial({ color: '#67e8f9', transparent: true, opacity: 0.55 }),
    )
    this.footprint.visible = false
    this.footprint.frustumCulled = false
    this.scene.add(this.footprint)

    const ng = new THREE.BufferGeometry()
    ng.setAttribute('position', new THREE.BufferAttribute(new Float32Array(6), 3))
    this.nadir = new THREE.Line(
      ng,
      new THREE.LineBasicMaterial({ color: '#a5f3fc', transparent: true, opacity: 0.35 }),
    )
    this.nadir.visible = false
    this.nadir.frustumCulled = false
    this.scene.add(this.nadir)

    this.marker = new THREE.Sprite(
      new THREE.SpriteMaterial({ map: ringSprite(), depthTest: false, sizeAttenuation: false }),
    )
    this.marker.scale.setScalar(0.05)
    this.marker.visible = false
    this.marker.renderOrder = 10
    this.scene.add(this.marker)

    this.home = new THREE.Sprite(
      new THREE.SpriteMaterial({
        map: glowSprite(),
        color: '#fde047',
        sizeAttenuation: false,
        depthWrite: false,
        transparent: true,
        blending: THREE.AdditiveBlending,
      }),
    )
    this.home.position.copy(lonLat(120.96, 23.7, 1.004))
    this.home.scale.setScalar(0.03)
    this.scene.add(this.home)

    const pmrem = new THREE.PMREMGenerator(this.renderer)
    this.scene.environment = pmrem.fromScene(new RoomEnvironment(), 0.04).texture
    this.scene.environmentIntensity = 0.45
    pmrem.dispose()

    this.sunLight = new THREE.DirectionalLight('#fff7ea', 3.2)
    this.scene.add(this.sunLight, this.sunLight.target)
    this.scene.add(new THREE.AmbientLight('#9fb6d6', 0.55))

    const canvas = this.renderer.domElement
    canvas.addEventListener('pointerdown', this.handleDown)
    canvas.addEventListener('pointerup', this.handleUp)
    canvas.addEventListener('pointermove', this.handleMove)
    canvas.addEventListener('pointerleave', this.handleLeave)
    this.observer = new ResizeObserver(() => this.resize())
    this.observer.observe(el)
    this.resize()
    this.loop()
  }

  private resize() {
    const w = this.el.clientWidth
    const h = this.el.clientHeight
    if (!w || !h) return
    this.renderer.setSize(w, h, false)
    this.camera.aspect = w / h
    this.camera.updateProjectionMatrix()
    for (const m of [this.ringMat, ...this.trackMats]) m.resolution.set(w, h)
    this.starsMat.uniforms.scale!.value = this.renderer.getPixelRatio()
    this.pointsMat.uniforms.size!.value = (this.renderer.getPixelRatio() * h) / 22
  }

  // setCount 準備好放所有衛星的緩衝區，之後只更新內容
  setCount(n: number) {
    this.n = n
    this.posAttr = new THREE.BufferAttribute(new Float32Array(n * 3), 3)
    this.nextAttr = new THREE.BufferAttribute(new Float32Array(n * 3), 3)
    this.colorAttr = new THREE.BufferAttribute(new Float32Array(n * 3), 3)
    this.visAttr = new THREE.BufferAttribute(new Uint8Array(n).fill(255), 1, true)
    for (const a of [this.posAttr, this.nextAttr]) a.setUsage(THREE.DynamicDrawUsage)
    const g = this.points.geometry
    g.setAttribute('position', this.posAttr)
    g.setAttribute('next', this.nextAttr)
    g.setAttribute('color', this.colorAttr)
    g.setAttribute('vis', this.visAttr)
    g.setDrawRange(0, n)
    this.resetFrames()
  }

  setColors(colors: Float32Array) {
    ;(this.colorAttr.array as Float32Array).set(colors)
    this.colorAttr.needsUpdate = true
  }

  setVisible(mask: Uint8Array) {
    ;(this.visAttr.array as Uint8Array).set(mask)
    this.visAttr.needsUpdate = true
  }

  setSource(fn: FrameSource) {
    this.source = fn
    this.resetFrames()
  }

  // resetFrames 在時間跳躍或改變速度後清掉預先算好的位置
  resetFrames() {
    this.generation++
    this.frames = []
    this.pending = false
  }

  private request(t: number) {
    if (!this.source || this.pending) return
    this.pending = true
    const gen = this.generation
    this.source(t).then(
      (buf) => {
        if (gen !== this.generation) return
        this.pending = false
        this.frames.push({ t, buf })
      },
      () => {
        if (gen === this.generation) this.pending = false
      },
    )
  }

  private updateFrames(t: number): number {
    const f = this.frames
    if (!f.length) {
      this.request(t)
      return 0
    }
    const last = f[f.length - 1]!
    if (t < f[0]!.t - this.step || t > last.t + this.step * 4) {
      this.resetFrames()
      this.request(t)
      return 0
    }
    while (f.length > 2 && t >= f[1]!.t) f.shift()
    if (last.t < t + this.step * 3) this.request(last.t + this.step)
    const a = f[0]!
    const b = f[1] ?? a
    if (!this.shown || this.shown[0] !== a || this.shown[1] !== b) {
      ;(this.posAttr.array as Float32Array).set(a.buf)
      ;(this.nextAttr.array as Float32Array).set(b.buf)
      this.posAttr.needsUpdate = true
      this.nextAttr.needsUpdate = true
      this.shown = [a, b]
    }
    const stalled = b === a || t > b.t + 250
    if (stalled !== this.stalled) {
      this.stalled = stalled
      this.onStall?.(stalled)
    }
    if (b === a) return 0
    return Math.min(1, Math.max(0, (t - a.t) / (b.t - a.t)))
  }

  get ready() {
    return this.shown !== null
  }

  private loop = () => {
    this.raf = requestAnimationFrame(this.loop)
    const t = this.clock()
    const u = this.updateFrames(t)
    this.pointsMat.uniforms.u!.value = u
    if (Math.abs(t - this.lastSun) > 1000) {
      sunDirection(t, this.sun)
      this.sunLight.position.copy(this.sun).multiplyScalar(50)
      this.lastSun = t
    }
    if (this.ring.visible) this.ring.rotation.y = (-EARTH_SPIN * (t - this.ringT)) / 1000
    const has = this.placeSelected(u)
    if (this.following && has && !this.flying) {
      this.tmp.copy(this.satPos).sub(this.controls.target)
      this.controls.target.add(this.tmp)
      this.camera.position.add(this.tmp)
    }
    if (this.flying) this.stepFly()
    this.controls.update()
    this.home.scale.setScalar(0.022 + Math.sin(performance.now() / 500) * 0.006)
    this.renderer.render(this.scene, this.camera)
  }

  private placeSelected(u: number): boolean {
    const i = this.pick
    const s = this.shown
    let ok = false
    if (i !== null && s && i < this.n) {
      const k = i * 3
      const a = s[0].buf
      const b = s[1].buf
      this.satPos.set(
        a[k]! + (b[k]! - a[k]!) * u,
        a[k + 1]! + (b[k + 1]! - a[k + 1]!) * u,
        a[k + 2]! + (b[k + 2]! - a[k + 2]!) * u,
      )
      ok = this.satPos.lengthSq() > 0.5
      if (s[1] !== s[0])
        this.satVel.set(b[k]! - a[k]!, b[k + 1]! - a[k + 1]!, b[k + 2]! - a[k + 2]!)
    }
    const dist = this.camera.position.distanceTo(this.satPos)
    this.marker.visible = ok && (!this.model || dist > 0.4)
    this.footprint.visible = ok
    this.nadir.visible = ok
    if (this.model) this.model.visible = ok
    if (!ok) return false
    this.marker.position.copy(this.satPos)
    this.updateFootprint()
    if (this.model) this.placeModel()
    return true
  }

  private updateFootprint() {
    const p = this.satPos
    const lambda = Math.acos(Math.min(1, 1 / p.length()))
    const up = this.tmp.copy(p).normalize()
    const e1 = this.tmp2.set(0, 1, 0).cross(up)
    if (e1.lengthSq() < 1e-6) e1.set(1, 0, 0)
    e1.normalize()
    const e2 = new THREE.Vector3().crossVectors(up, e1)
    const attr = this.footprint.geometry.attributes.position!
    const arr = attr.array as Float32Array
    const c = Math.cos(lambda) * 1.002
    const s = Math.sin(lambda) * 1.002
    for (let k = 0; k < 128; k++) {
      const a = (k / 128) * Math.PI * 2
      const ca = Math.cos(a) * s
      const sa = Math.sin(a) * s
      arr[k * 3] = up.x * c + e1.x * ca + e2.x * sa
      arr[k * 3 + 1] = up.y * c + e1.y * ca + e2.y * sa
      arr[k * 3 + 2] = up.z * c + e1.z * ca + e2.z * sa
    }
    attr.needsUpdate = true
    const nattr = this.nadir.geometry.attributes.position!
    ;(nattr.array as Float32Array).set([p.x, p.y, p.z, up.x * 1.002, up.y * 1.002, up.z * 1.002])
    nattr.needsUpdate = true
  }

  private placeModel() {
    const m = this.model!
    m.position.copy(this.satPos)
    const up = this.tmp.copy(this.satPos).normalize()
    const fwd = this.tmp2.copy(this.satVel)
    fwd.addScaledVector(up, -fwd.dot(up))
    if (fwd.lengthSq() < 1e-12) fwd.set(0, 1, 0).cross(up)
    fwd.normalize()
    const side = new THREE.Vector3().crossVectors(fwd, up)
    m.quaternion.setFromRotationMatrix(new THREE.Matrix4().makeBasis(fwd, up, side))
    const dist = this.camera.position.distanceTo(this.satPos)
    const k = THREE.MathUtils.clamp(Math.log(dist / 0.06) / Math.log(0.6 / 0.06), 0, 1)
    m.scale.setScalar(dist * (0.3 + (0.03 - 0.3) * k))
  }

  // select 選取一顆衛星，null 表示取消
  select(i: number | null) {
    this.pick = i
    this.pointsMat.uniforms.sel!.value = i ?? -1
    this.pointsMat.uniforms.dim!.value = i === null ? 1 : 0.6
    if (i === null) {
      this.setRing(null, 0)
      this.setTrack(null, 0)
      this.setModel(null)
      if (this.following) this.follow(false)
    }
  }

  setModel(m: THREE.Object3D | null) {
    if (this.model) this.scene.remove(this.model)
    this.model = m
    this.pointsMat.uniforms.hideSel!.value = m ? 1 : 0
    if (m) {
      m.visible = false
      this.scene.add(m)
    }
  }

  setRing(xyz: Float32Array | null, t: number) {
    this.ring.visible = !!xyz && xyz.length > 6
    if (!xyz || !this.ring.visible) return
    const pts = new Float32Array(xyz.length)
    for (let i = 0; i < xyz.length; i += 3) {
      ecefToScene(xyz[i]!, xyz[i + 1]!, xyz[i + 2]!, this.tmp)
      pts[i] = this.tmp.x
      pts[i + 1] = this.tmp.y
      pts[i + 2] = this.tmp.z
    }
    this.ring.geometry.dispose()
    const g = new LineGeometry()
    g.setPositions(pts)
    this.ring.geometry = g
    this.ring.rotation.y = 0
    this.ringT = t
  }

  setTrack(pts: Float32Array | null, split: number) {
    const total = pts ? pts.length / 3 : 0
    this.trackPast.visible = total > 2 && split > 1
    this.trackFuture.visible = total > 2 && total - split > 1
    if (!pts || total <= 2) return
    const set = (line: Line2, arr: Float32Array) => {
      line.geometry.dispose()
      const g = new LineGeometry()
      if (arr.length >= 6) g.setPositions(arr)
      line.geometry = g
      line.computeLineDistances()
    }
    set(this.trackPast, pts.slice(0, (split + 1) * 3))
    set(this.trackFuture, pts.slice(Math.max(0, split - 1) * 3))
  }

  setAccent(hex: string) {
    for (const m of this.trackMats) m.color.set(hex)
    ;(this.footprint.material as THREE.LineBasicMaterial).color.set(hex)
  }

  // follow 讓鏡頭飛到選取的衛星旁邊，之後跟著衛星移動
  follow(on: boolean) {
    if (on === this.following) return
    this.following = on
    if (on && this.pick !== null) {
      const up = this.satPos.clone().normalize()
      const back = this.satVel.clone().normalize().multiplyScalar(-1)
      const side = new THREE.Vector3().crossVectors(up, back).normalize()
      const offset = up
        .multiplyScalar(0.016)
        .addScaledVector(back, 0.03)
        .addScaledVector(side, 0.016)
      this.fly(this.satPos.clone(), offset, 0.004)
    } else {
      const dir = this.camera.position.clone().normalize()
      this.fly(new THREE.Vector3(), dir.multiplyScalar(HOME_DISTANCE), 1.25)
      this.onFollowEnd?.()
    }
  }

  get isFollowing() {
    return this.following
  }

  private fly(target: THREE.Vector3, offset: THREE.Vector3, min: number) {
    this.flyFrom.target.copy(this.controls.target)
    this.flyFrom.offset.copy(this.camera.position).sub(this.controls.target)
    this.flyTo.target.copy(target)
    this.flyTo.offset.copy(offset)
    this.flyTo.min = min
    this.controls.minDistance = Math.min(this.controls.minDistance, min, offset.length())
    this.camera.near = min < 1 ? 0.0004 : 0.05
    this.camera.updateProjectionMatrix()
    this.flyStart = performance.now()
    this.flying = 1
  }

  private stepFly() {
    const t = Math.min(1, (performance.now() - this.flyStart) / 1600)
    const e = t < 0.5 ? 4 * t * t * t : 1 - (-2 * t + 2) ** 3 / 2
    const target = this.following ? this.satPos : this.flyTo.target
    this.controls.target.copy(this.flyFrom.target).lerp(target, e)
    const lf = Math.max(1e-6, this.flyFrom.offset.length())
    const lt = Math.max(1e-6, this.flyTo.offset.length())
    const dir = this.tmp
      .copy(this.flyFrom.offset)
      .normalize()
      .lerp(this.tmp2.copy(this.flyTo.offset).normalize(), e)
    if (dir.lengthSq() < 1e-8) dir.copy(this.flyTo.offset)
    dir.normalize()
    const len = Math.exp(Math.log(lf) + (Math.log(lt) - Math.log(lf)) * e)
    this.camera.position.copy(this.controls.target).addScaledVector(dir, len)
    if (t >= 1) {
      this.flying = 0
      this.controls.minDistance = this.flyTo.min
    }
  }

  // lookAt 把鏡頭轉到場景座標這個點的上方，距離不變
  lookAt(p: THREE.Vector3) {
    if (this.following) return
    const d = Math.max(this.camera.position.length(), 2.2)
    this.fly(new THREE.Vector3(), p.clone().normalize().multiplyScalar(d), 1.25)
  }

  lookAtIndex(i: number) {
    const s = this.shown
    if (!s) return
    const a = s[0].buf
    const p = new THREE.Vector3(a[i * 3]!, a[i * 3 + 1]!, a[i * 3 + 2]!)
    if (p.lengthSq() > 0.5) this.lookAt(p)
  }

  lookAtLonLat(lon: number, lat: number) {
    this.lookAt(lonLat(lon, lat))
  }

  goHome() {
    if (this.following) this.follow(false)
    else this.fly(new THREE.Vector3(), lonLat(121, 18, HOME_DISTANCE), 1.25)
  }

  zoom(factor: number) {
    const off = this.camera.position.clone().sub(this.controls.target)
    const len = THREE.MathUtils.clamp(
      off.length() * factor,
      this.controls.minDistance,
      this.controls.maxDistance,
    )
    this.fly(this.controls.target.clone(), off.setLength(len), this.controls.minDistance)
  }

  private hit(e: PointerEvent): number | null {
    const s = this.shown
    if (!s) return null
    const r = this.renderer.domElement.getBoundingClientRect()
    const mx = e.clientX - r.left
    const my = e.clientY - r.top
    const vis = this.visAttr.array as Uint8Array
    const a = s[0].buf
    const b = s[1].buf
    const u = this.pointsMat.uniforms.u!.value as number
    const vp = new THREE.Matrix4().multiplyMatrices(
      this.camera.projectionMatrix,
      this.camera.matrixWorldInverse,
    )
    const cam = this.camera.position
    const camSq = cam.lengthSq()
    const v = this.tmp
    const ray = this.tmp2
    let best: number | null = null
    let bestD = 12 * 12
    for (let i = 0; i < this.n; i++) {
      if (!vis[i]) continue
      const k = i * 3
      const x = a[k]! + (b[k]! - a[k]!) * u
      const y = a[k + 1]! + (b[k + 1]! - a[k + 1]!) * u
      const z = a[k + 2]! + (b[k + 2]! - a[k + 2]!) * u
      if (x * x + y * y + z * z < 0.5) continue
      v.set(x, y, z).applyMatrix4(vp)
      if (v.z > 1 || v.z < -1) continue
      const sx = (v.x * 0.5 + 0.5) * r.width
      const sy = (-v.y * 0.5 + 0.5) * r.height
      const d = (sx - mx) ** 2 + (sy - my) ** 2
      if (d >= bestD) continue
      ray.set(x - cam.x, y - cam.y, z - cam.z)
      const len = ray.length()
      ray.divideScalar(len)
      const bq = cam.x * ray.x + cam.y * ray.y + cam.z * ray.z
      const disc = bq * bq - (camSq - 1)
      if (disc > 0) {
        const near = -bq - Math.sqrt(disc)
        if (near > 0 && near < len) continue
      }
      bestD = d
      best = i
    }
    return best
  }

  private handleDown = (e: PointerEvent) => {
    this.down = { x: e.clientX, y: e.clientY }
  }

  private handleUp = (e: PointerEvent) => {
    if (!this.down || Math.hypot(e.clientX - this.down.x, e.clientY - this.down.y) > 4) return
    this.down = null
    this.onPick?.(this.hit(e))
  }

  private handleMove = (e: PointerEvent) => {
    if (e.buttons || e.pointerType !== 'mouse') return
    const now = performance.now()
    if (now - this.hoverAt < 60) return
    this.hoverAt = now
    const i = this.hit(e)
    this.renderer.domElement.style.cursor = i === null ? '' : 'pointer'
    this.onHover?.(i, e.clientX, e.clientY)
  }

  private handleLeave = () => {
    this.onHover?.(null, 0, 0)
  }

  dispose() {
    cancelAnimationFrame(this.raf)
    this.observer.disconnect()
    this.controls.dispose()
    const c = this.renderer.domElement
    c.removeEventListener('pointerdown', this.handleDown)
    c.removeEventListener('pointerup', this.handleUp)
    c.removeEventListener('pointermove', this.handleMove)
    c.removeEventListener('pointerleave', this.handleLeave)
    this.scene.traverse((o) => {
      const m = o as THREE.Mesh
      m.geometry?.dispose()
      const mats = Array.isArray(m.material) ? m.material : m.material ? [m.material] : []
      for (const mat of mats) {
        for (const v of Object.values(mat)) if (v instanceof THREE.Texture) v.dispose()
        if (mat instanceof THREE.ShaderMaterial)
          for (const un of Object.values(mat.uniforms))
            if (un.value instanceof THREE.Texture) un.value.dispose()
        mat.dispose()
      }
    })
    this.renderer.dispose()
    c.remove()
  }
}
