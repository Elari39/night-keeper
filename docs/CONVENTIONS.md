# 工程规范

适用于本仓库的目录布局、代码风格、测试与提交流程。目标是小而清晰：所有实现放在根目录的 `package main`，非代码资产各有唯一归属目录。

## 目录职责

| 路径 | 职责 | 是否入库 |
| --- | --- | --- |
| 仓库根 `*.go` | 全部游戏、界面、存档与测试代码 | 是 |
| `assets/px`、`assets/ui`、`assets/fonts` | 运行时资源，经 `go:embed` 打包 | 是 |
| `assets/nightkeeper.ico` | 图标源文件，供 `scripts/windows/nightkeeper.rc` 编译 `.syso` | 是 |
| `scripts/` | 构建与质量门禁脚本 | 是 |
| `design/art/` | 原图、提示词、回执、后处理脚本与素材说明 | 是 |
| `docs/` | 架构、规范、交付预览（`docs/preview/`） | 是 |
| `build/`、`*.exe`、`*.test.exe`、`*.test` | 构建与测试产物 | 否（见 `.gitignore`） |
| `assets/dev/`、根目录临时脚本 | 已废弃，不再新增 | — |

约束：

- 新的运行期文件必须放进 `assets/px`、`assets/ui` 或 `assets/fonts` 之一；新增嵌入目录时同步更新 `art.go` 的 `//go:embed` 注释与 `README.md`。
- 素材处理脚本、原始图、提示词、回执与检查图只能放在 `design/art/`（脚本输出统一写入 `design/art/preview/`），不得进入 `assets/` 或 `docs/preview/`。
- 脚本禁止硬编码本机绝对路径：一律基于 `Path(__file__).resolve().parent` 或 `$PSScriptRoot` 解析，外部工具如 `windres` 通过 `PATH` 或环境变量 `WINDRES` 查找。
- 截图、试听音频只放 `docs/preview/`；交付截图由 `snapshots_test.go` 生成，不要手工覆盖。

## Go 代码风格

- 统一 `gofmt`；提交前运行 `.\scripts\check.ps1 -Short`（或至少 `gofmt -l`、`go vet ./...`）。
- 文件按领域拆分（如 `world.go`、`ui_setup.go`、`profile.go`），新功能优先新建同领域文件或追加到既有领域文件，避免“杂项”大文件；测试放在同包 `*_test.go`。
- 导出标识符写 Go doc 注释；包级说明集中在 `doc.go`。
- 逻辑与表现分离：`world` 及以下不依赖 Mygo 输入或绘制；`nightGame` / `ui_*.go` 负责适配。存档逻辑 `profile.go` 保持纯逻辑、可单测，不引用 Mygo。
- 状态与数据流：`world.state` 只表示局内状态；横切覆层（如灯录）用 `nightGame` 字段表示，不伪造 `world` 状态。
- 数值集中在 `loadout.go`（英雄/灯器/灯印与分级曲线）、`specs.go`（敌人 `enemySpec` 基础数值与打断/格挡规则表）、`stages.go`（关卡波次）与 `enemies.go` / `enemies_b3.go`（AI 与 `stageScaling` 关卡缩放、AI 与预警共用的 `stoneWindup` 等蓄力时长常量），不要在绘制代码里写死平衡数值或重复定义蓄力时长常量。机制灯印与动态英雄被动集中在 `rune_mech.go`，选印权重/保底/重骰集中在 `draft.go`（新代码遵循纯逻辑不 import Mygo）。
- 界面文案使用简体中文；可点击区域的矩形统一登记在 `ui_layout.go` 的常量中，绘制与命中都引用同一常量，并由测试校验不重叠、不越界。
- 所有渲染使用 1280×720 逻辑坐标，经 Mygo 视图变换缩放；不要在绘制代码中读取窗口像素尺寸。

## 性能约定

- 热路径（`world.Step`、`stepPlayer`、`stepProjectiles`、`stepEnemies`、`resolveSlash`、`firePrimary`）不得新增稳态每帧分配（切片、映射、闭包）；复用 world 上的缓冲（如 `projDead`、命中集合），并用基准或 `AllocsPerRun` 测试证明没有回退。
- `stats()` 自带缓存，调用方直接调用即可，不要在别处另建缓存；若 `combatStats` 依赖新的输入（如第二套配装字段），必须同步扩展 `statsCacheKey`，否则会读到旧值。
- 需要新增性能基准时放在对应测试文件中，命名为 `BenchmarkXxx`，并确保 `go test -short` 不运行耗时长的基准。
- 性能改动需附前后对比（同机、`-benchmem -count=3` 以上），避免只看单次结果。

## 测试规范

- 测试分三层：纯逻辑单测（`world`/`profile`/`combat`/`balance_test.go` 快速 Bot 矩阵，短测与全量均运行且带断言）、真实 View 驱动测试（`ui.Tester` + `nightGame.view`）、重型渲染与真实音频 PCM 套件（`TestRenderSnapshots`、`TestBattleFrameScalesTo960x540`、`TestBGMStationsAreStereoLoopableAndClipped`，由 `testing.Short()` 跳过）。`TestMusicEngine*` 必须注入微型假 builder，禁止在单元测试里触发真实 16/24 小节 PCM 合成；全量真实 PCM 指标由非短测 `juice_test.go` 守护（只合成一遍）。
- 只测可观察行为；不要依赖测试执行顺序或真实时钟。测试从显式种子构造随机源；需要贴合真实开局数值的流程测试直接走 `StartRun`，只测单条机制的测试用 `testutil_test.go` 的 `newBattleWorld` / `resetRuneLevels` 把灯印等级归零作为基线。
- 存档相关测试使用 `t.TempDir()` 隔离，不得写入用户目录；涉及环境变量用 `t.Setenv`（如 `NIGHTKEEPER_PROFILE` 覆盖存档路径）。
- 新增或修改界面时，同步更新 `ui_overhaul_test.go` 的布局/命中断言；`TestRenderSnapshots` 默认只渲染到测试临时目录，不会覆盖交付截图，设置 `NIGHTKEEPER_SNAPSHOT_DIR` 可写出目检副本。`docs/preview/` 的交付截图在目视确认后再替换，并在提交说明中注明变化原因。
- 全量门禁：`.\scripts\check.ps1`（gofmt + vet + test），竞态用 `-Race`（约 4–5 分钟）。修改并发/音频引擎时至少跑一次 `-Race`。

## 资源流水线

- 精灵：`py -3 design/art/process_pixel.py`（读 `design/art/pixel_raw/`，预乘 `RGBa` LANCZOS 写 `assets/px/`；有 `main` guard 与 `--only` 定点参数，日常新增只跑 `--only <新源名>` 不重写旧立绘）。新内容 AI 生图：`py -3 design/art/gen_content_art.py --only ...`（读 `DRAWING_API_URL` / `DRAWING_API_KEY` / `DRAWING_API_MODEL`，支持 `/v1` 根路径规范化，**零网络超时/5xx 自动重试**、默认跳过已有原图防重扣，绝不打印或写入 key；联络表目检确认后才写 `assets/px`）。
- 旧素材：`py -3 design/art/process_art.py`（读 `design/art/raw/`，写 `design/art/legacy/`）。
- UI 素材：`py -3 design/art/gen_ui_art.py`（需外部服务与 API key，只读环境变量）→ `py -3 design/art/process_ui.py`（写 `assets/ui/` 与 `design/art/preview/ui_preview_sheet.png`）。
- 字体子集：按 `assets/fonts/README.md` 安装临时 fontTools 后运行 `py -3 design/art/build_fonts.py`。
- 图标：`py -3 design/art/build_icon.py` 重新生成 `.ico`、窗口 PNG 并（若找到 `windres`）编译 `icon_windows_amd64.syso`；之后用 `py -3 design/art/verify_exe_icon.py` 校验 exe 内嵌图标。
- 处理后的二进制产物与脚本的路径约定见各脚本顶部注释；移动目录后需同步更新 `README.md`、`design/art/ASSETS.md` 与脚本内的相对路径。

## 提交规范

- 提交信息遵循 Conventional Commits：`fix:`、`feat:`、`perf:`、`refactor:`、`docs:`、`test:`、`build:`、`chore:`，可选 scope 如 `ui`、`profile`、`art`、`scripts`。示例：
  - `fix(combat): restore starting rune effects after StartRun`
  - `feat(profile): add local save, records and achievements`
  - `perf(world): reuse projectile dead buffer and cache stats per frame`
  - `chore(repo): move art sources under design/art and add scripts/`
- 一次提交只做一件事；目录移动与内容修改分开提交，便于 `git diff --stat -M` 审阅重命名。
- 提交前确认：`gofmt` 干净、`go vet ./...` 通过、`go test ./...` 通过、未提交 `build/` 或临时文件、未硬编码本机路径。
- 发布前使用 `.\scripts\build.ps1` 重新构建，并在真实窗口启动冒烟。
