# 运行时架构

本文描述「夜行灯守」的运行时结构与关键数据流，帮助在不读完所有源码的情况下定位改动点。游戏逻辑与界面都在仓库根目录的 `package main` 中，外部依赖只有 Mygo。

## 启动链路

1. `main.go` 调用 `loadArt()`（`art.go`）解码 `go:embed` 打包的 `assets/px`、`assets/ui`、`assets/fonts`。
2. `newNightGame(art, true, seed)`（`game.go`）构造根视图 `nightGame`，持有 `world`（局内模拟）与少量视图状态（动效、提示条、灯录开关）。
3. `attachProfile(newProfileStore(defaultProfilePath()))`（`profile_game.go` / `profile.go`）加载本地存档，把设置与配装恢复进游戏。
4. `mygo.App.WhenReady` 中创建 1280×720 的逻辑窗口（最小 960×540，可缩放），设置内嵌图标后以 `ui.View(g.view)` 进入 `mygo.App.Run()` 事件循环。

`sound` 在测试或无声模式下可省略，所有音频调用都做了 nil 保护。

## 帧循环与输入

- Mygo 每帧驱动 `view` 的 `Update(dt)` 与 `Draw`。`nightGame.Update` 先采样输入（键鼠、窗口尺寸、失焦），再按当前状态分发。
- 鼠标坐标先经视图变换换算为 1280×720 逻辑坐标，再交由 `ui_layout.go` 的 `targetAtLogical` 命中矩形；`game.go` 负责把点击翻译成状态转移并播放菜单音效。
- 失焦自动暂停战斗；暂停时提供重试、放弃本局（计入灯录）与返回标题等操作。
- 逻辑层不直接读取键盘鼠标：`world` 通过 `battleInput` 结构接收已解码的意图，因此可以在测试中脱离真实窗口驱动。

## 状态机

`world.state` 的取值与流转（`stateTitle`、`stateSetup`、`stateIntro`、`stateBattle`、`stateStageClear`、`stateUpgrade`、`stateVictory`、`stateDefeat`）：

```
stateTitle ──开始守夜──▶ stateSetup ──提灯出发──▶ stateIntro ──开场结束──▶ stateBattle
                                                                              │
                        ┌──────────── 波次全部清空 ───────────────────────────┤
                        ▼                                                     ▼
              stateStageClear（过关面板，可继续/回标题）             stateDefeat（可重试/回标题）
                        │                                                     │
          ┌─────────────┴─────────────┐                            重试：回到当前关卡 stateBattle
          ▼                           ▼
  stateUpgrade（选印）         stateVictory（最终关通关总结）
          │
          ▼
  下一关 stateIntro ──▶ stateBattle
```

- 非最终关在 `stateStageClear` 确认后进入 `stateUpgrade`；若全部灯印已满级（`pickUpgrades` 为空）则直接进入下一关 `stateIntro`。选印通过 `ChooseUpgrade(choice)` 完成，`advanceStage` 负责切到下一关。
- 灯录（战绩、成就）是 `nightGame` 之上的覆层 `recordsOpen`，不是 `world` 状态；它可在标题与暂停时打开，打开期间冻结世界更新。
- 暂停是 `world.paused` 标志而非独立状态，`stateBattle` 下才生效；重试（`RetryStage`）保留当前灯印与关卡进度。

## 局内模拟（world）

- **配置**：`loadout` 选择英雄与灯器；开局四印固定为 `upBlade`、`upEdge`、`upCrit`、`upCadence`（见 `loadout.go` 的 `defaultLoadout` / `startingRunes`）。
- **数值**：`stats()` 根据英雄、灯器与当前灯印等级计算 `combatStats`，并以 `statsCacheKey`（英雄、灯器、灯印等级定长数组）缓存结果，键变化时自动重算，无需手动失效。
- **关卡**：`stages.go` 定义三关波次表与数值缩放；`prepareStage` → `BeginBattle` → `startWave` → 清空后 `finishStage` → `ContinueStageClear`。
- **战斗**：`combat.go` 处理玩家移动、主武、绝技、闪步、受击与吸血；`enemies.go` 是敌人与 Boss 的 AI 和阶段；`projectiles.go` 统一敌我弹体（追踪、穿透、回旋、溅射、清弹命中记录）；`qte.go` 负责完美闪避窗口与迟滞；`fx.go` 提供短时特效。
- **选印**：`pickUpgrades` 从全部灯印中抽取至多 3 个未满级项；`ChooseUpgrade` 提升对应 `levels` 等级（`upHealth` 同步增加当前生命）并推进关卡。
- **结算数据**：每次本局结束（通关、失败或暂停中放弃）由 `nightGame.onRunEnded` 汇总为 `runOutcome`（胜利、到达关卡、时长、击杀、完美闪避、重试次数、最高灯印等级）交给 `prof.recordRunEnd` 入账到灯录。

## 存档与灯录（profile）

- `profile.go` 是纯逻辑且不依赖 Mygo：`profile` 结构包含设置（静音、减弱闪烁）、上次配装、累计统计、成就列表、最佳战绩与历史记录。
- 读写使用原子写入（临时文件 + 改名）并做版本校验；缺失、损坏或非法字段回退到默认值，损坏文件会隔离改名后继续运行。
- 一局只入账一次：`recordRunTransitions` 通过前后状态迁移判断入场（`stateIntro` 计一次开始守夜，首次进入 `stateStageClear` / `stateVictory` / `stateDefeat` 时记账），放弃本局走 `abandonRunToTitle` 显式入账；重试不重复计守夜次数。
- 成就由 `achievementDefs` 中的 `current(profile)` 进度函数与目标值判定，解锁后持久化。
- `ui_records.go` 绘制灯录覆层（统计磁贴、成就卡片、历史与操作按钮），输入与开关由 `game.go` / `profile_game.go` 处理。

## 渲染与界面

- 所有界面在 1280×720 逻辑坐标中立即模式绘制；`render.go` / `setup_render.go` 提供战斗场景、特效与共享基元，`ui_*.go` 提供主题色板、字体分工、控件、动效、布局矩形和具体页面（标题、整备、战斗 HUD、覆层、灯录）。
- `ui_motion.go` 负责入场淡入、悬停/按压反馈、血条拖尾、能量缓动与“减弱闪烁”开关。
- 音频由 `sfx.go`（合成音效 + 并发限流）与 `bgm.go`（三首循环配乐 + Boss 战鼓层，后台按需合成、Boss 曲与战鼓层惰性构建）提供。

## 性能要点

- 热点循环（`world.Step`、`stepProjectiles`、`stepEnemies`、`stepPlayer`、`resolveSlash`）尽量压低分配：弹体复用槽位与命中切片、`projDead` 缓冲复用、投射物命中集合复用；`stepProjectiles` 稳态已做到 0 分配并由测试断言。
- `stats()` 自带缓存（键含英雄、灯器与灯印等级），命中结算与模拟步进直接调用即可；Boss 曲与战鼓层改为首次需要时在后台合成，缩短启动时间并减少常驻内存。
- 性能回归由 `BenchmarkBattleStep`、`BenchmarkStepProjectiles`、`BenchmarkBattleFrameDraw`、`TestStepProjectilesSteadyStateAllocFree` 等守护；`BenchmarkBattleFrameDraw` 包含 Mygo 软件渲染成本，只适合同机相对比较。

## 资源与构建

- `go:embed` 只打包 `assets/px`、`assets/ui`、`assets/fonts`；`assets/nightkeeper.ico` 仅用于生成 `icon_windows_amd64.syso`。
- `design/art/` 保存原始素材、提示词、回执与 Python 处理脚本，不参与 Go 构建。
- `scripts/build.ps1` 产出 Windows GUI 单文件 `build/NightKeeper.exe`；`scripts/check.ps1` 串起 gofmt、go vet 与 go test。
