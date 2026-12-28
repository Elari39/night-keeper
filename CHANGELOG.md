# 变更记录

格式参考 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.1.0/)，版本号遵循语义化版本。

## [Unreleased]

### Changed

- **仓库结构整理**：美术源文件与处理脚本迁至 `design/art/`，原始图与回执各自归类，早期素材进入 `design/art/legacy/`，界面预览与试听音频迁至 `docs/preview/`；根目录只保留 Go 源码、`go.mod`/`go.sum`、README 与图标资源 `.syso`。
- **工程脚本**：`build.ps1` 迁至 `scripts/build.ps1` 并支持 `-Output`；新增 `scripts/check.ps1` 统一 gofmt、go vet 与 go test（`-Short` / `-Race`）；图标资源脚本迁至 `scripts/windows/nightkeeper.rc` 并改用相对路径。
- **素材脚本去硬编码**：Python 素材脚本统一基于脚本位置解析路径；`build_icon.py` 通过 `PATH` 或 `WINDRES` 环境变量查找 windres，不再写死本机工具链路径。
- **工程规范**：新增 `.gitignore`、`.gitattributes`、`.editorconfig`、`doc.go`、`docs/ARCHITECTURE.md`、`docs/CONVENTIONS.md` 与 `CHANGELOG.md`；更新 README 的目录结构与构建/测试说明。

## [0.2.0] - 2026-12-28

### Fixed

- 修复开局四印（刃意、锋锐、要害、疾奏）不生效的问题：`StartRun` 不再清零初始灯印，重试保留已选灯印；相关流程、存档与界面测试同步修正。
- 修复灯录与标题页若干交互细节（选印索引、提示条计数等），补充对应回归测试。

### Added

- 本地存档与设置持久化：静音与减弱闪烁、配装记忆、守夜/胜利/失败/放弃/重试战绩统计、最佳纪录与历史。
- 「灯录」页面：标题页与暂停界面可打开（`L` / 点击），展示统计磁贴、七枚成就及进度、历史战绩；新增成就解锁提示条。
- 素材处理脚本参数化，支持按输出路径与指定范围重建。

### Changed

- `stats()` 结果按帧缓存并在配装/灯印变化时失效，战斗函数接收已计算的属性，减少重复计算。
- 弹体、命中集合与特效缓冲复用，稳态投射物步进实现零分配；新增对应分配断言与基准测试。
- Boss 配乐与战鼓层改为按需惰性合成，缩短启动时间并降低常驻内存（约少占 22 MB PCM）。

## [0.1.0]

### Added

- 初始版本：4 位英雄、6 件灯器、14 枚灯印、三关与 Boss、纸傀分裂、完美闪避迟滞、灯录基础界面，程序合成音效与配乐，内嵌美术与字体，Windows 单文件构建。
