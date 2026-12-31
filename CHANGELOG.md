# 变更记录

### 潮门天阙与试炼场

- 第五关改用月下石台与城堡合成底图，潮门遗将使用独立潮甲长戟立绘与独立白剪影（早期复用玄冥立绘与银蓝星盘已完成替换，星弧仅在二阶段/蓄力战术提示时出现）。潮汐倒计时移至生命条下方，三圈预警直接读取实际伤害区域和剩余引信。
- 训练、连战、无尽分别显示轮次、重试范围和进度。无尽选印显示实际波间回血比例。主线胜利快照补全四次路线选择。

格式参考 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.1.0/)，版本号遵循语义化版本。

## [Unreleased]

### 立绘与武器打击美术精修（批次 A–D）

- **批次 A（`4babe77`）命中语法与色板归位**：命中特效统一在受击表面接触点发射（`emitBodyHitFX` 合并基础/弹体重复爆点，溅射副目标与机制 `noProc` 降级），`impactFX` 增加 `impactKind`（普通/重击/暴击/劈砍/格挡/碎甲/铃膜）与池化 `tier` 淘汰；新增 `fxJade / fxEmberCopper / fxMoonSilver / fxBronze` 色板，`burstStyle` 解耦法阵形状（QTE 保留青色双方阵、星环改紫金星芒法阵）；残月刀锥形月牙刀光三段区分、弓矢/重弩带深衬底渐细方向拖尾、星火杖四角紫金星弹、月轮去返分色与自转、剑澜刀波月牙，星璃被动「星芒」弹加短蝶翼光片。**全局 `hitstop` 数值与触发条件零改动**（有专项锁测试）。
- **批次 B（`e9b754e`）顿震解耦、白闪与挂点接口**：新增 `view_feedback.go` 表现时钟与指数包络 `shakeAmp`，震屏在 `hitstop` 定格期间继续振荡衰减并按事件分级上限（4/6/10px）钳制，接入 `ShakeScale`、`ReducedFlash`/`ReducedMotion` 与暂停/模态门控，背景以 0.25 系数视差移动（零偏移逐像素等于旧绘制）。敌人与英雄预建预乘白剪影位图缓存替换乘法暗黄受击染色，非格挡命中触发白闪峰值与局部挤压恢复。建立脚底支点 `computeHeroFrame` 与 `heroVisualSpec`（待机零倾角、前倾方向跟随 `attackDir.x` 去负号、取消水平 lunge 滑步、徽标锚定新 `headTop`）。
- **批次 C（`d9d5be4`）平滑赛璐璐立绘与六灯器**：四角色统一为约 2.6–2.7 头身平滑赛璐璐（640 立绘、同源 256 抗锯齿战斗精灵、192 胸像），HUD 圆裁头像与整备切换卡改用 192 胸像，标题页固定星璃看板娘并保留「蓝蝶提灯人」称号与右肩领口蓝蝶珐琅徽记。新增 6 把独立手持灯器贴图（握柄 `(128,128)`、轴向 `+X`/弓竖直），实现六武器挥动/拉弓/后坐/蓄力姿态曲线与整备立绘持械预览，四人被动文案统一两行纯被动并区分 `heroAccent` 与角色光照色。目检中重做了挥砍刀光为手部支点极坐标刀尖锚定月牙（前摇不拖尾、尾尖在过去刀尖、前缘包住刀尖），以池化 `ui.Path` 赛璐璐色带绘制消除旧弧光「橄榄豆」脱节。`gen_content_art.py`（`DRAWING_API_*`）10 个新 key 单次尝试成功 7 个、3 个 HTTP 200 缺 `data` 严格零重试；2 把失败武器与 4 张 Q 版立绘用内置 `ImageGen` 单参考精修补齐，其余后处理全离线完成。
- **批次 D（本批）潮门遗将独立立绘与快照收口**：新增 `tide_warden` 独立 Boss 立绘（断角尖战盔、覆面冷银面具、海兽首吞肩重甲、长柄潮头战戟、掌心潮汐星核、缺月半环背饰；用 `DRAWING_API_*` 环境变量接口单次请求成功，`ImageGen` 零调用、零额外生图额度），384×384 平滑 RGBA 写入 `assets/px/tide_warden.png`；`artSet.tideWarden` 与 `bitmapForKind` 拆开 `kindTideWarden`/`kindXuanming`，删除乘法蓝染 `RGB(207,225,255)` 与二阶段粉染，接入同源白剪影，去掉 `uiSpirit` 青光环改为冷银蓝光，`drawTideCrown` 仅在二阶段（`phase>=2`）或 `actTideWindup` 蓄力时显示。全量重跑 4 个快照测试产出 `docs/preview/` 全部 30 张原图，`ViewImage` 目检后字节一致覆盖（保留 7 个历史别名映射，0 增删文件）；同步 `ASSETS.md`、`ARCHITECTURE.md`、`CONVENTIONS.md` 与方案 HTML 完成状态。训练场 `practiceEnemyKinds` 固定 4×2 精选 8 靶列表保持不变。

### 守夜人、招式与战场光照

- 四名守夜人的角色光照及闪步残影各有配色，近战弧光跟随实际攻击角度和距离。
- 剑系绝技绘制尖瓣灯阵，术士绝技绘制交叠星阵。贯日箭和星芒使用独立轮廓。低特效保留招式形状并省去装饰光晕。
- 五个战场的灯光贴合原画中的灯笼、石柱和窗户。移除容易与拾取物混淆的地面光点，保留战斗警示的绘制优先级。

### 暗夜哥特主题与原生窗口

- Windows 等首帧绘制后显示窗口，并按实际外框尺寸换算 960 × 540 的内容区下限。缩至下限时也会保存窗口尺寸。

- 标题、整备、战斗读数、暂停、试炼场、各类弹窗和结算统一使用旧金边饰、暗红主按钮和象牙色正文。主线目标与终局首领从关卡数据读取。
- 窗口顶部保留系统按钮与拖动区，支持双击最大化、边缘缩放和 F11。等比画面以外的背景、标题栏与按钮不会触发游戏操作，最大化也不会改写还原尺寸。
- 星璃换用原创月冠骑士形象。后续立绘精修已将四位守夜人统一升级为平滑赛璐璐：标题页固定星璃高清立绘（保留「蓝蝶提灯人」称号与蓝蝶徽记），整备使用 640 高清立绘，HUD 与切换卡使用 192 胸像，战斗与残影使用同源 256 平滑抗锯齿精灵（不再使用 64 色量化像素精灵）。首页与通关页分别使用月夜城堡和破晓横幅。角色属性、存档格式与操作流程保持兼容。
- 新增窗口安全区、缩放与输入回归测试。美术脚本可按资源名选择性离线处理。

### 第五关「潮门天阙」与潮门遗将

- 主线从四关扩展为五关。第五关加入前两阵的新妖物编队、终阵首领潮门遗将，以及对应的关卡缩放、场地边界、标题/结算文案和五关流程回归测试。
- 新增环境机制「潮汐裂隙」。固定步周期生成三个危险圈，沿用现有 `hazard`、QTE 预测、失败归因和战斗回放路径，暂停时冻结并在清场时重置。
- 潮门遗将拥有冲锋、锁定扇形、三圈潮汐爆裂、爆裂后的八向环弹、二阶段「裂潮」和援军逻辑。Boss 预警与二阶段 HUD 已接入生产渲染。
- 新增 `stage5_rift_battle.png` 快照。快照由 `TestRenderSnapshots` 生成并完成目检后同步到 `docs/preview/`，展示第五关潮汐裂隙与首领三圈蓄力预警。
- 第五关底图 `assets/px/bg_stage5.png` 最初复用 `bg_stage4.png` 的无文字底图变体并使用独立文件名嵌入（现已换成月下石台与城堡合成底图），运行时叠加潮线和裂隙提示。潮门遗将最初暂时复用玄冥灯主立绘 fallback，现已在批次 D 换成独立 Boss 立绘 `assets/px/tide_warden.png`。
- 全流程、第五关环境、Boss 三圈蓄力和八向环弹测试已覆盖，继续使用 schema v4 与运行期字段，不改变旧存档迁移链。

### 文字布局缓存与性能回归

- `wrapCJK` 与 `fitText` 现在使用有界共享缓存，键包含完整文案、字号、字重和最大宽度。缓存命中不再重复执行中文换行、测宽和单行截断，容量达到上限时整体清理，避免动态战斗文案无限增长。
- 保留原有二分换行和截断算法，新增缓存复用、容量上限与输出等价测试。`TestWrapAndFitTextMatchLinearReference` 继续逐字比较旧线性参考实现。
- `BenchmarkWrapCJK` 在同机三次复跑中约为 `3.3–3.4 µs/op`、`48 B/op`、`1 allocs/op`（单次 benchmark 迭代包含 16 段重复换行），用于观察稳态缓存命中成本。

### 战斗回放与渲染性能分层

- 暂停、失败和过关页可用 `V` 进入当前战斗尝试的固定步回放。回放保存四路 PCG 随机流起点、逐帧输入和状态摘要，播放时逐步校验位置、灯命、灯能、敌人、弹体与危险区状态。`P` / `Space` 播放或暂停，`R` 重播，`→` 单步，`Esc` 恢复原画面。回放是会话数据，不写入普通结算或 schema v4 存档。
- `F` 低特效开关现在会跳过装饰性粒子、残影、速度线和环境脉动，危险区与敌人预警始终保留。新增背景、粒子、角色、预警、HUD、完整场景和低特效场景分层基准。
- 新增四名角色 × 六件灯器的短测平衡矩阵，补充全部配装组合的终局性与至少一局胜利回归检查。新增回放、低特效预警保留和交互入口测试，并加入 `replay_overlay.png` 目检快照。

### 训练场、Boss 连战、战斗属性与战绩复用

- 标题页新增训练场（`Y`）与 Boss 连战（`H`）。训练场可选择八种敌人或首领，击破后自动刷新。Boss 连战按吞光魇 → 玄冥灯主连续挑战，两种活动均使用当前整备且不计入普通战绩、成就、灯屑或每日首胜。
- 暂停菜单新增战斗属性面板（`I`），实时展示主武、暴击、绝技、生命、承伤、移速、闪步冷却、完美闪避窗口与回血等属性。模态打开时会拦截静音和减闪快捷键，避免按键穿透。
- 最近对局保存开局英雄、灯器、四枚灯印、灯印等级、各关用时、路线与入场次数。标题页灯录的最近对局详情可将保存过的配装复用到整备界面，旧版 v4 记录仍可正常读取。
- 训练场与 Boss 连战切轮时清零本轮计时和关卡临时计数，重试不会污染普通结算。新增训练/连战 UI、命中测试和 1280×720 / 960×540 目检快照。

### 无尽守夜

- 标题页与训练入口新增无尽守夜（`Z`）。模式固定使用永夜灯冢场地，每波随机组合已解锁敌人，敌人生命与伤害随波次递增，第三波之后每三波提供一次三选一灯印强化，第五波起交替出现吞光魇与玄冥灯主。
- 波次之间保留当前构筑并回复少量灯命，重试从第一波重新开始。训练活动只存在于当前会话，不写入普通战绩、灯录专精、成就、灯屑或每日首胜，仍沿用固定步模拟和现有预警、精英与 Boss 规则。
- 新增无尽波次生成、难度缩放、灯印强化上下文、标题入口与 HUD/暂停/失败页提示，以及波次、Boss 交替、强化节点和重试行为测试。

### 关间奇遇、灯器进化与失败复盘

- 前三关结算各出现一个不同的奇遇。灯祭、夜市、残灯商人和烬火契均可跳过，按 `E` 或点击卡片切换参与状态，确认路线时生效。种子挑战可复现，重试不会重复扣费或发奖。
- 六件灯器各有一组双印配方，第二关起自动进化。整备、总览、选印和图鉴提供配方提示，暂停显示进化效果。近战弧光和残影跟随实际攻击范围。
- 失败页显示致命一击的妖物、精英词缀、招式、命中前灯命、伤害和躲避建议。弹体和延迟爆炸保留攻击来源。
- 增加 96 局进化配装自动对战、奇遇与伤害归因测试。存档仍为 v4。

### 灯印共鸣与关间路线

- 两枚不同的同标签灯印即可共鸣。七个流派可以同时生效，双标签分别计数。整备和选印显示效果，战斗中可从暂停菜单查看本轮搭配。
- 前三关结算可选择暖灯道或猎夜道。暖灯道在阵间补充灯命，猎夜道立即提供重骰符并在下一关增派两名精英。重试沿用已选路线，胜利页展示整轮路线。
- 新增两条路线的 192 局自动对战与键鼠、重试、奖励结算和双标签回归测试。继续使用 v4 存档。

### 灯印构筑与结算

- 整备和灯印总览实时显示七种流派及匹配数量。总览显示双标签，选印和重骰用金色「契合」标记同流派灯印，并在同流派全部满级后更新提示。抽取权重、平票顺序和关卡数值保持原样。
- 普通和进阶每次出发使用新种子，重试延续本轮随机流。每日首胜归属开局时的本地日期，跨午夜不占次日奖励。
- 修复暂停放弃时漏记精英和灯屑的问题。一次过关或终局的相关变更合并写入，保留 v4 存档。胜利页统计整轮击杀、完美闪避和承伤，最佳时间只计成功过关的尝试。
- 每次暂停默认选中继续，进入选印时清空焦点。战斗按键提示随改键更新，「厚灯」过关回复显示为 40%。调整总览、暂停设置、入场词缀和胜利奖励的排版。

### Added / Changed（批次 P3：发布合规、管线安全、版本打包与交付预览刷新）

- **发布合规与许可证**：新增根 `LICENSE`（MIT，`Copyright (c) 2026 Elari39`）与 `THIRD_PARTY_NOTICES.md`（按 `go list -deps` / `go list -m all` 核实实际链接的 6 个外部模块及真实解析版本：`mygo v0.11.1` MIT、`purego v0.11.1` Apache-2.0、`go-text/typesetting v0.3.5`、`x/image v0.46.0`、`x/net v0.59.0`、`x/text v0.43.0` BSD-3-Clause，逐字附入各模块 `LICENSE` 原文并说明 `go.mod` 声明版本；附内嵌 Noto Sans SC / Noto Serif SC 子集字体的完整 SIL OFL 1.1 文本与 AI 美术/程序合成音乐音效说明）。同时把此前只有版权头和链接（17 行）的 `assets/fonts/OFL.txt` **补全为标准 SIL OFL 1.1 全文**（保留原 Adobe 版权行）。
- **AI 生图管线安全加固**：`design/art/gen_ui_art.py` 删除硬编码第三方默认端点（改为必须显式 `--endpoint` 或 `NK_IMAGE_API_ENDPOINT`/`DRAWING_API_URL`，缺省退出码 2 且零请求），支持 `DRAWING_API_MODEL` 模型白名单与 HKCU 回退读配置；默认 `--network-retries 0` 零网络重试、禁止 30x 重定向重发 POST、**修复 HTTP 200 后下载/解码失败会当成 502 重发付费 POST 的隐患**、已有原图默认跳过（`--force` 显式重做），错误摘要脱敏不写 key。离线 9 组故障注入测试全部通过，`.py` 内零硬编码生图域名。`process_pixel.py` 补 `--raw-dir`/`--out-dir` 与 `xuanming` 原图回退路径（临时目录输出与入库 `xuanming.png` 逐像素一致，`--help`/`--dry-run` 零写入）。新增 `design/art/requirements.txt` 钉住实测 `pillow==12.2.0`、`fonttools==4.62.1`；`verify_exe_icon.py` 确认只写 `design/art/preview/` 不写 `docs/preview/`。
- **版本注入与发布打包**：`main.go` 新增 `var version = "dev"`，标题右下角显示 `versionDisplayText()` 小字（`1.0.0`→`v1.0.0`、`dev`→`dev`，无点击热区不影响布局）；`scripts/build.ps1` 新增 `-Version`（缺省纯 PowerShell 调 `git describe --tags --always --dirty`，失败回退 `0.1.0-dev`）与 `-Package`（`ldflags` 正确合并 `-X main.version=...`，生成含 exe/`LICENSE`/`THIRD_PARTY_NOTICES.md`/`README.md`/`PLAY.txt`/内部 `SHA256SUMS.txt` 的版本化 zip，**解压到临时目录逐项复算 SHA256 验证**并清理临时目录，同时输出 zip 外挂 `.sha256`）。本地实测 `-Version 1.0.0 -Package` 与默认 `git describe` 路径，独特版本串 `9.8.7-p3verify` 在二进制字节中确认存在，发布 exe 经 Shell 图标 API 验证 7 尺寸图标完整（全程未弹 GUI 窗口）。
- **UI 旧文案修正与正式预览刷新**：标题页修正遗漏的旧文案「提灯破夜，三关斩魇」→「提灯破夜，四关斩魇」、「十四枚灯印」→「二十四枚灯印」。刷新 `docs/preview/` 全部 12 张旧图并新增 6 张亮点图，全部来自 `TestRenderSnapshots` 临时目录输出经 `ViewImage` 目检后的**原样字节复制**（保留文件名映射：`setup_alt.png`←`setup.png`、`battle_boss.png`←`stage3_boss.png`、`battle_caster.png`←`staff_battle.png`、`battle_chakram.png`←新增 `chakram_battle.png`（第 2 关雾桥栈道绯月·月轮专属战斗快照）、`qte_dodge.png`←`battle_qte.png`、`qte_dodge_reduced.png`←`battle_qte_reduced.png`、`upgrade.png`←`upgrade_lv3_reroll.png`，其余 5 张同名直接对应 `title`/`setup_default`/`stage_clear`/`victory`/`defeat`；新增同名亮点图 `stage4_tide_battle.png`、`xuanming_wave2_telegraph.png`、`talents_overlay.png`、`records_hub_achievements.png`、`codex_enemy_detail.png`、`challenge_modal_ascension.png`）。替换原因：旧预览图停留在三关/14 灯印时期，与当前四关/24 灯印/天赋/Hub/图鉴/进阶内容不符。
- **文档与基准**：`README.md`、`docs/ARCHITECTURE.md`、`docs/CONVENTIONS.md`、`design/art/ASSETS.md` 全面同步四关/24 灯印/24 组专精/图鉴/天赋/进阶挑战、快捷键表补齐 `G`/`R`、模块与随机流/延迟队列不变量、迁移链与发布合规说明；README 写入独占机器干净复跑 `-benchmem -count=3` 最新基准（`BattleStep` 2.86–3.37 µs/op、`StepProjectiles` 1.70–2.35 µs/op，均 `0 allocs/op`；软件光栅绘制与音效合成实测区间）与实测 `-race` 时长口径，新增许可证章节。最终门禁（`gofmt`、`go vet`、`go build`、字体 `--check`、全量非短测、`-short -race`、打包哈希验证）全绿；所有批次只本地 commit，未 push。

### Added（批次 4C：Ascension 进阶 A0–A5 与每日/自定义种子挑战，沿用 schema v4 不升版）

- **Ascension A0–A5 表驱动进阶**：`challenge.go` 定义 `ascensionMods` 六行表（A1 敌血 +10%/屑 ×1.15；A2 敌血 +20%、弹速 +8%/屑 ×1.30；A3 敌血 +30%、弹速 +12%、精英额外 +20% 生命强化、闪避窗 -0.02s/屑 ×1.45；A4 敌血 +40%、弹速 +16%、精英强化、闪避窗 -0.03s/屑 ×1.60；A5 敌血 +50%、弹速 +20%、Boss 血 +20%、Boss 预警 ×0.9、闪避窗 -0.03s/屑 ×1.80）。通关当前最高解锁阶解锁下一阶（封顶 A5，`AscensionUnlocked`），各阶独立最佳时间与胜场持久化于 `Meta.AscensionBestTime`/`AscensionWins`（4B 已预置，无需升 schema），`LastAscension` 自动恢复上次所选难度。`qteWindow` 设 `minQteWindow = 0.18` 下限；Boss 各预警经 `bossWindupDuration(base, floor)` 缩放并设硬下限（冲锋 ≥0.70s、扇形 ≥0.40s、环弹 ≥0.45s、螺旋蓄力 ≥0.45s），`enemy.windupDur` 保证预警进度弧与实际计时一致，`qte.go` 未发射弹预测速度同步乘 `enemyShotSpeedMul()`。
- **每日与自定义种子挑战（与进阶互斥，固定 A0 + 1 正 1 负词缀）**：`dailySeedCode(dateStr)` 以 `NK_DAILY_V1|` 前缀 FNV-1a 哈希低 40 位生成 8 位 Crockford Base32 码（不含易混字符）并经 `seedFromCode` 二次哈希作为本局种子；`pickDailyAffixes` 用独立局部 PCG 从 4 正（聚灵/轻身/破甲/厚灯）4 负（雾重/弹疾/灯涩/无援）中各抽 1 个且不扰动世界 RNG。自定义种子支持任意 `A–Z`/`0–9` 字符串规范化后哈希（留空默认 `NIGHT`），重设 `w.seed` 与四路 RNG 流实现**相同种子码 + 相同逐帧输入完全确定性重放**（900 帧位置/HP/能量/敌与弹坐标 `==` 精确相等单测）。每日首胜经 `Meta.DailyFirstWinDate` 原子去重 +6 灯屑；自定义不领每日奖；种子挑战均不刷新普通或进阶最佳时间（`Stats.BestTime` 仅 `runModeNormal` 刷新），只计 `Mastery` 场次/胜场并写入最近对局 `Mode`/`SeedText`。
- **UI 与输入**：整备左栏空带新增入口按钮（`V` 键或点击），打开模态 `challengeOpen`（左列 6 阶解锁状态/最佳/胜场与下限保护说明，右列 3 模式卡实时预览词缀与每日首胜领取状态、种子码编辑框、随机/今日/清空工具按钮与确认返回/立即出发按钮）。种子编辑子焦点 `seedEditing` 支持 `A–Z`/`0–9`/`Backspace` 离散键输入（16 位上限）、`Enter` 提交、`Esc` 仅取消编辑；模态拦截 `A/D/G/B` 等整备快捷键并拦截 `M` 全局静音。开场页对非普通 A0 局显示当前模式/种子码/词缀提醒，胜利页显示首胜灯屑或新解锁进阶提示；顺带修正开场页硬编码「共三关」为动态关数、第 4 关首领目标文案改为玄冥灯主。
- **测试与平衡验证**：在 `TestRenderSnapshots` 新增 5 张目检快照（整备入口、进阶弹窗、种子输入态、每日已领态与每日开场页）；`challenge_test.go` 含 900 帧确定性重放精确相等、QTE/Boss 预警下限、最佳时间隔离、每日首胜跨时区与磁盘持久化去重、模态键鼠契约与 Bot 平衡测试；标准 Bot 在 A1 实测 4/4 通关，A3/A5 帧级 Bot 可通关且耗时由 A0 约 127s 上升至约 133s/153s，16 组正负词缀组合 Bot 全部正常到达终局；全量非短测、`go build`、`go vet`、`-short -race`、字体 `--check`（881 字符 0 缺失）全绿。

### Added（批次 4B：灯录四页签 Hub、最近对局、24 组专精与夜行图鉴，schema v4）

### Fixed（构建与竞态门禁修复）

- **远端 `-race` 门禁抓获的全局变量竞态（测试侧）**：4C 的 `TestDailySeedDeterminismAffixPoolAndFirstWinDedup` 原本直接改写进程级 `time.Local` 做时区测试，与后台音频 goroutine 中 `time.Now()` 读取 `time.Local` 形成数据竞争（本地 `-race` 窗口错开未抓到，CI 调度撞上）。改为纯字符串日期确定性断言与 `localDateStr` 显式日期覆盖钩子测试，绝不修改全局 `time.Local`；本地与音乐引擎测试并发 `-race -count=10` 及全量 `-short -race` 复验全绿。
- **非测试构建断裂修复**：`enemyByID` 此前定义在 `combat_test.go`，但 3B-1 的生产代码 `enemies_b3.go`（`addEliteEnemy`）已调用它，导致自 3B-1 起 `go build` 失败而 `go test` 因同包合并编译测试文件一直通过。本次把 `enemyByID` 移入生产文件 `enemies.go`，恢复 `go build` 可用，并将 `go build` 纳入后续每批门禁。

- **Schema v4 与无损迁移链**：`profileVersion = 4`，`profileMeta` 增加 `RecentRuns`、`Mastery [24]masteryEntry`、`EnemyCodexMask` 以及**一次性预置给后续 4C 批次的** `DailyFirstWinDate`、`AscensionUnlocked`、`AscensionBestTime [6]float64`、`AscensionWins [6]int`、`LastAscension`（因此 4C 不再需要升 schema）。新增 `records_meta.go` 集中实现 `validRecordsMeta`（边界/NaN/Inf 全量校验）、`cloneRecordsMeta`、`recordsMetaEqual` 与 `migrateProfileV3ToV4`，并入 `migrateProfileToCurrent` 循环迁移链 `v1→v2→v3→v4`；`meta_test.go` 版本断言改为引用 `profileVersion` 与未来版本动态 `profileVersion + 1`。
- **最近对局（最多 20 局，一轮一条）**：`nightGame` 在 `stateDefeat` 边沿累加本轮 `runDefeats`（`world` 侧 `kills`/`runQtes`/`runTime` 仅在新局 `resetRun` 清零，跨尝试累计），在胜利或放弃时通过 `runHistoryRecorded` 守卫**只写一条** `runRecord`（包含本轮真实失败次数 `Defeats`、击杀、QTE、成功关用时和 `ClearSeconds` 与战斗总用时 `TotalSeconds`、模式与种子标签）。`runSegment` 同步新增 `EnemyMask` 字段，遭遇妖物掩码随片段增量幂等 OR 入 `Meta.EnemyCodexMask`（游标 `segCommittedEnemyMask`），失败/重试/放弃均不重复也不丢失。
- **24 组灯器专精**：`Mastery` 按 `hero*6+weapon` 索引终身统计 `Runs/Wins`，仅胜利时更新最佳时间：普通模式 `runModeNormal` 只更新 `BestClearSeconds`，进阶模式 `runModeAscension` 只更新 `BestAscensionClear`/`BestAscensionLevel`（普通最佳不被进阶或挑战污染，更慢的高阶进阶也不覆盖更快纪录），每日/自定义种子挑战只计场次与胜场。非法 `runRecord`（英雄/武器越界、NaN 时间、非有限秒数）直接拒绝且零写盘。
- **灯录四页签 Hub UI 与夜行图鉴**：`ui_records.go` 重写为 Hub 外壳（`1–4` 直选页签、`Q/E` 循环、`←/→` 翻页），拆出 `ui_records_hub.go`（成就/最近对局/灯器专精三页与选择分页状态机）与 `ui_codex.go`（妖物 12 种/灯器 6 件/灯印 24 枚三分类）。图鉴妖物未遭遇时显示暗色剪影与解锁提示，遭遇后展示完整数值、应对文案与精英/首领备注；灯印详情展示 Lv.1–3 三级预览，提取共享 `formatUpgradeDelta` 使图鉴预览与实战选印卡同源逐字相等。点击页签/分类/列表行/翻页按钮通过 `recordsInteractiveTarget` 分发而不关闭 Hub，保留 `Esc`/`L`/`Enter`/`Space` 与非交互空白点击返回来源（标题或暂停）契约。新增 `records_hub_test.go` 5 组测试与 5 张目检快照，全量非短测、`go vet`、`-short -race` 与字体 `--check`（862 字符 0 缺失）全绿。

### Added（批次 4A：封顶天赋、灯屑经济、成就持久化点亮与预设）

- **Schema v3 与迁移链**：`profileVersion = 3`，新增 `profile.Meta`（灯屑、5 天赋等级数组、持久化点亮成就 ID 列表、灯焰外观解锁/选用、4 槽预设与填充标记、`UnlockAll` 开关）及 `Stats.EliteKills`/`Stats.MaxTalentLevel`（保持 `Stats` 可 `==` 比较）；`cloneProfile` 深拷 `LitAchievements` 与各预设 `Skills`，`profilesEqual` 比较 `Meta` 全字段，`validProfileMeta` 全量校验边界。`migrateProfileV1ToV2` 版本号修正为显式写 `2`，`loadProfile` 改为 `migrateProfileToCurrent` 循环链 `v1→v2→v3` 与 `v2→v3`（迁移回填已点亮成就、不回补历史灯屑、写回一次 v3）；未来更高版本文件继续 `writeProtected` 绝不覆盖原盘字节。
- **封顶天赋（硬上限 ≤12%）**：5 项各 Lv2（锋魂伤害 +3%、疾风间隔 -2%、灵会暴击 +2%、踏月移速 +2%、灯命生命 +3%），满级百分比总和 `12%` 单测硬锁。`metaBonuses` 全零值即中性并纳入 `statsCacheKey`；`computeStatsWithMeta` 统一驱动 `stats()` 与 `upgradePreview`。快照在 `resetRun` 从 `nextMetaBonuses` 赋值一次（测试抓出并修复了误放 `clearBattlefield` 会让 `RetryStage` 覆盖快照的隐患），因此局中改天赋与手动 R 重试都不影响当前局，只有新局采用最新天赋。
- **灯屑经济（全满约 10–14 局）**：5 天赋满级共 150 灯屑（Lv1 10、Lv2 20）。收入：每关本局首次过关 +2（`stageShardsMask` 按局去重防 R 重打刷币）、胜利 +4（`recordRunEnd` 内原子入账）、精英每杀 +1（`stageEliteKills` + `segCommittedElite` 走尝试片段增量账本，绝不因失败/放弃/重试重复入账）、成就首次点亮 +2（`LitAchievements` 去重）。典型 60% 胜率模型约 11.5 局全满（测试锁定 10–14 区间）。
- **成就持久化点亮**：新增「百魇猎手」「灯芯圆满」两枚徽章（追加在末尾，旧 7 枚 ID 与顺序不变，共 9 枚自动启用 8/页分页）；`syncLitAchievements` 作为 `mutate`/`mutateIf` 的幂等收尾统一合并 `Lit ∪ Current(stats)`，**点亮后永不灭灯、首亮提示与奖励只发一次**，灯录页读取持久化点亮状态。
- **外观、预设与永久解锁**：3 种纯外观灯焰光晕配色（暖金默认原色不变、青玉/绯霞各 15 灯屑解锁，`lanternGlowPalette` 只改 `drawKeeper` 暖光），4 槽配装预设保存/载入（单锁 `mutateIf` 保证失败零磁盘写），现有 4 英雄/6 武器/24 灯印 `legacyAlwaysUnlocked` 恒开放，另附持久化「全部内容立即开放」开关。新模态覆层 `talentsOpen`（整备 `B` 或顶部「天赋·预设」按钮进入，`1–5` 快捷升级，`Esc` 关闭，加入 `sameSurface` 与模态优先级，屏蔽 `A/D/Enter` 泄漏到整备）。新增 `talents_overlay` 快照并已目检，全量测试、`-short -race`、字体 `--check`（0 缺失）全绿。

### Added（批次 3B-2：第 4 关永夜灯冢、灯潮明晦与玄冥灯主）

- **主线扩为 4 关与场地椭圆参数化**：`stageDef` 增加 `rx/ry`（前 3 关仍 `540×275` 几何逐像素不变，第 4 关 `500×250`）与 `lampTide` 标记；保留包级 `clampArena`/`insideArena`/`arenaSpawn`/`arenaRayDistance` 默认椭圆签名兼容纯函数测试，新增 `w.arenaRadii()`/`clampArenaP`/`arenaSpawnP`/`insideArenaP`/`arenaRayDist` 并让战斗与渲染全部走当前关场地尺寸。`stageScalingTable` 显式加第 4 行 `{145,130}`，并**修复超表外推基准写死 `{130,120}` 的隐患**（改为以表最后一行动态递增 `+15/+10`，保证未来第 5 关不会从 145 跌回不增）。「疾风守夜」阈值调整为 **8 分钟**（`swiftVictorySeconds = 8*60`），「初灯长明」Desc 与胜利页文案更新为四关主线。
- **环境「灯潮明晦」**（`stage4_tide.go`）：闭合平滑轨迹巡游暖金灯域（半径 145、周期 26s，暂停与顿帧冻结），灯域内主武伤害 +15%（在 `rollPrimaryDamage` 乘区计算不进 `statsCacheKey`）并以 `gainEnergy` 涓流回能，站外零惩罚；地面光圈绘制明确标注「暖灯域 · 回能增伤」。
- **新 Boss「玄冥灯主」**（`kindXuanming`=11 尾追加，`bossVariantXuanming=1`，AI 在独立 `boss_xuanming.go`，吞光魇 `stepBoss` 保持逐字节不变）：`0.95s` 锁定冲杀+落点余烬、锁定扇形、法阵召唤（上限 `bossAddCap`）、二阶段 `actSpiralWindup`（0.62s 锁定角度金色预警）**错角 18° 双波螺旋环弹**——第一波发射后第二波射线以紫粉横杠+向心收缩环预警 **0.45s 后才发射**，`spiralSecondTimer` 全程独立推进且在 `actPhaseShift` 期间清零不发弹。`qte.go` Boss 预测条件从 `bossVariant == bossVariantGloommaw` 泛化为 `spec.isBoss` 并为第 1、2 波螺旋各写精确速度/半径预测；HUD 血条与阶段标签（「二阶段 · 玄冥怒潮」）、`bgmBoss` 战鼓（`isBoss` 泛化已具备）全部自动生效。
- **AI 美术**：生成 `xuanming.png`（1024 透明 → 384×384 RGBA 预乘 LANCZOS，人形冥官金紫造型无青色混淆）与 `bg_stage4.png`（首选 `1536x1024` 一次 200 成功，原图 1448×1086 → 16:9 裁 `(0,179)-(1448,993)` → 1536×864 RGB），先出联络表目检再入 `assets/px/`；凭证扫描零泄漏。
- **测试与快照**：更新 4 关全流程/结算/生涯测试（第 4 关通关需第 3 关后再选印一次），Bot 三种策略在 4 关全部 **12/12 胜率、`stageFails=[0 0 0 0]`**，全量测试、`-short -race`、字体 `--check`（0 缺失）全绿；新增 `stage4_tide_battle`、`xuanming_wave1_telegraph`、`xuanming_wave2_telegraph` 快照并目检。

### Added（批次 3B-1：新妖物、矢量精英与 AI 立绘管线）

- **鸣铃祭司与阴烛傀**：`enemyKind` 在 `kindPaperlet` 后尾追加 `kindBellPriest`(9)、`kindCandlePuppet`(10)，`enemyAction` 尾追加 `actBellChant`、`actIgnite`（旧枚举值不变），数值与打断/可精英属性全部登记在 `specs.go`（补齐全部 11 种 `desc` 图鉴说明），AI 在 `enemies_b3.go`。第 3 关前两阵加入新妖编队（第 1、2 关波次保持不动以维持前期曲线）。
  - 祭司：0.95s 咏唱预警画古铜金范围圈与连线，`completeBellChant` 给周围 240 非 Boss 队友上 4.5s、25% 减伤铃膜（自身与 Boss 不吃）并发 3 枚慢弹；重击打断取消咏唱（1.6s 冷却）；`破影` 的 `bypassGuard` 可穿铃膜。
  - 阴烛傀：复用 `hazard` 系统生成 `sourceID = e.id + 1` 的真实引爆危险区（半径 105、引信 0.85s），`drawB3Overlays` 直接从 `w.hazards` 绘制真实爆炸半径圈——因此即使阴烛傀引燃中被杀移除出敌列表，0.28s 短殉爆预警圈依然完整显示到爆炸为止，QTE `qteThreatTime` 自动按 `h.fuse` 精确预测；重击打断通过 `cancelHazardsFromEnemy` 清掉关联危险区；引燃期间 `enemyTouch` 不造成伤害，引燃结束时给 0.6s `touchCD` 防止爆炸与碰撞同帧叠加。
  - **关键 bug 预防（测试抓获并锁定）**：敌人 `id` 从 0 开始，危险区关联 ID 采用 `enemyID + 1` 存储（`0` 恒为无关联哨兵），避免 `id == 0` 的阴烛傀被打断后清不掉炸弹；有 `enemyID == 0` 强制回归测试。同时把 3A 余凝末尾对 `e.id` 的读取改为 `killEnemyWithOptions` 顶部的局部快照（纸傀分裂 append `w.enemies` 后的指针安全加固）。
- **矢量精英与掉落**：迅捷/巨力/辉灯 3 种精英通过 `waveElites` 表经 `w.pending` 法阵额外出生（不改 `w.spawnQueue`），属性在 `addEliteEnemy` 内对当前切片指针烘焙；所有精英死亡掉「灯露」（磁吸回血 12，满血转化 +3 灯能，池上限 12），辉灯额外掉重骰符（单局上限 `maxRerollDropsPerRun = 2`，接入 3A 的 `rerollTokens` 跨关保留并在免费重骰用尽后消费）。金边外环 + 头顶「迅/巨/辉」汉字徽记保证色觉友好。
- **AI 立绘与管线安全**：新增 `design/art/gen_content_art.py`（环境变量/Windows User 注册表读 `DRAWING_API_URL/KEY/MODEL`，自动把 `/v1` 根路径规范化为 `/v1/images/generations`、禁止 `urllib` 自动跟随重定向重发 POST 体；**超时/断连/5xx/429 零自动重试**、默认跳过已有原图防重扣、回执只记 `endpoint_host` 与请求参数）。`process_pixel.py` 加 `main` guard、`--only` 定点参数、预乘 `RGBa` LANCZOS（预乘消除半透明边缘黑/白边）。两张新立绘一次生成成功（1254×1254 RGBA `alpha_min=0`），目检深色/浅灰底无杂边、主色避开 QTE 青、缩略图剪影清晰，输出 256×256 RGBA 至 `assets/px/bellpriest.png`、`candlepuppet.png`；凭证字节扫描确认 0 泄漏。新增 `battle_b3_newfoes` 快照并目检；全量测试、`-short -race`、字体 `--check`（0 缺失）全绿，Bot 12/12 通关。

### Added（批次 3A：局内构筑流派深化）

- **Lv.3 显式分级曲线**：`maxUpgradeLevel` 2→3，`computeStatsFor` 用 `[4]float64` 显式曲线表替代 `math.Pow`（如锋刃 1/1.25/1.45/1.62、疾式 1/0.85/0.74/0.65），`upgradePreview` 继续由同一纯函数派生前后差值。「灯印满盈」成就阈值与 `maxUpgradeLevel` 解耦固定为 `runeMasterLevel = 2`（文案仍为「升至 2 级」，持久化 `MaxedRune` 只增不减）。
- **10 枚机制灯印（ID 14..23 尾追加，旧 ID 0..13 永不变）**：残灯（QTE 残影 1.2s 延时爆破）、余凝（迟滞敌死亡扩散减速）、回汐（QTE 减闪步 CD 回能）、剑澜（近战斩弹每次挥斩最多一道剑气，清弹不返能）、震锋（累计斩弹触发震波）、续焰（绝技按 `ultCastSeq` 单怪一次 + 单施放名义预算 8/12/16 回能）、温灯（绝技留 4s 灼灯领域，0.5s 一跳，最多 3 个）、破影（主武高血增伤 + 暴击 `bypassGuard` 破正面格挡但绝不破 Boss `actPhaseShift` 护灯免伤）、溅星（主武暴击从目标外围散微星火，绝不二次触发）、惊霆（QTE 叠蓄锐上限随等级，下次主武消耗必暴加伤）。
- **4 英雄专属机制被动（动态状态存 `world.mech` 不进 `statsCacheKey`）**：星璃按 `gainEnergy` **实际净入槽能量**累计 40 发射追踪星芒（满槽溢出不计）；绯月闪步后 2.2s 内下次主武 ×1.6 必暴；白露每关每次尝试一次致命伤月护（保 1 HP + 1.2s 无敌 + 清 260 敌弹不返能，弹体来源在 `stepProjectiles` 内只标 `dead` 不缩 slice、接触/陷阱来源在 `Step` 安全点 compact）；青栀主武暴击叠最多 3 层锐意（每层 +8% 主武伤害，3s 未暴击清空）。
- **指针安全与 `noProc` 防递归护栏**：所有机制弹统一写入定长 `mech.pendingShots [16]` 延迟队列，在 `Step` 中 `stepProjectiles` 完成压缩之后、且不在其内部提前 return 分支处冲刷；`killEnemyWithOptions` 在 `noProc` 击杀时跳过击杀回能与回春回血（保留击杀数与波次推进），`noProc` 击杀也不触发余凝扩散。
- **选印权重倾斜、主标签保底与重骰**：`draft.go` 按开局四印主标签（`draftFocus`，平票取低位）与持有等级计算权重，`draftRng` 加权不放回抽 3 且保证至少 1 张主标签未满级灯印；每次选印送 1 次免费重骰（`R` 键或右上按钮），先扣免费再扣 `rerollTokens`（为后续精英掉落预留），8 次内避开旧三张集合且保留 `draftCtx`。
- **UI 与视觉**：选印页 3 格等级条与重骰按钮（独立坐标预算，不与回血胶囊/卡片重叠）；灯印总览改 15 枚/页分页（`runeGridPage`，`←/→`、`A/D` 与翻页按钮翻页，`t.index` 传全局 kind 点选跨页灯印仍正确互换）；`runeChipGrid`/绘制统一走 `chipFlowMetrics` + `fitChipFlowMetrics` 紧凑降档，使 24 枚 Lv.3 徽章在过关/失败/胜利三个原带区内自适应紧凑排布不溢出（14 枚及以下保持原默认尺寸）；24 枚矢量线稿图标与专属配色补齐；战场渲染温灯灼烧圈（含寿命弧）、残灯倒计时环与头顶「蓄锐/锐意/刃醒」及白露月护就绪弧。新增 3A 专项测试与 3 张目检快照，全量测试与 `-short -race` 全绿，字体 `--check` 0 缺失。

### Fixed

- **灯录与存档可靠性**：修复失败重试后累计击杀/时长与已完成关 QTE 重复入账的问题，改为按「尝试片段」增量只记一次；「百折不回」只在真正经历失败（`stateDefeat`）后通关时达成，暂停手动 `R` 重开不再计入；`BestTime` 改为成功关卡 `stageSummary.time` 之和（不含失败重打、暂停与顿帧）。
- **存档防丢档与重试**：修复写盘失败后同值不再重试、`mutate` 锁外提交可能丢更新、非 `ENOENT` 读取失败/隔离失败/未来版本存档会被首帧配装同步覆盖原文件的问题；损坏隔离改为唯一时间戳 `.corrupt-*` 备份且不删除旧备份；新增 `dirty` 定时重试（2s）、非阻塞存档异常提示、`nightkeeper.log` 启动日志；静置 `syncProfile` 零分配且不在首帧强写 `HasLoadout`。
- **战斗规则与文案一致**：修复 `qteFlash` 从不衰减导致整关残留泛青与速度线；绝技弹清弹不再绕过 `gainEnergy=false` 返还能量；贯日箭增加 `cutBudget`（可连续清最多 8 颗敌弹而非撞第 1 颗自灭）且不返能；风铃弓兑现「轻追踪箭矢」（解除追踪限 `projOrb` 限制、520 索敌/转向速率 2.2）；逐星弩文案明确额外穿透 2 名（共至多命中 3 名）；石甲兽追击纳入迟滞减速；灯魇拆分独立 `touchCD` 并在蓄力开始锁定 `targetPos`（预警圈与实际 95 半径落雷位置一致）；Boss 的 `stun` 衰减移到 Boss 分流前；Boss 转阶段免伤增加有限频次的护盾火花与「护灯免伤」反馈且不返能。
- **操作手感与输入公平**：增加 0.12s 固定步输入缓冲，顿帧期间按下的闪步/绝技与冷却末尾提前按键不再丢失；缓冲过期未触发给 HUD 红色边框/文案提示与轻音效；黑边鼠标点击不再攻击、切换瞄准或误耗满能绝技；J 键自动瞄准按武器分级（近战 190、弓/弩 640、星火杖 580、月轮 520）；攻击时移动不再覆盖攻击朝向（支持边退边打）。
- **Boss/妖物预警与可访问性**：Boss 扇形改为 `actFanWindup`（0.48s 锁定方向，绘制扇形与 5/7 弹道预警），二阶段环弹改为 `actRingWindup`（0.55s 固定 `ringOffset` 绘制 10 条径向预警，替代瞬发），两者在发射后可于窗口内命中时均纳入 QTE 判定；夜枭/盾卫休息结束后补充攻击冷却（1.0s/1.1s）；冲锋跑道预警按椭圆边界截断。减弱闪烁下角色不再 24Hz 闪灭、出生法阵脉动/旋转静止（普通模式出生法阵改用 `stageTime` 在暂停时同步冻结）。敌弹核心补画到粒子层之上；飘字按「玩家受伤 > 暴击/击杀 > 普通」优先级淘汰且在 Boss 存活时避开血条；回春回血聚合为 `+N` 提示。暂停悬停同步 `pauseFocus`；保留选印进入默认不预选防误触，并在无焦点按确认时给出提示。
- **文档纠偏**：修正 README 与架构文档中第一关妖物列表、灯魇妖火弹/自身脚下预警、纸傀抛弹摇摆、盾卫击退、Boss 地面妖火、默认开局灯印、暂停可开灯录、持久化历史战绩等与实际实现不符的描述（此前 0.2.0 记录中的「暂停打开灯录、历史战绩列表」实际未实现，本次同步更正）。

- **批次 2C-2a 音频体验与合成提速**：新增跨帧有界声部池（固定数组 `active [24]`，`sfx_voices.go`）：除单批次限流外增加同类音效跨帧并发上限（普通命中最多同时 4 个）与总声部上限 24、严格优先级抢占（蓄力/受伤/QTE/绝技高于普通命中，低优先级不会挤掉高优先级）；按 `M` 静音还会立即 `Stop()` 正在响的长音效（如胜利 2.3s 旋律）。新增带位置左右声像（`SetPan`）的**敌方预警音**：`evWarnCharge`（石甲兽/夜枭冲锋预警与 Boss 扇形/环弹预警开始的上升提示音，带 ≥0.16s 提示节流）与 `evWarnBlast`（灯魇落雷符文爆炸低频音），枚举插入在 `evMenu` 哨兵之前使所有 `[evMenu+1]` 数组自动覆盖；声部上限与播放峰值下调共同防削波。BGM 切站改为**有界交叉淡化**（固定 `[8]` 淡出槽按固定步衰减至停止，新曲同步淡入，不堆积不泄漏；淡入中静音仍即时生效）；`musicCueFor` 在过关、胜利、失败时**保持当前战斗/Boss 配乐压低底床并关掉战鼓**（增益 0.50 / 0.24 / 0.22），不再硬切回标题曲与结算旋律抢听，回标题/整备才切回标题曲。`midiHz` 预计算查表、`melody` 预计算频率与起始时间并把旋律闭包外提采样循环，`newSounds()` 全 23 音效合成实测降到约 **0.23s / 约 200–310 次分配**（新增 `BenchmarkNewSoundsSynth`；非短测真实 PCM 指标原样通过）。

### Added（新手引导与配装易用性）

- **批次 2C-2b 非阻塞新手引导与灯印总览**：`profileSettings` 增加可向后兼容的 `tutorialDone` 布尔字段（v2 旧档缺失按 `false` 读取，不触发版本隔离，单测覆盖）。首次开局在战斗右上安全空位（避开 Boss 血条、顶部三栏）显示 4 步微引导卡（`tutorial.go`）：移动 → 主武首杀 → 闪步/斩弹 → 完美闪避，只在非暂停战斗模拟步推进，满足真实条件或每步固定超时（6–10s）自动前进，绝不冻结或阻断战斗；点「跳过」、进入第 2 关、完成闪避或完成全流程都会持久化 `TutorialDone=true` 并立即随设置落盘，重开不再出现。新增整备「灯印总览」模态网格（`ui_rune_grid.go`，整备 `G` 键或右栏「总览」按钮打开，5×3 展示全部 14 枚灯印图标/短效果/所在槽标记），点击卡片填入当前槽、重复灯印自动与原槽交换位置以保持四槽互不重复并自动跳到下一槽，支持 `1–4` 切目标槽、`Esc/G/Enter` 或「完成」关闭。新增单测与 `tutorial_card` / `setup_rune_grid` 快照（已目检，字体子集检查 0 缺失）。

### Added

- **批次 2C-1 设置中心与存档 v2 迁移**：存档 schema 升级为 `version: 2`（新增主/音乐/音效音量、震屏强度、`ReducedMotion`、`HighContrast`、`Colorblind`、`LargeText`、`Fullscreen`、`WindowW/H` 及 `[7]int` 自定义主键码；保持 `profileSettings` 可比较且 `profile.go` 不 import Mygo），提供显式 `migrateProfileV1ToV2`（保留旧静音/减闪/配装/统计，`ReducedMotion` 继承旧减闪体验，迁移即原子写回 v2），`validProfileSettings` 校验 NaN/Inf/越界与键码范围并允许音量/震屏为 0。新增模态设置面板（标题/暂停按 `O` 或点「设置」按钮进入，`Esc`/`O`/`Enter` 返回原页面；暂停进入关闭后仍保持暂停）：双栏 10 项设置 + 7 枚键位改绑胶囊（点击捕获、冲突自动互换、保留键 `Esc/P/Enter/M/F/O/L/F11` 拒绝并提示、捕获时按 `Esc` 仅取消改键），「恢复默认」按钮。战斗输入 `readBattleInput` 改用 `bindKey(action)` 读取主键（鼠标副键、方向键副键与 `Esc/P` 保持固定），标题键位条与战斗 HUD 图例动态显示当前绑定键。接入 `musicEngine.setVolumeScale` 与 `sounds.setVolumeScale` 实时音量缩放；`main.go` 用保存的 `WindowW/H`/`Fullscreen` 建窗并通过 `onToggleFullscreen`/`queryFullscreen` 支持 `F11` 与设置开关切换全屏（仅 `syncProfile` 内同步查询，无跨线程 UI 字段写入竞态，已通过本地 `-short -race`）。非全屏窗口内容尺寸在稳定后每秒最多落盘一次且不回写窗口避免抖动。拆分 `uiMotion.motionReduced`（关入场滑移）与减闪；盾卫预警光环与血条改暖琥珀色避免与 QTE 青撞色，高对比/色觉辅助提供额外预警外圈与危险区十字形状提示；大号小字放大 HUD 图例；字体回退按 `runtime.GOOS` 区分 Windows/macOS/Linux；新增 `settings_overlay` / `settings_rebind_capture` 快照并已目检。

### Changed

- **性能批次（等价排版/绘制去分配，附等价预言机证明）**：`wrapCJK` 改为单次 `[]rune` 缓冲（按索引切段落不再 `strings.Split`）+ 前缀二分搜索配局部单调保护，`fitText` 单行路径二分搜索（含 `\n` 非单调边缘输入回退原线性逻辑）——同机 `BenchmarkWrapCJK`（每帧 16 段中英文混排）耗时从 **1.09–1.27ms/帧降到 0.24–0.31ms/帧（约 4 倍）**，内存 **320.6KB → 30.6KB/帧（-90.5%）**，分配 **8,433 → 589 次/帧（-93%）**；测试文件内保留原线性实现作参考预言机，在约 3,500 组中英文/标点/空格/多宽度多字号样本上断言逐行 0 差异。`strokeCircle` 使用预计算 72 等分 `cos/sin` 表（同一角度表达式，点位与原公式 `math.Cos/Sin` 逐位 bit-identical，有专项断言），不再每圈算 146 次三角函数。`drawActors` 改为复用 `g.actorBuf` 切片 + 稳定插入排序（无 `make`、无闭包，顺序与 `sort.SliceStable` 在含并列 `footY` 随机序列上完全一致）。选印卡每帧 `upgradePreview` 从重复调用 2 次改为算 1 次复用；`drawRuneChipFlowInBand` 的 `runeChipGrid` 文字测宽从每帧测两遍改为测一遍传入绘制辅助函数。

- **批次 2B-3 UI 统一分发与容器**：新增 `game_dispatch.go` 的 `dispatchTarget(uiTarget)` 统一执行全部按钮点击并带当前状态守卫，移除 `Update` 中胜利/失败/选印手写的 `Rect.contains` 双轨判断；`effectiveClickTarget` 集中表达各界面画布内空白点击的既有快捷继续规则（行为与原有测试契约完全一致，跨屏幽灵按压同步检查 `recordsOpen`）。灯录支持在暂停菜单按 `L` 打开（暂停页脚新增 `L 灯录` 提示），用 `recordsReturnToPause` 在关闭后正确回到原暂停界面且全程冻结世界；新增 `recordsPage` 成就分页（每页 8 枚 2×4，翻页按钮 `targetRecordsPrevPage/NextPage` 支持鼠标翻页不关闭、`←`/`→` 键盘翻页，超过 8 枚时自动显示）。整备灯器卡槽改为按页 6 卡定位（当前 6 件坐标与旧版完全一致），超过 6 件时自动启用顶部页码翻页按钮（`setupWeaponPage`），键盘 `Q/E` 自动跟随到选中武器所在页。新增 `game_dispatch_test.go` 覆盖暂停灯录返回/冻结/绘制、跨屏防串页与分页边界/矩形零重叠。

- **批次 2B-2 派生预览、随机流隔离与泛化**：`upgradePreview` 从 `render.go` 手写 `math.Pow` 迁到纯逻辑 `preview.go`，改为调用与实战完全同源的 `computeStatsFor` 前后差值计算（修正 `upSlow` 未按真实上限/等级公式显示、`upQte` 预览口径不一致及忽略英雄被动的偏差）；`world` 随机流拆为玩法 `rng`、选印专用 `draftRng`、纯视觉粒子 `fxRng` 与伤害暴击 `combatRng`，新开局 `resetRNGStreams` 统一按种子重置——粒子满员提前返回或粒子参数改动不再改变选印结果或 Boss 召唤/环弹序列；`ChooseUpgrade` 引入 `draftContext`（`draftAdvanceStage` / `draftResumeBattle`），解耦硬编码跳关；`stageDefs` 与 `artSet.bg` 改动态切片（`bgForStage` 安全回退），`stageScaling` 超表时继续递增（不再跌回 100%），`ordinal`/`waveLabel` 支持第 4 阵及以上中文序数。新增 `preview_test.go` 覆盖 RNG 隔离、派生预览与 `draftResumeBattle`。

- **批次 2B-1 配置表收敛**：新增 `specs.go` 纯逻辑 `enemySpec` 注册表（9 种敌人键名索引：基础生命/碰撞/射击伤害、半径/速度/冲锋、初始冷却、贴图尺寸、击杀粒子色、血条色调、出生圈半径、`isBoss`/`bossVariant`、`chargeThreat`、驻留、`lightKnock`、护盾与 `interruptMode`/`interruptRest`、分裂参数），收编 `addEnemy`、`enemyHoldsGround`、`separateEnemies`、打断、击退、击杀色与分裂、出生尺寸、血条/头顶数字/Boss 血条、QTE 列表和 Boss 命名；`enemyBitmap` 改为按种懒绑定缓存（`artSet.bitmapForKind`）；`weaponDef` 收编 `interval`/`windup`/`autoAim`/`moveFactor`/`ultName` 单表；`musicCueFor` 按 `waveDef.boss` 判定 Boss 音乐站（不再写死最后一关最后一波）。新增 `specs_test.go` 全量基线等价测试（曾抓获 `scaleDmg(0)` 变 1 的零值放大陷阱，已修为仅对正值缩放）。

- **批次 2A 工程门禁与基准**：`-short` 真正跳过软件快照与真实 BGM PCM 合成（`mustArt` 加 `sync.Once` 缓存，`-short` 在本机从约 17–28s 降到约 7s）；`TestFightBotBalance` 增加终态与胜率/时长断言，新增全六武器通关自动试玩（各 8 种子实测全通关）；音乐引擎支持注入 builder，修复 Boss 曲未就绪时提前 return 导致静音/压低失效、静音时仍合成 Boss 曲的问题并去重每帧 `SetVolume`；校准战斗/弹体/绘制基准并记录真实热步指标；增加繁忙碰撞零分配测试与预格式化伤害数字查表；新增 `build_fonts.py --check` 与本地 `.github/workflows/ci.yml`（未推送）。

- **仓库结构整理**：美术源文件与处理脚本迁至 `design/art/`，原始图与回执各自归类，早期素材进入 `design/art/legacy/`，界面预览与试听音频迁至 `docs/preview/`；根目录只保留 Go 源码、`go.mod`/`go.sum`、README 与图标资源 `.syso`。
- **工程脚本**：`build.ps1` 迁至 `scripts/build.ps1` 并支持 `-Output`；新增 `scripts/check.ps1` 统一 gofmt、go vet 与 go test（`-Short` / `-Race`）；图标资源脚本迁至 `scripts/windows/nightkeeper.rc` 并改用相对路径。
- **素材脚本去硬编码**：Python 素材脚本统一基于脚本位置解析路径；`build_icon.py` 通过 `PATH` 或 `WINDRES` 环境变量查找 windres，不再写死本机工具链路径。
- **工程规范**：新增 `.gitignore`、`.gitattributes`、`.editorconfig`、`doc.go`、`docs/ARCHITECTURE.md`、`docs/CONVENTIONS.md` 与 `CHANGELOG.md`；更新 README 的目录结构与构建/测试说明。

## [0.2.0] - 2026-12-28

### Fixed

- 修复开局四印（刃意、锋锐、要害、疾奏）不生效的问题：`StartRun` 不再清零初始灯印，重试保留已选灯印；相关流程、存档与界面测试同步修正。
- 修复灯录与标题页若干交互细节（选印索引、提示条计数等），补充对应回归测试。

### Added

- 本地存档与设置持久化：静音与减弱闪烁、配装记忆、守夜/胜利/失败/放弃/重试战绩统计与最佳纪录（注：当时未实现历史对局列表）。
- 「灯录」页面：标题页可通过 `L` / 点击「灯录」打开（注：当时未实现暂停界面打开），展示统计磁贴与七枚成就及进度；新增成就解锁提示条。
- 素材处理脚本参数化，支持按输出路径与指定范围重建。

### Changed

- `stats()` 结果按帧缓存并在配装/灯印变化时失效，战斗函数接收已计算的属性，减少重复计算。
- 弹体、命中集合与特效缓冲复用，稳态投射物步进实现零分配；新增对应分配断言与基准测试。
- Boss 配乐与战鼓层改为按需惰性合成，缩短启动时间并降低常驻内存（约少占 22 MB PCM）。

## [0.1.0]

### Added

- 初始版本：4 位英雄、6 件灯器、14 枚灯印、三关与 Boss、纸傀分裂、完美闪避迟滞、灯录基础界面，程序合成音效与配乐，内嵌美术与字体，Windows 单文件构建。
