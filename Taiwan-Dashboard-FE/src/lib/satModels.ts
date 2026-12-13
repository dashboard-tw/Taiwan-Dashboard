// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import * as THREE from 'three'

export type ModelKind = 'iss' | 'tiangong' | 'hubble' | 'starlink' | 'generic'

export function modelKind(norad: number, name: string): ModelKind {
  if (norad === 25544) return 'iss'
  if (norad === 48274) return 'tiangong'
  if (norad === 20580) return 'hubble'
  if (name.trim().toUpperCase().startsWith('STARLINK')) return 'starlink'
  return 'generic'
}

type Vec = [number, number, number]
type Axis = 'x' | 'y' | 'z'
type Mat = THREE.Material

interface Kit {
  cell: Mat
  back: Mat
  frame: Mat
  mast: Mat
}

interface CylOpts {
  seg?: number
  r2?: number
  hseg?: number
  crinkle?: number
}

const AXIS_INDEX: Record<Axis, 0 | 1 | 2> = { x: 0, y: 1, z: 2 }

function std(
  color: number,
  metalness: number,
  roughness: number,
  extra: THREE.MeshStandardMaterialParameters = {},
): THREE.MeshStandardMaterial {
  return new THREE.MeshStandardMaterial({ color, metalness, roughness, ...extra })
}

function hash3(x: number, y: number, z: number): number {
  const s = Math.sin(x * 12.9898 + y * 78.233 + z * 37.719) * 43758.5453
  return s - Math.floor(s) - 0.5
}

function crinkleBox(g: THREE.BufferGeometry, amp: number): void {
  g.computeBoundingBox()
  const bb = g.boundingBox
  if (!bb) return
  const p = g.getAttribute('position')
  const e = 1e-4
  for (let i = 0; i < p.count; i++) {
    const x = p.getX(i)
    const y = p.getY(i)
    const z = p.getZ(i)
    const ex = Math.abs(Math.abs(x) - bb.max.x) < e
    const ey = Math.abs(Math.abs(y) - bb.max.y) < e
    const ez = Math.abs(Math.abs(z) - bb.max.z) < e
    if (Number(ex) + Number(ey) + Number(ez) !== 1) continue
    const d = hash3(x, y, z) * amp
    if (ex) p.setX(i, x + Math.sign(x) * d)
    if (ey) p.setY(i, y + Math.sign(y) * d)
    if (ez) p.setZ(i, z + Math.sign(z) * d)
  }
  p.needsUpdate = true
  g.boundingBox = null
}

function crinkleCyl(g: THREE.BufferGeometry, amp: number, len: number): void {
  const p = g.getAttribute('position')
  const half = len / 2
  const e = 1e-4
  for (let i = 0; i < p.count; i++) {
    const x = p.getX(i)
    const y = p.getY(i)
    const z = p.getZ(i)
    if (Math.abs(Math.abs(y) - half) < e) continue
    const r = Math.hypot(x, z)
    if (r < e) continue
    const k = (r + hash3(x, y, z) * amp) / r
    p.setX(i, x * k)
    p.setZ(i, z * k)
  }
  p.needsUpdate = true
}

function orient(g: THREE.BufferGeometry, axis: Axis): void {
  if (axis === 'x') g.rotateZ(-Math.PI / 2)
  else if (axis === 'z') g.rotateX(Math.PI / 2)
}

function place(
  parent: THREE.Object3D,
  geo: THREE.BufferGeometry,
  mat: Mat | Mat[],
  pos: Vec,
  rot?: Vec,
): THREE.Mesh {
  const m = new THREE.Mesh(geo, mat)
  m.position.set(...pos)
  if (rot) m.rotation.set(...rot)
  parent.add(m)
  return m
}

function box(parent: THREE.Object3D, size: Vec, mat: Mat | Mat[], pos: Vec, rot?: Vec) {
  return place(parent, new THREE.BoxGeometry(...size), mat, pos, rot)
}

function crinklyBox(
  parent: THREE.Object3D,
  size: Vec,
  seg: number,
  amp: number,
  mat: Mat,
  pos: Vec,
) {
  const g = new THREE.BoxGeometry(...size, seg, seg, seg)
  crinkleBox(g, amp)
  return place(parent, g, mat, pos)
}

function cyl(
  parent: THREE.Object3D,
  r: number,
  len: number,
  axis: Axis,
  mat: Mat,
  pos: Vec,
  o: CylOpts = {},
): THREE.Mesh {
  const g = new THREE.CylinderGeometry(o.r2 ?? r, r, len, o.seg ?? 24, o.hseg ?? 1)
  if (o.crinkle) crinkleCyl(g, o.crinkle, len)
  orient(g, axis)
  return place(parent, g, mat, pos)
}

function sphere(parent: THREE.Object3D, r: number, mat: Mat, pos: Vec, seg = 20) {
  return place(parent, new THREE.SphereGeometry(r, seg, Math.round(seg * 0.6)), mat, pos)
}

function module(
  parent: THREE.Object3D,
  r: number,
  len: number,
  axis: Axis,
  mat: Mat,
  ring: Mat,
  pos: Vec,
  seg = 28,
): void {
  cyl(parent, r, len, axis, mat, pos, { seg })
  const k = AXIS_INDEX[axis]
  for (const s of [-1, 1]) {
    const p: Vec = [...pos]
    p[k] += s * (len / 2 - 0.15)
    cyl(parent, r * 1.035, 0.3, axis, ring, p, { seg })
  }
}

function dish(parent: THREE.Object3D, rim: number, mat: Mat, pos: Vec, rot?: Vec): THREE.Mesh {
  const a = 0.6
  const R = rim / Math.sin(a)
  const g = new THREE.SphereGeometry(R, 24, 5, 0, Math.PI * 2, 0, a)
  g.translate(0, -R, 0)
  return place(parent, g, mat, pos, rot)
}

function cellTexture(): THREE.CanvasTexture | null {
  if (typeof document === 'undefined') return null
  const c = document.createElement('canvas')
  c.width = 512
  c.height = 128
  const ctx = c.getContext('2d')
  if (!ctx) return null
  ctx.fillStyle = '#4a5468'
  ctx.fillRect(0, 0, c.width, c.height)
  const cols = 40
  const rows = 8
  const cw = c.width / cols
  const ch = c.height / rows
  for (let i = 0; i < cols; i++) {
    for (let j = 0; j < rows; j++) {
      const v = hash3(i, j, 3) + 0.5
      ctx.fillStyle = `hsl(${222 + v * 6}, 62%, ${15 + v * 7}%)`
      ctx.fillRect(i * cw + 0.75, j * ch + 0.75, cw - 1.5, ch - 1.5)
    }
  }
  const tex = new THREE.CanvasTexture(c)
  tex.colorSpace = THREE.SRGBColorSpace
  tex.anisotropy = 4
  return tex
}

function makeKit(): Kit {
  const map = cellTexture()
  return {
    cell: std(map ? 0xffffff : 0x1a3570, 0.35, 0.32, map ? { map } : {}),
    back: std(0xd9dadb, 0.15, 0.6),
    frame: std(0xd39a3c, 0.6, 0.35),
    mast: std(0xc0c5cb, 0.55, 0.38),
  }
}

function solarWing(kit: Kit, len: number, width: number, split = false): THREE.Group {
  const g = new THREE.Group()
  const t = Math.max(0.03, width * 0.012)
  const rim = Math.max(0.03, width * 0.022)
  const faces = [kit.frame, kit.frame, kit.cell, kit.back, kit.frame, kit.frame]
  const parts = split ? [-0.26, 0.26] : [0]
  const bw = split ? width * 0.44 : width
  for (const o of parts) {
    box(g, [len, t, bw], faces, [len / 2, 0, o * width])
    box(g, [len + rim * 2, t * 0.5, bw + rim * 2], kit.frame, [len / 2, 0, o * width])
  }
  if (split) box(g, [len, t * 2.5, width * 0.04], kit.mast, [len / 2, 0, 0])
  return g
}

function attach(parent: THREE.Object3D, child: THREE.Object3D, pos: Vec, rot?: Vec) {
  child.position.set(...pos)
  if (rot) child.rotation.set(...rot)
  parent.add(child)
}

function truss(
  parent: THREE.Object3D,
  len: number,
  w: number,
  h: number,
  pos: Vec,
  core: Mat,
  bar: Mat,
) {
  const g = new THREE.Group()
  box(g, [w * 0.62, h * 0.62, len], core, [0, 0, 0])
  const t = Math.min(w, h) * 0.08
  for (const sx of [-1, 1]) {
    for (const sy of [-1, 1])
      box(g, [t, t, len], bar, [sx * (w / 2 - t / 2), sy * (h / 2 - t / 2), 0])
  }
  const n = Math.max(1, Math.round(len / 4))
  const bay = len / n
  const dh = Math.hypot(h, bay)
  const dw = Math.hypot(w, bay)
  for (let i = 0; i <= n; i++) {
    const z = -len / 2 + i * bay
    for (const s of [-1, 1]) {
      box(g, [w, t, t], bar, [0, s * (h / 2 - t / 2), z])
      box(g, [t, h, t], bar, [s * (w / 2 - t / 2), 0, z])
    }
    if (i === n) continue
    const zc = z + bay / 2
    const f = i % 2 === 0 ? 1 : -1
    for (const s of [-1, 1]) {
      box(g, [t, t, dh], bar, [s * (w / 2 - t / 2), 0, zc], [f * Math.atan2(h, bay), 0, 0])
      box(g, [t, t, dw], bar, [0, s * (h / 2 - t / 2), zc], [0, -f * Math.atan2(w, bay), 0])
    }
  }
  attach(parent, g, pos)
}

function capsule(kit: Kit, body: Mat, service: Mat, dark: Mat, s: number): THREE.Group {
  const g = new THREE.Group()
  cyl(g, 0.35 * s, 0.4 * s, 'x', dark, [0.2 * s, 0, 0], { seg: 16 })
  sphere(g, 1.1 * s, body, [1.45 * s, 0, 0], 20)
  cyl(g, 0.85 * s, 2.1 * s, 'x', body, [3.55 * s, 0, 0], { r2: 1.12 * s, seg: 24 })
  cyl(g, 1.12 * s, 0.15 * s, 'x', dark, [4.68 * s, 0, 0], { seg: 24 })
  cyl(g, 1.36 * s, 2.5 * s, 'x', service, [6.0 * s, 0, 0], { r2: 1.36 * s, seg: 24 })
  cyl(g, 1.36 * s, 0.4 * s, 'x', service, [7.45 * s, 0, 0], { r2: 1.1 * s, seg: 24 })
  for (const d of [-1, 1]) {
    attach(g, solarWing(kit, 4 * s, 1.1 * s), [6.2 * s, 0, d * 1.3 * s], [0, -d * (Math.PI / 2), 0])
  }
  return g
}

function buildIss(): THREE.Group {
  const root = new THREE.Group()
  const kit = makeKit()
  const white = std(0xeceef0, 0.05, 0.58)
  const ru = std(0xdcd8cc, 0.15, 0.55)
  const metal = std(0xb4bac2, 0.55, 0.4)
  const dark = std(0x3a3f47, 0.7, 0.45)
  const rad = std(0xf7f8fa, 0.02, 0.3)
  const foil = std(0x8f9a7c, 0.35, 0.55)
  const tx = 4
  const ty = 4.2

  truss(root, 88, 4.4, 3.2, [tx, ty, 0], dark, metal)
  box(root, [2, 1.2, 2], metal, [tx, 2.2, 0])
  for (const s of [-1, 1]) {
    cyl(root, 2.3, 1.6, 'z', metal, [tx, ty, s * 22], { seg: 20 })
    box(root, [3.4, 2.6, 8], metal, [tx, ty, s * 48])
    for (const z of [32, 46.5]) {
      box(root, [2.6, 2.6, 2.2], metal, [tx, ty, s * z])
      attach(root, solarWing(kit, 33, 11.6, true), [tx + 1.3, ty, s * z])
      attach(root, solarWing(kit, 33, 11.6, true), [tx - 1.3, ty, s * z], [0, Math.PI, 0])
      box(root, [0.12, 6.5, 3.2], rad, [tx, ty - 4.6, s * z])
    }
    for (let i = 0; i < 3; i++) {
      box(root, [14, 0.12, 3.1], rad, [tx - 9.2, ty, s * (9.5 + i * 3.4)], [s * 0.35, 0, 0])
    }
  }

  module(root, 2.15, 8.5, 'x', white, metal, [4.25, 0, 0])
  module(root, 2.2, 7.2, 'x', white, metal, [12.1, 0, 0])
  module(root, 2.25, 6.9, 'z', white, metal, [12.5, 0, 5.65])
  module(root, 2.2, 11.2, 'z', white, metal, [12.5, 0, -7.8])
  box(root, [5, 1.2, 5.6], metal, [12.5, -0.6, -16.2])
  module(root, 2.1, 4.2, 'y', white, metal, [12.5, 4.3, -8.5])
  module(root, 2.2, 5.5, 'x', white, metal, [-2.75, 0, 0])
  module(root, 2.2, 6.7, 'z', white, metal, [-2.75, 0, -5.55])
  cyl(root, 1.5, 1.2, 'y', metal, [-2.75, -2.6, -6.5], { r2: 1.2, seg: 8 })
  module(root, 1.9, 5.5, 'z', white, metal, [-2.75, 0, 4.95])

  cyl(root, 0.9, 1.6, 'x', metal, [16.5, 0, 0])
  cyl(root, 0.95, 2.8, 'x', white, [18.7, 0, 0], { r2: 1.85, seg: 28 })
  cyl(root, 1.85, 0.3, 'x', dark, [20.25, 0, 0], { seg: 28 })
  cyl(root, 1.85, 2.8, 'x', white, [21.8, 0, 0], { seg: 28 })

  cyl(root, 1.3, 2, 'x', metal, [-6.5, 0, 0])
  module(root, 2.05, 12.5, 'x', ru, metal, [-13.75, 0, 0])
  for (const s of [-1, 1]) {
    attach(root, solarWing(kit, 10.6, 3.3), [-12, 0, s * 2.1], [0, -s * (Math.PI / 2), 0])
  }
  module(root, 1.17, 6, 'y', ru, metal, [-13, -5.05, 0])
  attach(root, capsule(kit, foil, ru, dark, 1), [-13, -8.05, 0], [0, 0, -Math.PI / 2])

  sphere(root, 1.3, ru, [-21.5, 0, 0])
  cyl(root, 1.45, 4, 'x', ru, [-24.3, 0, 0])
  cyl(root, 2.15, 1, 'x', ru, [-26.8, 0, 0], { r2: 1.45 })
  module(root, 2.15, 5.5, 'x', ru, metal, [-30.05, 0, 0])
  cyl(root, 1, 1, 'x', metal, [-33.3, 0, 0])
  for (const s of [-1, 1]) {
    attach(root, solarWing(kit, 13, 3), [-30, 0, s * 2.25], [0, -s * (Math.PI / 2), 0])
  }
  attach(root, capsule(kit, foil, ru, dark, 1), [-33.8, 0, 0], [0, Math.PI, 0])
  module(root, 1.3, 4, 'y', ru, metal, [-21.5, 3.2, 0])
  module(root, 2.05, 13, 'y', ru, metal, [-21.5, -7.8, 0])
  sphere(root, 1.2, ru, [-21.5, -15.3, 0])
  return root
}

function buildTiangong(): THREE.Group {
  const root = new THREE.Group()
  const kit = makeKit()
  const white = std(0xf0f1f2, 0.05, 0.55)
  const metal = std(0xb4bac2, 0.55, 0.4)
  const dark = std(0x3a3f47, 0.7, 0.45)
  const nx = 7.9

  module(root, 2.1, 10, 'x', white, metal, [-3, 0, 0], 32)
  cyl(root, 2.1, 0.8, 'x', white, [2.4, 0, 0], { r2: 1.4, seg: 32 })
  module(root, 1.4, 3.8, 'x', white, metal, [4.7, 0, 0])
  sphere(root, 1.45, white, [nx, 0, 0], 24)
  for (const s of [-1, 1]) {
    attach(root, solarWing(kit, 9, 2.8), [-4.5, 0, s * 2.2], [0, -s * (Math.PI / 2), 0])
    module(root, 1.4, 4.9, 'z', white, metal, [nx, 0, s * 3.9])
    module(root, 2.1, 13, 'z', white, metal, [nx, 0, s * 12.85], 32)
    cyl(root, 0.3, 5, 'x', metal, [nx, 0, s * 17.4], { seg: 12 })
    for (const d of [-1, 1]) {
      attach(
        root,
        solarWing(kit, 26, 4.2, true),
        [nx + d * 2.5, 0, s * 17.4],
        [0, d > 0 ? 0 : Math.PI, 0],
      )
    }
  }
  module(root, 1.68, 10.4, 'x', white, metal, [-13.4, 0, 0])
  cyl(root, 0.6, 0.6, 'x', dark, [-8.3, 0, 0], { seg: 16 })
  for (const s of [-1, 1]) {
    attach(root, solarWing(kit, 6, 2), [-16, 0, s * 1.9], [0, -s * (Math.PI / 2), 0])
  }
  attach(root, capsule(kit, white, white, dark, 1.15), [nx + 1.4, 0, 0])
  return root
}

function buildHubble(): THREE.Group {
  const root = new THREE.Group()
  const kit = makeKit()
  const foil = std(0xe3e7ec, 0.55, 0.32, { flatShading: true })
  const metal = std(0xb4bac2, 0.55, 0.4)
  const dark = std(0x1c1f24, 0.4, 0.7)
  const white = std(0xf2f2f0, 0.05, 0.5, { side: THREE.DoubleSide })

  cyl(root, 2.1, 4.6, 'x', foil, [-4.3, 0, 0], { seg: 40, hseg: 6, crinkle: 0.05 })
  cyl(root, 2.12, 0.25, 'x', metal, [-2, 0, 0], { r2: 1.62, seg: 40 })
  cyl(root, 1.6, 7.6, 'x', foil, [1.8, 0, 0], { seg: 40, hseg: 10, crinkle: 0.04 })
  cyl(root, 1.66, 1, 'x', metal, [6.1, 0, 0], { seg: 40 })
  cyl(root, 1.5, 0.02, 'x', dark, [6.62, 0, 0], { seg: 40 })
  const hinge = new THREE.Group()
  cyl(hinge, 1.62, 0.1, 'x', foil, [0.05, -1.65, 0], { seg: 40 })
  attach(root, hinge, [6.6, 1.65, 0], [0, 0, 1.95])
  for (const s of [-1, 1]) {
    cyl(root, 0.08, 1.9, 'z', metal, [-1.6, 0, s * 2.85], { seg: 8 })
    box(root, [0.3, 0.3, 0.3], metal, [-1.6, 0, s * 3.8])
    attach(root, solarWing(kit, 7.1, 2.6, true), [-5.15, 0, s * 5.1], [0.5 * s, 0, 0])
    cyl(root, 0.06, 3, 'y', metal, [0.8, s * 3, 0], { seg: 8 })
    dish(root, 0.65, white, [0.8, s * 4.6, 0], [s > 0 ? Math.PI : 0, 0, 0])
  }
  return root
}

function buildStarlink(): THREE.Group {
  const root = new THREE.Group()
  const kit = makeKit()
  const bus = std(0x9aa1a9, 0.5, 0.38)
  const panel = std(0xe4e6e8, 0.1, 0.55)
  const dark = std(0x2a2d33, 0.5, 0.5)

  box(root, [1.6, 0.25, 3.2], bus, [0, 0, 0])
  for (const x of [-0.42, 0.42]) {
    for (const z of [-0.8, 0.8]) box(root, [0.7, 0.04, 1.2], panel, [x, -0.145, z])
  }
  for (const z of [-1.45, 1.45]) {
    cyl(root, 0.12, 0.08, 'y', dark, [0, -0.17, z], { seg: 12 })
  }
  box(root, [0.15, 0.15, 0.6], dark, [0, 0.15, 1.75])
  attach(root, solarWing(kit, 8.1, 2.8), [0, 0.18, 2.05], [0, -Math.PI / 2, 0])
  return root
}

function buildGeneric(): THREE.Group {
  const root = new THREE.Group()
  const kit = makeKit()
  const gold = std(0xc9a44a, 0.75, 0.35, { flatShading: true })
  const metal = std(0xb4bac2, 0.55, 0.4)
  const dark = std(0x2a2d33, 0.5, 0.5)
  const white = std(0xf2f2f0, 0.05, 0.5, { side: THREE.DoubleSide })

  crinklyBox(root, [1.6, 1.6, 1.6], 6, 0.035, gold, [0, 0, 0])
  for (const s of [-1, 1]) {
    cyl(root, 0.04, 0.7, 'z', metal, [0, 0, s * 1.15], { seg: 8 })
    box(root, [0.2, 0.2, 0.12], metal, [0, 0, s * 1.5])
    attach(root, solarWing(kit, 3.2, 1.3), [0, 0, s * 1.5], [0, -s * (Math.PI / 2), 0])
  }
  cyl(root, 0.06, 0.25, 'y', metal, [0, -0.92, 0], { seg: 8 })
  dish(root, 0.6, white, [0, -1.04, 0])
  cyl(root, 0.02, 0.35, 'y', metal, [0, -1.25, 0], { seg: 6 })
  cyl(root, 0.06, 0.08, 'y', white, [0, -1.44, 0], { seg: 10 })
  cyl(root, 0.18, 0.3, 'x', dark, [-0.95, 0, 0], { r2: 0.1, seg: 16 })
  cyl(root, 0.015, 0.6, 'y', metal, [0.4, 1.1, 0.4], { seg: 6 })
  return root
}

function merge(root: THREE.Object3D): THREE.Group {
  root.updateMatrixWorld(true)
  const buckets = new Map<Mat, { p: number[]; n: number[]; u: number[] }>()
  root.traverse((o) => {
    if (!(o instanceof THREE.Mesh)) return
    const src: THREE.BufferGeometry = o.geometry
    const g = src.index ? src.toNonIndexed() : src.clone()
    src.dispose()
    g.applyMatrix4(o.matrixWorld)
    const pos = g.getAttribute('position')
    const nor = g.getAttribute('normal')
    const uv = g.hasAttribute('uv') ? g.getAttribute('uv') : null
    const mats: Mat[] = Array.isArray(o.material) ? o.material : [o.material]
    const ranges =
      mats.length > 1 && g.groups.length > 0
        ? g.groups
        : [{ start: 0, count: pos.count, materialIndex: 0 }]
    for (const r of ranges) {
      const mat = mats[r.materialIndex ?? 0]
      if (!mat) continue
      let b = buckets.get(mat)
      if (!b) {
        b = { p: [], n: [], u: [] }
        buckets.set(mat, b)
      }
      const end = Math.min(r.start + r.count, pos.count)
      for (let i = r.start; i < end; i++) {
        b.p.push(pos.getX(i), pos.getY(i), pos.getZ(i))
        b.n.push(nor.getX(i), nor.getY(i), nor.getZ(i))
        b.u.push(uv ? uv.getX(i) : 0, uv ? uv.getY(i) : 0)
      }
    }
    g.dispose()
  })
  const out = new THREE.Group()
  buckets.forEach((b, mat) => {
    const g = new THREE.BufferGeometry()
    g.setAttribute('position', new THREE.Float32BufferAttribute(b.p, 3))
    g.setAttribute('normal', new THREE.Float32BufferAttribute(b.n, 3))
    g.setAttribute('uv', new THREE.Float32BufferAttribute(b.u, 2))
    g.computeBoundingSphere()
    out.add(new THREE.Mesh(g, mat))
  })
  return out
}

function normalise(inner: THREE.Group): THREE.Group {
  const bb = new THREE.Box3().setFromObject(inner)
  const size = bb.getSize(new THREE.Vector3())
  const c = bb.getCenter(new THREE.Vector3())
  const s = 1 / Math.max(size.x, size.y, size.z, 1e-6)
  inner.scale.setScalar(s)
  inner.position.copy(c).multiplyScalar(-s)
  const outer = new THREE.Group()
  outer.add(inner)
  return outer
}

const BUILDERS: Record<ModelKind, () => THREE.Group> = {
  iss: buildIss,
  tiangong: buildTiangong,
  hubble: buildHubble,
  starlink: buildStarlink,
  generic: buildGeneric,
}

export function buildModel(kind: ModelKind): THREE.Group {
  const g = normalise(merge(BUILDERS[kind]()))
  g.name = `sat-${kind}`
  return g
}

export function disposeModel(g: THREE.Object3D): void {
  const geos = new Set<THREE.BufferGeometry>()
  const mats = new Set<Mat>()
  g.traverse((o) => {
    if (!(o instanceof THREE.Mesh)) return
    geos.add(o.geometry)
    const m: Mat | Mat[] = o.material
    for (const x of Array.isArray(m) ? m : [m]) mats.add(x)
  })
  const texs = new Set<THREE.Texture>()
  mats.forEach((m) => {
    for (const v of Object.values(m)) if (v instanceof THREE.Texture) texs.add(v)
    m.dispose()
  })
  texs.forEach((t) => t.dispose())
  geos.forEach((x) => x.dispose())
}
