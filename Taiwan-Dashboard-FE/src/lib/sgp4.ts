// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

// 只載入 satellite.js 的 JavaScript 版本。套件入口會一起帶進 WebAssembly 版本，正式建置會失敗
export { jday } from '../../node_modules/satellite.js/dist/ext.js'
export { json2satrec } from '../../node_modules/satellite.js/dist/io.js'
export { propagate, gstime } from '../../node_modules/satellite.js/dist/propagation.js'
export {
  degreesLat,
  degreesLong,
  eciToGeodetic,
  eciToEcf,
  ecfToLookAngles,
} from '../../node_modules/satellite.js/dist/transforms.js'
export { sunPos } from '../../node_modules/satellite.js/dist/sun.js'
export type * from '../../node_modules/satellite.js/dist/common-types.js'
export type { SatRec } from '../../node_modules/satellite.js/dist/propagation/SatRec.js'
