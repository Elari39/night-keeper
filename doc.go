// Package main implements 夜行灯守 (Night Keeper), a single-window action
// roguelite rendered with Mygo vector drawing primitives and embedded art.
//
// All game code lives in this package at the repository root. The main
// files, grouped by responsibility:
//
//   - main.go / game.go: window bootstrap and the Mygo view adapter that
//     converts logical 1280×720 input into state transitions.
//   - world.go / stages.go / enemies.go / combat.go / projectiles.go / qte.go
//     / fx.go: the battle simulation, driven by fixed logical steps.
//   - profile.go / profile_game.go / ui_records.go: local save, settings,
//     run records, achievements and the 灯录 overlay.
//   - render.go / setup_render.go / ui_*.go: immediate-mode drawing, theme,
//     layout rectangles, motion and screens.
//   - art.go / sfx.go / bgm.go: embedded assets and synthesized audio.
//
// Non-Go material is kept outside the package: runtime assets under assets/,
// build and quality scripts under scripts/, art sources and pipelines under
// design/art/, and documentation plus delivery previews under docs/.
//
// See README.md for gameplay and build instructions, docs/ARCHITECTURE.md
// for the runtime data flow and docs/CONVENTIONS.md for engineering rules.
package main
