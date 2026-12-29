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
- 设置面板是另一个横切模态覆层 `settingsOpen`（优先级高于 `recordsOpen`，逻辑在 `game_settings.go` / `ui_settings.go`，矩形集中在 `ui_layout.go`）。`profileSettings`（schema v2 引入，当前 profile 整体为 schema v4）只存可比值类型（含 `[7]int` 主键码，0 表示默认键位），由 `nightGame.liveSettings()/applyLiveSettings()` 与 `g.muted`/`g.ui.reduced` 互相同步；`ui_keymap.go` 负责把整数码映射回 `ui.Key` 并处理改键保留键与冲突互换。`world` 不感知改键，`game.go` 的 `readBattleInput` 把主键码翻译成 `stepInput` 后传给 `world.Step`。
- 灯录 Hub 是 `nightGame` 之上的横切覆层 `recordsOpen`（绘制在状态页面与暂停层之上），不是 `world` 状态；可在标题通过 `L` / 点击「灯录」打开，也可在暂停中按 `L` 打开。`recordsReturnToPause` 记录来源，关闭（`Esc`/`L`/`Enter`/`Space` 或点击非交互空白处）后回到标题或原暂停界面（暂停中世界始终冻结）。Hub 内部有四个页签（`recordsTab` 0..3：印记成就/最近对局/灯器专精/夜行图鉴），页签切换、列表选择（`runSel`/`codexSel`）、图鉴子分类（`codexCat`）与 `targetRecordsTab`/`targetRunSelect`/`targetCodexCat`/`targetCodexSelect` 点击全部走 `dispatchTarget` 并受 `recordsInteractiveTarget` 保护——交互点击不会触发「点空白关闭」，新模态打开时 Hub 字段一并重置。整备界面另有一个互斥模态 `challengeOpen`（进阶 A0–A5 与每日/自定义种子挑战，`ui_challenge.go`，由左栏入口或 `V` 打开），它在 `game.go` 模态分发链与 `M`/`F` 全局开关、`sameSurface`、`targetAtLogical` 中均位于最前优先级；`openTalents`/`openChallenge` 互相清理其它模态开关。种子文本编辑是 `challengeOpen` 内的子焦点 `seedEditing`（不是独立模态），其开启期间 `Esc` 仅放弃本次编辑，`A–Z`/`0–9`/`Backspace` 进入种子缓冲而不触发整备快捷键。所有按钮点击统一经 `game_dispatch.go` 的 `dispatchTarget(uiTarget)` 执行并带状态守卫，`effectiveClickTarget` 只把允许快捷继续页面的画布内空白点击映射到既有主操作 target，消除手写 `Rect.contains` 第二套判断。
- 暂停是 `world.paused` 标志而非独立状态，`stateBattle` 下才生效；重试（`RetryStage`）保留灯印并回满生命，但本关从第 1 阵重新出怪、清零本关计数器并增加 `retries` 与 `attempts`。

## 局内模拟（world）

- **配置**：`loadout` 选择英雄与灯器；默认开局四印为 `defaultLoadout()` 中的 `upEdge`（锋刃）、`upEnergy`（聚灯）、`upDash`（轻羽）、`upHealth`（铁骨），各 Lv.1，也可在整备改成任意四枚不同灯印。
- **数值**：`stats()` 根据英雄、灯器与当前灯印等级计算 `combatStats`，并以 `statsCacheKey`（英雄、灯器、灯印等级定长数组与 `metaBonuses` 开局快照）缓存结果，键变化时自动重算，无需手动失效。
- **关卡**：`stages.go` 定义**四关**波次表与每关 `rx/ry` 场地椭圆半径、`lampTide` 灯潮标记（stage 0..2 为 `540×275`，第 4 关永夜灯冢 `500×250`），`enemies.go` 的 `stageScaling` 提供关卡生命/伤害缩放（表尾 `{145,130}`，超表以最后一行动态外推）；`prepareStage` → `BeginBattle` → `startWave` → 清空后 `finishStage` → `ContinueStageClear`。第 4 关环境机制在 `stage4_tide.go`（`lampTideRadius=145`、周期 26s 平滑闭合暖灯域，域内主武 +15% 与涓流回能、域外零惩罚，暂停/顿帧冻结）。碰撞、出生、弹体出界与射线截断统一走 `w.clampArenaP`/`w.insideArenaP`/`w.arenaSpawnP`/`w.arenaRayDist`，保留包级默认椭圆函数兼容旧纯函数测试。
- **配置注册表**：`specs.go` 提供 `enemySpec`（纯逻辑数值 + `isBoss`/`bossVariant`/`chargeThreat`/`lightKnock`/`hasGuard`/`interruptMode`/`splits` 分类标记 + 贴图尺寸/击杀色/血条色调），`enemySpecFor` 返回只读指针；`weaponDef`（`loadout.go`）集中名称/文案/职业及 `interval`/`windup`/`autoAim`/`moveFactor`/`ultName`。Boss 族判定统一走 `spec.isBoss`（音乐按 `waveDef.boss`），贴图绑定集中在 `artSet.bitmapForKind`。
- **战斗**：`combat.go` 处理玩家移动、主武与三类绝技（击杀回血在 `world.killEnemy` 按 `stats().killHeal` 结算）；`enemies.go` 是敌人与 Boss 的 AI 和阶段（ Boss 扇形使用 `actFanWindup` 锁定 `e.dir` 蓄力 `bossFanWindup` 后发射，二阶段环弹使用 `actRingWindup` 固定 `ringOffset` 蓄力后发射；`enemies_b3.go` 实现鸣铃祭司铃膜咏唱与阴烛傀引燃/短殉爆及金边精英/灯露掉落，`boss_xuanming.go` 实现玄冥灯主专属 AI 与错角双波螺旋弹）；`projectiles.go` 统一敌我弹体（`homing` 追踪、`pierce` 额外贯穿数、`cutBudget` 清弹预算与 `gainEnergy` 清弹回能开关——普通主武弹清弹 1:1 互换并按 `gainEnergy` 回能，绝技弹清弹不回能，贯日箭凭 `cutBudget = sunArrowCutBudget`（8）可连续清除最多 8 颗敌弹且不返能量）；`qte.go` 负责完美闪避窗口与迟滞（含对已发射弹体、落雷、冲锋、盾卫砸击以及 Boss 扇形/环弹未来发射弹道的预测）；`fx.go` 提供短时特效（含 `qteFlash` 与拒绝提示计时衰减、按优先级淘汰的飘字池）。
- **选印与权重重骰**：全部 24 枚灯印最高 Lv.3（`maxUpgradeLevel = 3`，旧 14 枚 ID 0..13 永不变，机制灯印 14..23 尾追加），显式 `[4]float64` 分级曲线在 `computeStatsFor`；`draft.go` 负责主标签推导 `draftFocusTag`（平票取低位）、权重倾斜（基础 100 + 已持有 +60 + 新灯印 +20 + 主标签 +40，独立 `draftRng`）与 `pickUpgradesWeighted` 主标签保底、`RerollDraft`（先扣 `freeRerolls` 再扣 `rerollTokens`，8 次内避开旧三张集合且不改变 `draftCtx`）；`ChooseUpgrade` 提升等级（`upHealth` 同步增加当前生命）并推进关卡，进入选印默认 `upgradeFocus = -1` 防误选。
- **机制钩子、延迟队列与 `noProc` 护栏**（`rune_mech.go`）：10 枚机制灯印与 4 英雄动态被动状态集中在定长结构 `world.mech`（不进 `statsCacheKey`，`resetRun` 清零；白露月护 `bailuUsed` 按关重置），所有机制产弹统一写入定长 `mech.pendingShots [16]projectile` 在 `Step` 中 `stepProjectiles` 完成压缩之后（且不在其空切片提前 return 内）由 `flushPendingShots()` 冲刷——杜绝 `resolveFriendlyProjectile` 持有指针期间的 append 重分配悬针。白露致命伤月护在 `hurtPlayer` 内只置 `bailuClearPending`：弹体来源在 `stepProjectiles` 内只标 `dead[j]=true` 不缩 slice，非弹体来源在 `Step` 安全点 `applyBailuClearCompact` 压缩。派生弹与派生伤害带 `noProc`/`primary` 标记，经 `killEnemyWithOptions(e, noProc)` 跳过击杀回能与回春回血、余凝扩散与溅星二次触发（保留击杀计数与纸傀分裂，且 `onPuppetKilled` 在 `spawnPaperlets` 可能 append 切片前用局部 ID/坐标快照执行）。危险区关联字段 `hazard.sourceID` 存 `enemyID + 1`（`0` 恒为无关联哨兵，防 `id==0` 漏清阴烛傀引燃）。
- **随机流分离**：`world` 持有四路独立 PCG 流并由 `w.seed` 确定性派生：`rng`（波次角度/Boss 召唤与花样）、`draftRng`（选印与重骰）、`fxRng`（纯视觉粒子，绝不反向影响战斗）、`combatRng`（伤害/暴击浮动）。`resetRNGStreams` 只在 `newWorld`/`resetRun` 调用；`RetryStage` 保留随机流现状而重置本关布阵，新挑战开局则由 `startRunFromSetup` 重设 `w.seed` 后走 `resetRun` 重播全部流，保证同种子码+同输入完全确定性。词缀抽取 `pickDailyAffixes` 与 `RerollDraft` 的局部探测使用独立局部 PCG，不额外消耗世界流。
- **天赋快照与缓存键**：`meta.go` 的 `metaBonuses`（天赋 5 项全满总增益 ≤12% 硬上限，外加 4C 词缀/Ascension 的 `energyAdd/dashCDAdd/hpFlatAdd/qteWindowSub` 字段，全零值与 `computeStatsFor` 位级一致）只在 `resetRun` 从 `nextMetaBonuses` 赋值并叠加 `runMods` 玩家侧修饰，**绝不在 `clearBattlefield` 赋值**，因此 `RetryStage` 永不把局中天赋/难度改动泄漏进当前局快照。
- **4C 进阶与种子挑战修饰注入**：`nightGame.startRunFromSetup()` 是整备页 `Enter`/`Space`/「提灯出发」按钮和模态「提灯出发」的唯一开局入口（直接测试调用 `w.StartRun()` 保持原行为不变）。它在 `w.StartRun()` 前写入 `w.runMode`、`w.ascension`、`w.seed`、`w.seedLabel`、`w.affixPos/affixNeg`：普通/进阶把 `w.seed` 恢复为非挑战种子 `normalSeed` 并把模式规范为 `runModeNormal`(A0) 或 `runModeAscension`(A1+)；每日/自定义把 `w.seed` 设为 `seedFromCode` 结果、强制 `ascension = 0` 并记录挑战种子码与词缀下标。`world.resetRun()` 据此调用 `buildRunModifiers` 计算 `w.runMods`（敌方 HP/弹速/移速/精英强化/Boss 预警倍率/过关回血/免费重骰开关）并把玩家侧词缀与 QTE 窗口减量合并进 `w.metaBonuses` 快照（`metaBonuses` 新增 `energyAdd/dashCDAdd/hpFlatAdd/qteWindowSub` 四个零中性字段并纳入 `statsCacheKey`）。`RetryStage` 不调用 `resetRun`，因此局中一切重试保持同一组难度/词缀快照。
- **敌人侧缩放与 QTE/渲染一致性**：非 Boss HP 与 Boss HP 分别在 `addEnemy` 乘 `enemyHPAdd`/`bossHPAdd`（默认 0 跳过乘法保持浮点位级一致），`e.speed` 乘 `enemyMoveAdd`；所有敌方弹体唯一经 `w.addProjectile` 按 `enemyShotSpeedMul()` 缩放初速度，`qte.go` 未发射扇形/环弹/螺旋弹的预测速度同步乘 `enemyShotSpeedMul()`。Boss 预警通过 `w.bossWindupDuration(base, floorSec)` 设置 `actionTimer` 并把实际起始时长写入 `enemy.windupDur`，`render.go`/`render_stage4.go` 的扇形/冲锋/环弹/螺旋进度弧用 `windupTotal(default)` 读取真实起始时长，QTE 预测读 `actionTimer` 天然同步。
- **挑战结算隔离**：`runOutcome` 新增 `Mode`/`Ascension`/`ShardMul`（零值对旧调用方完全兼容：`Mode=0` 为普通，`ShardMul=0` 视为 1.0）；`recordRunEnd` 只在 `Mode == runModeNormal` 时刷新 `Stats.BestTime`，胜利灯屑按 `scaledShardAmount` 倍率入账（阶段首过灯屑同样乘倍率）。`profileStore.recordChallengeOutcome` 在单次 `mutateIf` 中原子更新各阶 `AscensionWins`、`AscensionBestTime`、按「通关当前最高解锁阶」规则推进 `AscensionUnlocked`（封顶 A5），并对 `runModeDaily` 胜利按 `DailyFirstWinDate != dateStr` 去重发放 +6 灯屑；自定义挑战不影响每日日期与任何最佳时间。
- **结算数据**：采用「尝试片段增量入账」。`nightGame` 记录当前尝试已入账游标（`segCommittedKills/Qtes/Time`），在任何清零或跨越前（过关 `stateStageClear`、进入失败 `stateDefeat`、手动 `retryStage()`、放弃 `abandonRunToTitle()`、胜利 `onRunEnded(true)`）只把 `stageKills / stageQtes / stageTime` 的未入账增量交给 `prof.recordRunProgress` 或尾段 `prof.recordRunEnd` 入账一次；重试清零的是本关计数器而非生涯已入账量，因此多次失败重试绝不会重复累加。`Runs` 只在 `stateSetup → stateIntro` 增加一次，`Wins` 只在进入 `stateVictory` 增加一次，`Defeats` 统计真正进入 `stateDefeat` 的次数（`百折不回` 仅看胜利时 `Defeats > 0`），`BestTime` 取各成功关卡 `stageSummary.time` 之和（不含失败重打、暂停、选印与顿帧）。

## 存档与灯录（profile）

- `profile.go` 是纯逻辑且不依赖 Mygo：`profile` 结构包含 `Version`（当前 `profileVersion = 4`）、`Settings`、`Loadout`/`HasLoadout`、`Stats`（生涯统计、最佳纪录等全标量可 `==`）与 `Meta`（4A 起的天赋/灯屑/持久化点亮成就/外观/预设，4B 起的最近对局切片/24 组专精/图鉴掩码，以及预置给 4C 的每日首胜与进阶字段——`Meta` 含切片故深拷走 `cloneProfile`/`cloneMetaProfile`、比较走 `profilesEqual`/`metaProfileEqual`，`clone`/`equal` 均接入 `records_meta.go`）。存档 schema 演进：v1→v2 扩展设置、v2→v3 `Meta`、v3→v4 灯录 Hub 与预置 4C 字段；4C 沿用 v4 未再升版。
- 写入通过 `writeProfileAtomic`（同目录临时文件 + `Sync` + 原子改名）。`profileStore` 以 `persisted`（上次成功落盘快照）和 `dirty` 追踪落盘状态，`mutate` 在同一把锁内完成复制、修改与提交；写盘失败会保留 `dirty` 并在后续相同值提交或每 2 秒定时 `retrySave` 时重试，同时把错误提示显示在灯录/暂停页。非 `ENOENT` 读取失败、隔离改名失败以及文件 `Version` 高于当前版本都会设置 `writeProtected`：会话内仍可游玩，但绝不覆盖磁盘原文件（未来版本也不会被改名隔离）。当前版本的损坏/非法文件通过 `os.Rename` 移到带时间戳的 `profile.json.corrupt-YYYYMMDD-HHMMSS` 备份（不删除历史备份），再按默认值开始；`migrateProfileToCurrent` 循环执行显式低版本迁移链 `v1→v2→v3→v4`（v1→v2 设置扩展、v2→v3 `Meta` 天赋与点亮成就、v3→v4 灯录 Hub 字段与预置进阶/每日字段），迁移后原子写回当前版本。
- 入账状态迁移见上节「结算数据」：守夜次数只在入场时计一次，重试不计新守夜，累计产出按片段增量只记一次。
- 成就进度由 `achievementDefs` 中的 `Current(profileStats)` 派生，但点亮状态持久化在 `Meta.LitAchievements`：`mutate`/`mutateIf` 末尾统一调用幂等的 `syncLitAchievements`（并同步发放一次性首亮灯屑奖励），保证点亮后永不灭灯、首亮奖励只发一次。`mutateIf` 在回调返回 `false` 时直接丢弃克隆体，失败操作零磁盘写。
- **灯录 Hub 数据层**（`records_meta.go`，全部纯逻辑且字段可 `==` 比较）：`Meta.RecentRuns` 最多前插保留 20 条 `runRecord`（包含 `Defeats` 本轮真实失败次数、`Abandoned`、`Mode` 0..3 与 `SeedText`）；`nightGame.runHistoryRecorded` 确保每轮只在终局（胜利或放弃）写一条摘要，过程中进 `stateDefeat` 只累计 `g.runDefeats` 不写历史。`Meta.Mastery [24]masteryEntry` 以 `hero*6+weapon` 编码索引，终身累计 `Runs/Wins` 不受 20 条列表上限影响，最佳时间仅在胜利时更新且严格区分 `runModeNormal`（更新 `BestClearSeconds`）与 `runModeAscension`（更新 `BestAscensionClear` 与 `BestAscensionLevel`），每日/自定义挑战只累计场次与胜场。`Meta.EnemyCodexMask` 与 `runSegment.EnemyMask` 走片段 OR 幂等入账（游标 `segCommittedEnemyMask`），世界侧在 `addEnemy` 置位 `seenEnemyMask`。
- **渲染与共享预览**：`ui_records.go` 绘制 Hub 外壳，`ui_records_hub.go` 绘制成就/最近对局/专精三页，`ui_codex.go` 绘制图鉴（列表与详情复用 `enemyBitmap`、`drawWeaponGlyph`、`drawRuneGlyph`，零额外 AI 美术开销）。图鉴灯印 Lv.1–3 预览与选印卡共用 `preview.go` 的 `formatUpgradeDelta(hero, levels, meta, ...)`；`codexRuneLevelLines` 在干净基线 `metaBonuses{}` 下计算并与 `upgradePreview` 逐字相等（有单测锁定）。

## 渲染与界面

- 所有界面在 1280×720 逻辑坐标中立即模式绘制；`render.go` / `setup_render.go` 提供战斗场景、特效与共享基元，`ui_*.go` 提供主题色板、字体分工、控件、动效、布局矩形和具体页面（标题、整备、战斗 HUD、覆层、灯录）。
- `ui_motion.go` 负责入场淡入、悬停/按压反馈、血条拖尾、能量缓动与“减弱闪烁”开关。
- 音频由 `sfx.go`（合成音效 + 并发限流）与 `bgm.go`（三首循环配乐 + Boss 战鼓层，后台按需合成、Boss 曲与战鼓层惰性构建）提供。

## 性能要点

- 热点循环（`world.Step`、`stepProjectiles`、`stepEnemies`、`stepPlayer`、`resolveSlash`）尽量压低分配：弹体复用槽位与命中切片、`projDead` 缓冲复用、投射物命中集合复用；`stepProjectiles` 稳态已做到 0 分配并由测试断言。
- `stats()` 自带缓存（键含英雄、灯器、灯印等级与 `metaBonuses`），命中结算与模拟步进直接调用即可；Boss 曲与战鼓层改为首次需要时在后台合成，缩短启动时间并减少常驻内存。UI 侧已消除 `wrapCJK` O(n²) 子串分配与圆形描边重复三角函数（`0262603`），24 灯印徽章紧凑排布走零分配指标函数。
- 性能回归由 `BenchmarkBattleStep`、`BenchmarkStepProjectiles`、`BenchmarkBattleFrameDraw`、`TestStepProjectilesSteadyStateAllocFree` 等守护；`BenchmarkBattleFrameDraw` 包含 Mygo 软件渲染成本，只适合同机相对比较。

## 资源与构建

- `go:embed` 只打包 `assets/px`、`assets/ui`、`assets/fonts`；`assets/nightkeeper.ico` 仅用于生成 `icon_windows_amd64.syso`。
- `design/art/` 保存原始素材、提示词、回执与 Python 处理脚本，不参与 Go 构建。
- `scripts/build.ps1` 产出 Windows GUI 单文件 `build/NightKeeper.exe`，支持 `-Version`（`-ldflags` 注入 `main.version`，标题右下角显示）与 `-Package`（生成 `NightKeeper-<ver>-windows-amd64.zip` 内含 `LICENSE`、`THIRD_PARTY_NOTICES.md`、`README.md`、`PLAY.txt` 与包内 `SHA256SUMS.txt`，解压复算哈希验证，并写出 zip 外挂 `.sha256`）；`scripts/check.ps1` 串起 gofmt、go vet 与 go test。发布合规：根 `LICENSE`（MIT，`Elari39`）、`THIRD_PARTY_NOTICES.md`（6 个实际链接 Go 模块完整 LICENSE 原文 + 字体完整 OFL 1.1 全文）与已补全全文的 `assets/fonts/OFL.txt` 全部入库。
