'use strict'

// 定位 electron-builder 的 `dir` 产物：
// - macOS：dist/mac/Oopz.app/Contents/MacOS/Oopz 或 dist/mac-arm64/...
// - Linux：dist/linux-unpacked/oopz 或 dist/linux-arm64-unpacked/oopz
//
// 架构目录名取决于构建机与 target，不写死；优先选当前主机架构，
// 也可用 OOPZ_ARCH 显式指定（CI 用来校验 arm64 产物的 fuses）。

const fs = require('fs')
const path = require('path')

// OOPZ_DIST_DIR 供 release workflow 校验 legacy 构建产物（dist-legacy）使用
const DIST_DIR = process.env.OOPZ_DIST_DIR
  ? path.resolve(process.env.OOPZ_DIST_DIR)
  : path.join(__dirname, '..', '..', 'dist')

function orderByArch (names, arch) {
  const wantArm = arch === 'arm64'
  const isArm = name => name.includes('arm64')
  return [...names].sort((a, b) => Number(isArm(a) !== wantArm) - Number(isArm(b) !== wantArm))
}

function findLinuxBinary (arch) {
  const dirs = fs.readdirSync(DIST_DIR).filter(name =>
    name.startsWith('linux') && name.endsWith('-unpacked')
  )
  for (const dir of orderByArch(dirs, arch)) {
    const binary = path.join(DIST_DIR, dir, 'oopz')
    if (fs.existsSync(binary)) return binary
  }
  return null
}

function findMacBinary (arch) {
  const dirs = fs.readdirSync(DIST_DIR).filter(name => name.startsWith('mac'))
  for (const dir of orderByArch(dirs, arch)) {
    const binary = path.join(DIST_DIR, dir, 'Oopz.app', 'Contents', 'MacOS', 'Oopz')
    if (fs.existsSync(binary)) return binary
  }
  return null
}

function findAppBinary (arch = process.env.OOPZ_ARCH || process.arch) {
  if (!fs.existsSync(DIST_DIR)) {
    throw new Error('dist/ 不存在，先跑 npm run build')
  }

  const finders = process.platform === 'linux'
    ? [findLinuxBinary, findMacBinary]
    : [findMacBinary, findLinuxBinary]

  for (const find of finders) {
    const binary = find(arch)
    if (binary) return binary
  }

  throw new Error('在 dist/ 下找不到 Oopz（linux*-unpacked/oopz 或 mac*/Oopz.app/Contents/MacOS/Oopz）')
}

module.exports = { findAppBinary }
