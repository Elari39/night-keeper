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
- 失焦自动暂停战斗；暂停时提供继续、重试本关、返回标题（放弃本轮并结算未入账片段）、静音与减弱闪烁操作。
- 逻辑层不直接读取键盘鼠标：`world` 通过 `stepInput` 结构接收已解码的意图，因此可以在测试中脱离真实窗口驱动。
- `world.Step` 在入口处锁存闪步/绝技边沿到固定步缓冲（`inputBufferSeconds = 0.12`）：顿帧（`hitstop`）期间缓冲仍按固定步递减，恢复模拟后立即尝试消费；超过缓冲仍未触发会置 `dashDenyFX`/`burstDenyFX` 供 HUD 提示原因。暂停与清场会清空缓冲；黑边区域的鼠标左/右键不会触发攻击、绝技或切换鼠标瞄准。J 键自动瞄准半径按武器区分（`autoAimRange`：近战 190、弓/弩 640、星火杖 580、月轮 520）。

## 状态机

`world.state` 的取值与流转（`stateTitle`、`stateSetup`、`stateIntro`、`stateBattle`、`stateStageClear`、`stateUpgrade`、`stateVictory`、`stateDefeat`）：

```
stateTitle ──开始守夜──▶ stateSetup ──提灯出发──▶ stateIntro ──确认入场──▶ stateBattle
                                                                              │
                        ┌──────────── 波次全部清空 ───────────────────────────┤
                        ▼                                                     ▼
              stateStageClear（过关面板，确认继续）               stateDefeat（可重试/回标题）
                        │                                                     │
          ┌─────────────┴─────────────┐                            重试：回到当前关卡 stateBattle
          ▼                           ▼
  stateUpgrade（选印）         stateVictory（最终关通关总结）
          │
          ▼
  下一关 stateIntro ──▶ stateBattle
```

- 非最终关在 `stateStageClear` 确认后进入 `stateUpgrade`；若全部灯印已满级（`pickUpgrades` 为空）则直接进入下一关 `stateIntro`。选印通过 `ChooseUpgrade(choice)` 完成，`advanceStage` 负责切到下一关。
- 设置面板是另一个横切模态覆层 `settingsOpen`（优先级高于 `recordsOpen`，逻辑在 `game_settings.go` / `ui_settings.go`，矩形集中在 `ui_layout.go`）。`profileSettings`（schema v2 引入，当前 profile 整体为 schema v3）只存可比值类型（含 `[7]int` 主键码，0 表示默认键位），由 `nightGame.liveSettings()/applyLiveSettings()` 与 `g.muted`/`g.ui.reduced` 互相同步；`ui_keymap.go` 负责把整数码映射回 `ui.Key` 并处理改键保留键与冲突互换。`world` 不感知改键，`game.go` 的 `readBattleInput` 把主键码翻译成 `stepInput` 后传给 `world.Step`。
- 灯录（战绩、成就）是 `nightGame` 之上的横切覆层 `recordsOpen`（绘制在状态页面与暂停层之上），不是 `world` 状态；可在标题通过 `L` / 点击「灯录」打开，也可在暂停中按 `L` 打开。`recordsReturnToPause` 记录来源，关闭（`Esc`/`L`/`Enter`/`Space` 或点击非翻页区）后回到标题或原暂停界面（暂停中世界始终冻结）。所有按钮点击统一经 `game_dispatch.go` 的 `dispatchTarget(uiTarget)` 执行并带状态守卫，`effectiveClickTarget` 只把允许快捷继续页面的画布内空白点击映射到既有主操作 target，消除手写 `Rect.contains` 第二套判断。
- 暂停是 `world.paused` 标志而非独立状态，`stateBattle` 下才生效；重试（`RetryStage`）保留灯印并回满生命，但本关从第 1 阵重新出怪、清零本关计数器并增加 `retries` 与 `attempts`。

## 局内模拟（world）

- **配置**：`loadout` 选择英雄与灯器；默认开局四印为 `defaultLoadout()` 中的 `upEdge`（锋刃）、`upEnergy`（聚灯）、`upDash`（轻羽）、`upHealth`（铁骨），各 Lv.1，也可在整备改成任意四枚不同灯印。
- **数值**：`stats()` 根据英雄、灯器与当前灯印等级计算 `combatStats`，并以 `statsCacheKey`（英雄、灯器、灯印等级定长数组）缓存结果，键变化时自动重算，无需手动失效。
- **关卡**：`stages.go` 定义三关波次表，`enemies.go` 的 `stageScaling` 提供关卡生命/伤害缩放；`prepareStage` → `BeginBattle` → `startWave` → 清空后 `finishStage` → `ContinueStageClear`。
- **配置注册表**：`specs.go` 提供 `enemySpec`（纯逻辑数值 + `isBoss`/`bossVariant`/`chargeThreat`/`lightKnock`/`hasGuard`/`interruptMode`/`splits` 分类标记 + 贴图尺寸/击杀色/血条色调），`enemySpecFor` 返回只读指针；`weaponDef`（`loadout.go`）集中名称/文案/职业及 `interval`/`windup`/`autoAim`/`moveFactor`/`ultName`。Boss 族判定统一走 `spec.isBoss`（音乐按 `waveDef.boss`），贴图绑定集中在 `artSet.bitmapForKind`。
- **战斗**：`combat.go` 处理玩家移动、主武与三类绝技（击杀回血在 `world.killEnemy` 按 `stats().killHeal` 结算）；`enemies.go` 是敌人与 Boss 的 AI 和阶段（Boss 扇形使用 `actFanWindup` 锁定 `e.dir` 蓄力 `bossFanWindup` 后发射，二阶段环弹使用 `actRingWindup` 固定 `ringOffset` 蓄力后发射）；`projectiles.go` 统一敌我弹体（`homing` 追踪、`pierce` 额外贯穿数、`cutBudget` 清弹预算与 `gainEnergy` 清弹回能开关——普通主武弹清弹 1:1 互换并按 `gainEnergy` 回能，绝技弹清弹不回能，贯日箭凭 `cutBudget = sunArrowCutBudget`（8）可连续清除最多 8 颗敌弹且不返能量）；`qte.go` 负责完美闪避窗口与迟滞（含对已发射弹体、落雷、冲锋、盾卫砸击以及 Boss 扇形/环弹未来发射弹道的预测）；`fx.go` 提供短时特效（含 `qteFlash` 与拒绝提示计时衰减、按优先级淘汰的飘字池）。
- **选印**：`pickUpgrades` 从全部灯印中抽取至多 3 个未满级项；`ChooseUpgrade` 提升对应 `levels` 等级（`upHealth` 同步增加当前生命）并推进关卡；进入选印默认 `upgradeFocus = -1` 防止连续按确认误选，无焦点按确认会给出操作提示。
- **结算数据**：采用「尝试片段增量入账」。`nightGame` 记录当前尝试已入账游标（`segCommittedKills/Qtes/Time`），在任何清零或跨越前（过关 `stateStageClear`、进入失败 `stateDefeat`、手动 `retryStage()`、放弃 `abandonRunToTitle()`、胜利 `onRunEnded(true)`）只把 `stageKills / stageQtes / stageTime` 的未入账增量交给 `prof.recordRunProgress` 或尾段 `prof.recordRunEnd` 入账一次；重试清零的是本关计数器而非生涯已入账量，因此多次失败重试绝不会重复累加。`Runs` 只在 `stateSetup → stateIntro` 增加一次，`Wins` 只在进入 `stateVictory` 增加一次，`Defeats` 统计真正进入 `stateDefeat` 的次数（`百折不回` 仅看胜利时 `Defeats > 0`），`BestTime` 取各成功关卡 `stageSummary.time` 之和（不含失败重打、暂停、选印与顿帧）。

## 存档与灯录（profile）

- `profile.go` 是纯逻辑且不依赖 Mygo：`profile` 结构包含 `Version`、`Settings`（静音、减弱闪烁）、`Loadout`/`HasLoadout`、`Stats`（生涯统计、最佳纪录、`MaxedRune` 与 `Defeats` 等持久化标量）。
- 写入通过 `writeProfileAtomic`（同目录临时文件 + `Sync` + 原子改名）。`profileStore` 以 `persisted`（上次成功落盘快照）和 `dirty` 追踪落盘状态，`mutate` 在同一把锁内完成复制、修改与提交；写盘失败会保留 `dirty` 并在后续相同值提交或每 2 秒定时 `retrySave` 时重试，同时把错误提示显示在灯录/暂停页。非 `ENOENT` 读取失败、隔离改名失败以及文件 `Version` 高于当前版本都会设置 `writeProtected`：会话内仍可游玩，但绝不覆盖磁盘原文件（未来版本也不会被改名隔离）。当前版本的损坏/非法文件通过 `os.Rename` 移到带时间戳的 `profile.json.corrupt-YYYYMMDD-HHMMSS` 备份（不删除历史备份），再按默认值开始；预留低版本显式迁移分支。
- 入账状态迁移见上节「结算数据」：守夜次数只在入场时计一次，重试不计新守夜，累计产出按片段增量只记一次。
- 成就由 `achievementDefs` 中的 `Current(profileStats)` 进度函数与目标值即时派生，不单独存成就列表（`MaxedRune` 本身是 Stats 的持久化字段）。
- `ui_records.go` 绘制灯录覆层（8 个统计磁贴与成就卡片），输入与开关由 `game.go` / `profile_game.go` 处理；标题/灯录读取生涯统计用零分配 `statsSnapshot()`。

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
