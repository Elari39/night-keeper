# 《夜行灯守》美术资产说明

第五关可使用 `python design/art/process_tide_gate.py` 离线重建。脚本读取第四关石台和标题城堡，在地面加入潮光、倒影和断续刻度，仅写入 `assets/px/bg_stage5.png`。

## 暗夜哥特版

> **批次 C 更新**：四位可玩角色（星璃、绯月、白露、青栀）已全面切换为**平滑赛璐璐精灵**（256 战斗精灵不再做 64 色量化、二值 alpha 或最近邻放大）。角色立绘、胸像与六把武器的统一离线管线为 `py -3 design/art/process_pixel.py --batch-c --write-assets`（详见文末「第八轮」章节）。旧命令 `process_pixel.py --only hero_xingli` 已停用（防覆盖平滑立绘）。

星璃早期像素版透明原画保留在 `pixel_raw/hero_xingli.png` 作档案；现行 640×640 平滑立绘母版在 `smooth_raw/hero_xingli.png`，提示词在 `smooth_prompts/hero_xingli.txt`。标题页固定使用星璃 `assets/ui/ui_xingli.png` 作看板娘；整备与战斗立绘用 640 立绘、256 同源平滑精灵，HUD 与切换卡用 192 胸像 `avatar_<slug>.png`。

标题和破晓横幅使用 `ui_raw/` 下的原画，对应提示词与回执在 `ui_prompts/` 和 `receipts/`。标题图按垂直锚点 0.23 裁为 1536×864，横幅按 0.47 裁为 1200×240，底部 44 像素融入面板色 #1C1522。

在仓库根目录执行以下命令即可离线重新处理 UI 图与平滑角色/武器资产（建议用带 Pillow 的 `py -3`）：

```powershell
py -3 design/art/process_ui.py --only ui_bg_title,ui_banner_dawn
py -3 design/art/process_pixel.py --batch-c --write-assets
```

下文记录历次制作过程。旧版的星璃、标题和破晓图可从 Git 历史恢复。

## 生产概况

- 工作目录：仓库根目录（除特别注明外，本文路径均相对仓库根目录）。本文记录**第一轮**基础美术（三张底图与四个旧立绘）；第二轮新增的四位守夜少女与四类妖物见文末「第二轮」章节。当前游戏运行时 `assets/px/` 中现有 20 个 PNG 文件（含批次 3B-1 新增的鸣铃祭司、阴烛傀，批次 3B-2 新增的玄冥灯主立绘与第 4 关底图，以及批次 8 复用风格的第 5 关底图）；`design/art/legacy/` 保留为第一轮来源档案，不再进入构建产物。
- 生成工具：`img-gen` Skill（`scripts/img_gen.py`），全部 8 张成图使用默认 `generate` 路由 `l0veyou / gpt-image-2-6-full`；未使用任何 `edit` 请求；未读取或输出 `config.json` 的密钥。
- 统一画风：东方志怪绘本方向，夜色为深靛蓝、墨青、青绿与紫黑，边缘琥珀暖灯/旧金与青色冷光对照；水彩晕染叠加厚涂、清晰轮廓。底图偏写实风景，立绘为略 Q 版、轮廓清楚的 RGBA 精灵。
- 提示词：8 个 UTF-8 文件在 `design/art/prompts/<name>.txt`；全部明确禁止文字、字母、数字、Logo、UI、水印、边框/画框，立绘额外明确 `isolated on transparent background, real alpha channel, no background, no shadow, no checkerboard`。
- 回执：8 份成功回执在 `design/art/receipts/<name>.json`，`warnings` 均为空数组；密钥未写入任何回执；回执中的本机绝对路径已规范为相对 `design/art/` 的路径。失败的尺寸探测回执另行保存为 `bg_stage1_attempt1_size_rejected.json` 与 `bg_stage1_attempt2_size_rejected.json`。
- 原始生成均原样保留在 `design/art/raw/<name>_raw.png`；第一轮处理图档案在 `design/art/legacy/`；离线后处理脚本为 `design/art/process_art.py`；第一轮机器核验见 `design/art/preview/final_inspection.json`。
- 尺寸说明：`l0veyou` 不接受 `1536x864`（HTTP 400：`this model only produces 1K images; ask for 1K, 1024x1024 or auto instead of "1536x864"`；该次未产出图像）；脚本自身也不接受 `--size auto`（`BAD_SIZE`，未发出请求）。因此三张底图按建议回退为请求 `1024x1024`，实际返回 `1254x1254`，再用 Pillow 后期处理为 `1536x864`。所有立绘同样请求 `1024x1024`，实际返回 `1254x1254`。
- 16:9 后期：`bg_stage1` 取原始 `(0,300)-(1254,1005)` 横向窗口；`bg_stage2` 取 `(0,275)-(1254,980)` 居中窗口；`bg_stage3` 先把原图自带的蚀月天空小圆片从原位置 `(652,133)` 软边移到 `(642,382)`，再取 `(0,260)-(1254,965)` 窗口。三者均整体等比放大到 `1536x864`，没有横向拉伸或纵向压扁。

## 总览

| 资产 | 提示词文件 | 原始尺寸/模式 | 最终文件（均位于 `design/art/legacy/`） | 最终模式 | 透明/Alpha | 目检结论 |
|---|---|---|---|---|---|---|
| 苔灯古渡 | `prompts/bg_stage1.txt` | 1254×1254 RGB | `bg_stage1.png` 1536×864 | RGB，无透明 | 不需要 | 通过：圆形石院居中开阔，青苔水岸、古桥与暖灯清晰，无人物/文字 |
| 雾桥栈道 | `prompts/bg_stage2.txt` | 1254×1254 RGB | `bg_stage2.png` 1536×864 | RGB，无透明 | 不需要 | 通过：圆形木台开阔，云海远山、旧灯笼与栏杆完整，无文字 |
| 星陨灯台 | `prompts/bg_stage3.txt` | 1254×1254 RGB | `bg_stage3.png` 1536×864 | RGB，无透明 | 不需要 | 通过：圆形祭场、蚀月、星屑裂纹与青金冷光兼具，不花乱，无文字 |
| 提灯守夜人 | `prompts/keeper.txt` | 1254×1254 RGBA | `keeper.png` 256×256 | RGBA，真透明 | 透明像素 62.65%，四角 alpha=0 | 通过：全身完整，红围巾、暖灯笼、青灯杖清楚，无文字/棋盘格 |
| 雾团 | `prompts/mistling.txt` | 1254×1254 RGBA | `mistling.png` 256×256 | RGBA，真透明 | 透明像素 52.62%，四角 alpha=0 | 通过：圆团墨雾、双青眼与飘散雾丝完整，无文字/棋盘格 |
| 刺蛾 | `prompts/barbmoth.txt` | 1254×1254 RGBA | `barbmoth.png` 256×256 | RGBA，真透明 | 透明像素 61.64%，四角 alpha=0 | 通过：四片带刺翼与触角完整，青紫纹路醒目，略凶又略萌，无文字/棋盘格 |
| 石甲兽 | `prompts/stoneback.txt` | 1254×1254 RGBA | `stoneback.png` 256×256 | RGBA，真透明 | 透明像素 38.55%，四角 alpha=0 | 通过：敦实四足兽全身完整，岩块肩背、青苔与琥珀裂纹清楚，无文字/棋盘格 |
| 吞光魇 | `prompts/gloommaw.txt` | 1254×1254 RGBA | `gloommaw.png` 384×384 | RGBA，真透明 | 透明像素 30.66%，四角 alpha=0 | 通过：双角、炬眼、发光弯月形巨口、胸口青核与金裂都在，全身完整无裁切，无文字/棋盘格 |

## 逐张记录

### 1. `bg_stage1.png` — 苔灯古渡

- **提示词要点**：深夜青苔石渡与古旧圆形石院；中央开阔完整的圆形青石战斗场地，中央略暗；四周青苔石栏、系船石桩、芦苇、幽绿水面、暖琥珀水灯；远处薄雾柳影、石桥与山影。16:9 中央安全构图。
- **生成/编辑历史**：`generate`（l0veyou/gpt-image-2-6-full），`request_id=440cc2d948b848b9a834b72cd06d62e8`，elapsed 34.777s，`warnings=[]`。前两次尺寸探测均未产出图像：1536×864 HTTP 400、auto BAD_SIZE，回执保留。无编辑。
- **原始**：`design/art/raw/bg_stage1_raw.png`，1254×1254，RGB，不透明；原始方形图上方原有满月。
- **最终**：`design/art/legacy/bg_stage1.png`，1536×864，RGB，无 alpha 通道。处理：裁取 `(0,300)-(1254,1005)` 1254×705 后 LANCZOS 等比缩放。裁切后不含上方满月，但完整保留圆院、桥、水灯、屋舍、栈道与前景灯柱。
- **目检备注**：中央石地约覆盖画面下方 2/3，正中偏暗、无遮挡，适合叠放角色；石缝青苔、水面倒影、暖灯与青绿夜雾层次清楚。画面中没有文字、字母、数字、人物、Logo、UI、水印或边框。四边为满幅出血，无绘制边框。

### 2. `bg_stage2.png` — 雾桥栈道

- **提示词要点**：云海雾气中的宽阔木石古桥栈道；中央圆形木台开阔好战斗、略暗；四周旧木石栏杆、垂布木架、残破暖金古灯笼；冷青蓝云海、远山、高处楼阁与古桥残影。
- **生成/编辑历史**：`generate`（l0veyou/gpt-image-2-6-full），`request_id=45c5438929d14b08a60c957aa440c631`，elapsed 39.364s，`warnings=[]`。无编辑。
- **原始**：`design/art/raw/bg_stage2_raw.png`，1254×1254，RGB，不透明；原始方形图含顶部满月。
- **最终**：`design/art/legacy/bg_stage2.png`，1536×864，RGB，无 alpha 通道。处理：居中裁取 `(0,275)-(1254,980)` 1254×705 后 LANCZOS 等比缩放。裁切后顶部满月与最下方灯座不在画面内，前景两盏大石灯只保留上半部作框景。
- **目检备注**：中央圆形木台完整、开阔，暖金灯光沿栏杆排列，冷青蓝山雾与旧金灯对比明显，远近层次好。画面无人物、文字、字母、数字、Logo、UI、水印或边框。

### 3. `bg_stage3.png` — 星陨灯台

- **提示词要点**：蚀月与碎裂星空下的巨型灯台顶部圆形祭场；紫黑石面、自然抽象的青金裂纹、克制的不祥灵光；外圈断灯柱与石栏、远处云海/灯台剪影；终局氛围但不要花乱。
- **生成/编辑历史**：`generate`（l0veyou/gpt-image-2-6-full），`request_id=f269cde17d2c4214adbdcdc1f12a8117`，elapsed 39.358s，`warnings=[]`。无模型编辑调用。
- **原始**：`design/art/raw/bg_stage3_raw.png`，1254×1254，RGB，不透明；原始方形图同时有顶部蚀月与下部大祭场。
- **最终**：`design/art/legacy/bg_stage3.png`，1536×864，RGB，无 alpha 通道。处理：直接居中裁成 16:9 会丢失蚀月，只裁上部又会丢失祭场；因此用同一张原图做局部调整——取蚀月及其周围天空的径向羽化圆片（中心 `(652,133)`，半径 112px，软边 10px），下移至 `(642,382)` 的云空处，再裁取 `(0,260)-(1254,965)` 并 LANCZOS 等比放大。这是 Pillow 后期局部移位，不是 AI 重绘、不是新增付费请求，未拉伸图像。
- **目检备注**：移位后的蚀月位于远山上方，光晕与云层过渡自然，没有明显贴片边圈；中央祭场完整开阔，紫黑石面、青金裂纹、冷焰灯柱与蚀月同框，终局感强但整体克制。顶部远处塔身与下方近景灯座略被画面边缘截断（纯框景裁切，主体祭场完整）。无文字、字母、数字、符文、人物、Logo、UI、水印或边框。

### 4. `keeper.png` — 提灯守夜人

- **提示词要点**：手绘水彩+厚涂、圆润约三头身 Q 版青年；深靛蓝短发、深青/孔雀青短披风、醒目朱红围巾；三分之二正面略朝右；一手提暖琥珀小灯笼，一手持带青金微光的短灯杖/灯刃；双脚完整、四周留透明余量；纯透明背景无阴影无棋盘格。
- **生成/编辑历史**：`generate`（l0veyou/gpt-image-2-6-full），`request_id=7b2c9a0757104e468a741931a9288445`，elapsed 37.885s，`warnings=[]`。无编辑。
- **原始**：`design/art/raw/keeper_raw.png`，1254×1254，RGBA，真透明；`alpha_min=0`，`has_transparency=true`，原始全透明占比 62.846%，alpha 0 与半透明边缘均存在。角色内部以 alpha 251–253 为主（近不透明），并非不透明棋盘格。
- **最终**：`design/art/legacy/keeper.png`，256×256，RGBA，真透明。处理：按 alpha≥8 裁去透明留白（含 2px 软边余量）得到 861×1199 内容区，再用预乘 alpha 的 LANCZOS 等比缩放到 175×244，置于 256×256 透明画布中央（6px 留边）。最终 alpha_min=0、alpha_max=255，全透明像素占比 62.65%，四角 alpha 均为 0，alpha 外接框 `(40,6)-(215,250)`。
- **目检备注**：棋盘格上全身完整（发顶到双靴、两根道具和围巾尾都在），没有地面阴影、底座、文字、字母、数字、Logo、UI、水印或棋盘格烘焙；人物轮廓圆润，红围巾/琥珀灯笼与青披风对比清楚，灯杖泛青金冷光。缩小到 64px 时灯笼与红围巾仍醒目，短灯杖细节会简化为细长亮线，但整体轮廓可辨。

### 5. `mistling.png` — 雾团

- **提示词要点**：圆滚滚蓬松墨雾小妖；深靛/墨青团身，下缘与两侧飘散雾丝、小雾尾；两点明亮青色眼睛、略狡黠可爱；圆形紧凑轮廓，纯透明背景。
- **生成/编辑历史**：`generate`（l0veyou/gpt-image-2-6-full），`request_id=9af7e8a3c55e4b6dbb503838010bfb59`，elapsed 34.387s，`warnings=[]`。无编辑。
- **原始**：`design/art/raw/mistling_raw.png`，1254×1254，RGBA，真透明；`alpha_min=0`，`has_transparency=true`，原始全透明占比 50.747%，无棋盘格烘焙。
- **最终**：`design/art/legacy/mistling.png`，256×256，RGBA，真透明。处理：按 alpha≥8 裁透明留白（含 2px 软边余量）得到 1116×1225 内容区，预乘 alpha 等比缩放到 222×244，居中置于 256×256 透明画布（6px 留边）。最终 alpha_min=0、alpha_max=255，全透明像素占比 52.62%，四角 alpha=0，alpha 外接框 `(17,6)-(239,250)`。
- **目检备注**：棋盘格上可清楚看到深靛雾团、两只发光青眼与卷曲雾丝，下方和上方雾尾完整，没有被裁切；边缘半透明雾丝自然过渡，没有文字、字母、数字、Logo、UI、水印、底座或烘焙棋盘格。缩至 64px 时双青眼和圆形团身仍清晰可辨。

### 6. `barbmoth.png` — 刺蛾

- **提示词要点**：紫黑带刺翼蛾，略 Q、略凶又略萌；四翼完整展开，翅缘尖刺突起，翅面青紫发光脉络；毛茸短圆身体、完整羽状触角与亮眼；纯透明背景。
- **生成/编辑历史**：`generate`（l0veyou/gpt-image-2-6-full），`request_id=5c71b2c719924e17a06d66a4df3bf7d3`，elapsed 38.209s，`warnings=[]`。无编辑。
- **原始**：`design/art/raw/barbmoth_raw.png`，1254×1254，RGBA，真透明；`alpha_min=0`，`has_transparency=true`，原始全透明占比 58.223%，无棋盘格烘焙。
- **最终**：`design/art/legacy/barbmoth.png`，256×256，RGBA，真透明。处理：按 alpha≥8 裁透明留白（含 2px 软边余量）得到 1254×934 内容区，预乘 alpha 等比缩放到 244×182，居中置于 256×256 透明画布（6px 留边）。最终 alpha_min=0、alpha_max=255，全透明像素占比 61.64%，四角 alpha=0，alpha 外接框 `(6,37)-(250,219)`。
- **目检备注**：四片蛾翼、各翼尖刺、两根触角均完整入画，没有被裁切；青紫发光纹路形成清晰蝶蛾轮廓，带刺但面部圆眼有略萌的反差。没有文字、字母、数字、Logo、UI、水印、底座或烘焙棋盘格。缩至 64px 时翼形与紫青纹路仍可辨，需接受细翅刺在极小尺寸下简化。

### 7. `stoneback.png` — 石甲兽

- **提示词要点**：敦实厚重的四足石甲兽，三分之二侧朝右；低矮宽厚、肩背叠着圆钝岩块并长青苔；四条短粗腿、脚爪与宽头完整；甲缝、背甲接缝透出琥珀色裂纹光；纯透明背景。
- **生成/编辑历史**：`generate`（l0veyou/gpt-image-2-6-full），`request_id=a7843f74c82a4ea4a83b06beceed9372`，elapsed 33.855s，`warnings=[]`。无编辑。
- **原始**：`design/art/raw/stoneback_raw.png`，1254×1254，RGBA，真透明；`alpha_min=0`，`has_transparency=true`，原始全透明占比 42.701%，无棋盘格烘焙。
- **最终**：`design/art/legacy/stoneback.png`，256×256，RGBA，真透明。处理：按 alpha≥8 裁透明留白（含 2px 软边余量）得到 1163×1062 内容区，预乘 alpha 等比缩放到 244×223，居中置于 256×256 透明画布（6px 留边）。最终 alpha_min=0、alpha_max=255，全透明像素占比 38.55%，四角 alpha=0，alpha 外接框 `(6,16)-(250,239)`。
- **目检备注**：棋盘格上整只石甲兽与前侧三只明显脚爪完整，后侧腿位于身体后方的承重结构可见；岩块肩背、青苔、厚重头甲与琥珀发光裂纹清楚，没有地面阴影、底座、文字、字母、数字、Logo、UI、水印或烘焙棋盘格。缩至 64px 时岩石轮廓、青苔与橙色光缝形成清晰团块，敦实感很强。

### 8. `gloommaw.png` — 吞光魇 Boss

- **提示词要点**：体型庞大、有压迫感的紫黑墨焰巨兽；粗壮弯曲双角、燃烧炬眼、横向弯月形发光巨口；胸口圆形青色核心向外蔓延金色裂纹光；粗壮肩臂、利爪、墨焰披风；整体略 Q 但威严，全身完整不裁切；纯透明背景。
- **生成/编辑历史**：`generate`（l0veyou/gpt-image-2-6-full），`request_id=9b1198d0fb0f49e3b0a61c6e70d771e5`，elapsed 33.778s，`warnings=[]`。无编辑。
- **原始**：`design/art/raw/gloommaw_raw.png`，1254×1254，RGBA，真透明；`alpha_min=0`，`has_transparency=true`，原始全透明占比 26.315%，无棋盘格烘焙。
- **最终**：`design/art/legacy/gloommaw.png`，384×384，RGBA，真透明。处理：按 alpha≥8 裁透明留白（含 2px 软边余量）得到 1227×1229 内容区，预乘 alpha 等比缩放到 367×368，居中置于 384×384 透明画布（8px 留边）。最终 alpha_min=0、alpha_max=255，全透明像素占比 30.66%，四角 alpha=0，alpha 外接框 `(8,8)-(375,376)`。
- **目检备注**：双角尖、墨焰外缘、双爪、双足与后曳墨焰尾均完整入画；头部双炬眼、横向上弯的新月形炽亮巨口、紫黑岩石/墨焰肌理、胸口青核与金色放射裂纹都清楚可读。体型宽大厚重，明显比普通怪更有压迫感；同时圆爪、大头与短壮四肢保留略 Q 的绘本感。没有地面阴影、底座、文字、字母、数字、Logo、UI、水印或烘焙棋盘格。缩至 64px 时双角、发光眼口与胸口青核仍可辨。

## Alpha 与检查方法

- 每张原始立绘均运行 `img-gen inspect`：`format=PNG`、`mode=RGBA`、`has_alpha=true`、`has_transparency=true`、`alpha_min=0`、`alpha_max=255`，且 `warnings=[]`。
- 第一轮曾把立绘真实 alpha 合成到深色棋盘格上逐张目检并生成 8 图总览；这些检查图已随第一轮预览清理，不在当前交付目录中。棋盘格只存在于当时的临时预览，不存在于成图。
- 最终 RGBA 文件再次经 `img-gen inspect` 与 Pillow 复核并写入 `design/art/preview/final_inspection.json`：五张立绘均为真 RGBA，四角全透明，`alpha_min=0`，透明像素占比 30.66%–62.65%；alpha 边缘由原图软边经预乘 alpha 缩放保留，无黑/白边。立绘实心区域内部 alpha 多为 251–253（约 98.5%–99.2% 不透明），视觉上为实色，不属于透明缺失。
- 透明立绘裁剪只移除 `alpha<8` 的空旷留白，保留 2px 软边余量后等比缩放，四边至少留 6px（Boss 8px）透明安全边距，没有拉扁或裁掉主体。
- 第一轮另做过 64px/96px 小尺寸可读性检查（深色底与第二关雾桥实景底各一组），五个旧立绘轮廓均能区分；临时图已清理。

## 残余问题与如实说明

1. **无未达规格的成图**：8 张最终图的尺寸、色彩模式和真透明要求均达到；所有图均未见文字、字母、数字、Logo、UI、水印或边框，无需返工重绘。
2. **构图裁切副作用**：底图由 1K 方形原始图转为 16:9，`bg_stage1` 与 `bg_stage2` 的原始顶部月亮未保留；`bg_stage2` 前景两盏石灯只保留上半部作框景；`bg_stage3` 顶部远塔与底部近景灯座略被边缘截断。战斗用中央圆形场地均完整、无遮挡。
3. **第三关的非生成式后期**：`bg_stage3` 的蚀月经过同一张原图内的羽化局部下移，以同时保住蚀月与战斗场地；已目检无明显接缝。该操作记录在 `process_art.py` 与本文件，未额外付费或调用编辑模型。
4. **风格偏差**：底图在写实风景骨架上叠加了明显水彩/厚涂笔触，视觉细节比低幼绘本更丰富；刺蛾与 Boss 的细节密度高于守夜人，但五张立绘共享深靛/紫黑、青冷光与琥珀暖光的配色和清晰轮廓。64px 极小尺寸下，守夜人的短灯杖细纹与刺蛾的细翅刺会简化成光/形块，轮廓仍可辨。
5. **无模型编辑**：8 次成功生成均一次通过目检，没有触发定点 edit，也没有对任何失败请求自动重试；仅 `bg_stage1` 有两次尺寸探测的失败回执，均发生在生成之前/未产出图像。

## 预览与复核文件

- 第一轮临时棋盘格与总览图已清理；可复核的原始生成、提示词与回执仍在 `design/art/raw/`、`design/art/prompts/`、`design/art/receipts/`，第一轮处理图在 `design/art/legacy/`。
- `design/art/preview/final_inspection.json`：第一轮 8 张图的 `img-gen inspect` 核验结果；`design/art/process_art.py` 可离线重复第一轮底图/立绘处理。

## 第二轮：像素化精灵与新增妖物

### 生成与来源

- 工具：`img-gen` 默认 `generate` 路由 `l0veyou/gpt-image-2-6-full`，全部为文生图，无模型编辑调用。
- 内容：4 位可玩角色 `hero_xingli.png`（星璃）、`hero_feiyue.png`（绯月）、`hero_bailu.png`（白露）、`hero_qingzhi.png`（青栀），以及 4 类新妖物 `enemy_crow.png`（夜枭）、`enemy_imp.png`（灯魇）、`enemy_warden.png`（盾卫）、`enemy_paper.png`（纸傀）。
- 提示词在 `design/art/pixel_prompts/<name>.txt`；实际成图（1254×1254 RGBA）与单张回执（`<name>.json`）在 `design/art/pixel_raw/`。请求尺寸为 1024×1024，服务实际返回 1254×1254。
- 四个新英雄保持东方志怪夜行主题与青金/琥珀配色，但每人以剪影、武器和服饰区分：星璃提灯、绯月赤羽、白露守月冠、青栀青灯术袍；四个新敌人通过轮廓和亮色特征区分：夜枭展翼俯冲、灯魇提灯火球、盾卫巨盾重甲、纸傀折纸傩面。

### 像素化处理

- 离线脚本：`design/art/process_pixel.py`。流程为清理低 alpha 噪点、按 alpha 裁切内容、四周保留 6% 透明安全边距、用 Pillow `LANCZOS` 缩到 256×256 并收紧边缘，得到有限色阶的像素化 RGBA 精灵。
- 运行时成品位于 `assets/px/`（4 英雄 + 4 新敌 + 4 个旧立绘/Boss + 3 张底图，共 15 个，均经 `go:embed` 嵌入）。
- 对照图：`design/art/preview/preview_sprites.png`，将 8 个新精灵置于深色底上检查轮廓、透明边缘与配色可读性。
- 说明：这是「生成式立绘 + 像素化后处理」的 256 像素级精灵，不是手绘 16×16 点阵；界面中的名称、数值和提示仍由代码矢量绘制。

## 第三轮：UI 专属美术与内嵌可变字体

### UI 专属美术生成（gpt-image-2.6-flare）

- 模型与接口：OpenAI 兼容接口 `https://717333.xyz/v1/images/generations`，模型 `gpt-image-2.6-flare`。API Key 仅从运行环境变量（`NK_IMAGE_API_KEY` 或 `OPENAI_API_KEY`）读取，绝不写入脚本、提示词或回执文件。
- 生成脚本：`design/art/gen_ui_art.py`（标准库 `urllib` + Pillow 校验）。请求头强制浏览器 `User-Agent`（默认 `Python-urllib` UA 会被站点网关以 HTTP 403 拦截）。首选尺寸 `1536x1024`（若因尺寸限制返回 HTTP 400 自动降级 `1024x1024`）；纹章请求带 `background: "transparent"`（不支持该参数时自动去参重试）。
- 实际返回尺寸：
  - `ui_bg_title`：1448×1086 RGB（请求 1536×1024）
  - `ui_crest_lantern`：1254×1254 RGBA 真透明底（请求 1024×1024，`alpha_min=0`）
  - `ui_banner_dawn`：1448×1086 RGB
  - `ui_banner_ribbon`：1448×1086 RGB
- 提示词、原图、回执位置：
  - 提示词：`design/art/ui_prompts/ui_*.txt`
  - 原图：`design/art/ui_raw/<name>_raw.png`
  - 回执：`design/art/receipts/ui_<name>.json`（含 sha256、实际尺寸、耗时、请求参数，无密钥）

### UI 后处理与运行时文件

- 离线脚本：`design/art/process_ui.py`（Pillow，使用 `py -3` 运行），输出到 `assets/ui/`（随 `go:embed` 嵌入二进制，不调用 `.Pixelated()`，保持水彩厚涂平滑质感）：
  - `assets/ui/ui_bg_title.png`：`1536×864` RGB，垂直锚点 `0.38` 居中裁 16:9，保留圆月、灯楼、石桥与河灯带，左侧暗水面供标题排版。
  - `assets/ui/ui_crest_lantern.png`：`256×256` RGBA，原图自带真 alpha，清理低噪边缘（alpha `<16` 归零、`>242` 拉满）后按 alpha bbox 裁切，以预乘 alpha（`RGBa`）LANCZOS 缩放到最长边 228px 居中。
  - `assets/ui/ui_banner_dawn.png`：`1200×240`（5:1）RGB，垂直锚点 `0.50` 裁切保留晨曦光核、灯楼剪影与升空天灯；底部 72px 与面板墨蓝色 `(13,21,42)` 按 smoothstep 渐混至 1.0，左右各 60px 轻混 12% 消除边缘硬感。
  - `assets/ui/ui_banner_ribbon.png`：`1500×300`（5:1）RGBA，垂直锚点 `0.64` 裁切保留金色流云灯线，乘圆角矩形外扩高斯羽化蒙版使四周边缘渐隐为透明，叠在任何墨蓝面板上无矩形接缝。
- 联络表：`design/art/preview/ui_preview_sheet.png`（横幅在 `#0D152A` 面板色上的融合预览、宫灯纹章在深色底与浅色棋盘格上的 256 / 72 / 48 / 32px 实像素检查，以及标题背景叠暗与星璃立绘摆位的模拟预览）。

### 内嵌界面字体子集

- 来源：`C:\Windows\Fonts\NotoSansSC-VF.ttf` 与 `NotoSerifSC-VF.ttf`（思源黑体 / 思源宋体可变字体，© Adobe，SIL Open Font License 1.1）。
- 构建脚本：`design/art/build_fonts.py`（依赖 `fontTools`，建议临时目录安装后通过 `PYTHONPATH` 引入运行）。使用 `fontTools.subset` 子集化但**不做 instancer 实例化**，保留 `fvar` 的 `wght` 可变字重轴（Mygo 注册后由 DirectWrite `IDWriteFontFace5` 按 `Span.Weight` 精确实例化 400–800 字重）。
- 字符集：项目根目录全部 `*.go` 非控制字符（`build_fonts.py --check` 零漏字自检通过）+ ASCII + Latin-1 符号/常用标点/箭头/几何符号 + CJK 与全角标点 + **全量 GB2312 一、二级汉字 6,763 字（0xB0..0xF8 区段）**（2026-12-29 因「枭」字豆腐块修复扩展自一级字，同时覆盖未来配置表与文案用字）。
- 输出：
  - `assets/fonts/nk-sans.ttf`（约 3.55 MiB / 3,727,292 字节，注册族名 `NK Sans`，保留 `wght` 轴）
  - `assets/fonts/nk-serif.ttf`（约 4.95 MiB / 5,186,324 字节，注册族名 `NK Serif`，保留 `wght` 轴）
  - `assets/fonts/OFL.txt`（从源字体 name 表提取的版权与 OFL 声明）与 `assets/fonts/README.md`
- 回退策略：`ui_fonts.go` 在 `init()` 中通过 `sync.Once` 注册内嵌字体；若文件缺失或注册失败，自动回退系统字体（按 `runtime.GOOS` 选择 Windows `Microsoft YaHei`/`SimSun` 或 macOS/Linux 对应字体），保证游戏始终可启动且中文不缺字。

---

## 第四轮：批次 3B-1 新妖立绘（鸣铃祭司、阴烛傀）

- 生成脚本：`design/art/gen_content_art.py`（OpenAI 兼容 `/images/generations` POST；`DRAWING_API_URL` 允许为 `/v1` 根路径，脚本自动规范化为 `/v1/images/generations`；`urllib` 禁止自动跟随重定向以防重发 POST）。
- 模型与计费安全：模型 `gpt-image-2.6-flare`（`DRAWING_API_MODEL` 读取并白名单校验 `gpt-image-2.6-flare` / `gpt-image-2.6-sunburst`）。**超时、连接重置、5xx、429 零自动重试**；非尺寸参数的 HTTP 400 不重试；默认跳过已有原图（需显式 `--force` 才重生成）。Key 与完整 URL 不写入脚本、提示词、回执或日志；已对变更文件做真实 key 字节扫描确认 0 泄漏。
- 请求参数：`size: "1024x1024"`, `n: 1`, `background: "transparent"`（均 HTTP 200 一次成功，无重试无降级）。首次脚本以 `/v1` 根路径直连时收到 HTTP 307（1.44s 纯跳转未进入生图），按零重试纪律退出，修正端点规范化后正式生成。
- 后处理：`design/art/process_pixel.py --only bellpriest,candlepuppet`（`main` guard、`--only` 不重写旧立绘；alpha `<18` 清零 → alpha bbox 裁切 → ≥6% 边距正方形居中 → **预乘 `RGBa` LANCZOS** 缩放至 `256×256` → 转回 `RGBA` 并清 `alpha<12` 噪点、`alpha>242` 拉满）。

| 资产 | 提示词 / 原图 / 回执 | 原图尺寸与 alpha | 生成耗时 / sha256 前 16 | 运行时文件与最终 alpha | 目检结论 |
|---|---|---|---|---|---|
| 鸣铃祭司 | `pixel_prompts/bellpriest.txt` / `pixel_raw/bellpriest.png` / `receipts/content_bellpriest.json` | 1254×1254 RGBA，`alpha_min=0` | 24.55s / `64dde8d42efb7d6a` | `assets/px/bellpriest.png`（256×256 RGBA，全透明像素 72.25%） | 通过：铜铃僧帽、暗铜面罩红眼、高举大铜铃与金色声波环、红褐袈裟与破蓑衣，剪影与旧妖完全不同，无青色主光，无文字，深色/浅灰底无黑白杂边，48px 缩略图铜铃仍醒目 |
| 阴烛傀 | `pixel_prompts/candlepuppet.txt` / `pixel_raw/candlepuppet.png` / `receipts/content_candlepuppet.json` | 1254×1254 RGBA，`alpha_min=0` | 20.05s / `869b175a11d18aeb` | `assets/px/candlepuppet.png`（256×256 RGBA，全透明像素 85.61%） | 通过：蜡泪傀儡关节四肢、肩背白蜡烛群、头顶大红烛与橙金火苗、胸腔橙红烛火核心，蜡白+朱红+暖橙配色避开 QTE 青，无文字，边缘干净，48px 缩略图烛冠与尖瘦轮廓清晰 |

- 联络表检查图：`design/art/preview/process_only_sheet.png`（每图左半深靛 `#101628`、右半中灰 `#8C919C` 背景对照，底部附 48px 缩略预览）。目检确认后写入 `assets/px/`，既有立绘二进制零改动。


---

## 第五轮：批次 3B-2 Boss 立绘与第 4 关底图（玄冥灯主、永夜灯冢）

沿用第四轮 `gen_content_art.py` 与同一模型 `gpt-image-2.6-flare`、同一零网络重试 / 凭证零落盘纪律，两张请求均 HTTP 200 一次成功（无任何重试、无尺寸回退）。

- `xuanming`（Boss 立绘）：请求 `1024x1024`、`background: "transparent"`；原图 `raw/xuanming_raw.png`（1254×1254 RGBA，`alpha_min=0`），耗时 27.41s，sha256 前 16 位 `26abc811965974bd`。提示词 `prompts/xuanming.txt`，回执 `receipts/content_xuanming.json`。
  - 后处理：经 `process_pixel.py` 的 `process_sprite`（预乘 `RGBa` LANCZOS + ≥6% 安全边 + 清 alpha 噪点）缩至 **384×384 RGBA**（与 `gloommaw.png` 同尺寸），全透明像素占比 58.14%。
  - 目检：人形冥官剪影（层叠黑紫金冕服、金顶高冠、苍白冥面具、黑金日轮背光、托倒置方灯 + 灯钩长杖），与吞光魇巨兽造型明确区分；主色黑紫+浓郁金火，无青色混淆 QTE；深色/中灰底无黑白杂边，全身冠到袍摆完整入画无裁切、无文字。最终文件 `assets/px/xuanming.png`。
- `bg_stage4`（第 4 关「永夜灯冢」底图）：请求 `1536x1024` 非透明（首选尺寸直接 200 通过，未触发 `1024x1024` 回退）；原图 `raw/bg_stage4_raw.png`（1448×1086 RGB），耗时 24.03s，sha256 前 16 位 `5a3809f0e5c27762`。提示词 `prompts/bg_stage4.txt`，回执 `receipts/content_bg_stage4.json`。
  - 后处理：按 16:9 裁取窗口 `(0, 179)-(1448, 993)`（垂直中心偏下 0.54H 多留石板广场，少留石窟顶壁）后 LANCZOS 等比缩至 **1536×864 RGB**（与 `bg_stage1..3` 一致），不拉伸。
  - 目检：外圈石灯冢、无字石龛与微暖余烬环绕，中央约 70% 青灰石板地面平整低对比、无大火盆/符阵/文字/人物/UI，适合叠放暖金灯潮灯域与弹幕预警圈。最终文件 `assets/px/bg_stage4.png`。
- 联络表目检图：`design/art/preview/stage4_boss_bg_sheet.png`；游戏内集成快照 `stage4_tide_battle.png`、`xuanming_wave1_telegraph.png`、`xuanming_wave2_telegraph.png` 均已渲染目检通过（两波预警以扩张金射线 vs 紫粉横杠+收缩圆环区分）。凭证字节扫描确认 0 泄漏。


---

## 第七轮：批次 8 第 5 关底图与环境叠加（潮门天阙、潮门遗将）

- `bg_stage5`（第 5 关「潮门天阙」底图）：批次 8 先复用 `bg_stage4.png` 的无文字底图并以独立文件名嵌入，运行时通过 `render_stage5.go` 叠加潮线与潮汐裂隙提示，避免为本批次引入未经目检的新生成素材。最终文件 `assets/px/bg_stage5.png`。
- **Boss 美术说明**：潮门遗将在第七轮曾暂时复用玄冥灯主的主立绘 fallback（当时未新增独立 Boss 立绘）；**现已在批次 D 替换为独立立绘 `assets/px/tide_warden.png`**（见文末「第九轮」章节）。
- 游戏内集成快照 `stage5_rift_battle.png` 来自 `TestRenderSnapshots`，展示第五关潮汐裂隙与潮门遗将二阶段蓄力预警。快照目检通过后才同步到 `docs/preview/`。


---

## 第六轮：批次 P3 管线安全审计、依赖锁定与交付预览同步

- **依赖锁定**：新增 `design/art/requirements.txt`，以本机 `pip show` 实测版本钉住 `pillow==12.2.0`、`fonttools==4.62.1`（fontTools 版本与 `.github/workflows/ci.yml` 固定安装版本一致）。开发环境子集字体已含 GB2312 一、二级 6763 汉字，`build_fonts.py --check` 实测检查全部 `.go` 文案 0 缺失。
- **`gen_ui_art.py` 安全重写（已离线故障注入验证）**：
  - 删除硬编码第三方默认端点 `DEFAULT_ENDPOINT = "https://..."`，改为强制 `--endpoint` 或环境变量/Windows HKCU `Environment` 的 `NK_IMAGE_API_ENDPOINT` / `DRAWING_API_URL`（缺失时报错退出码 2、**零网络调用**，支持 `/v1` 根路径自动规范化）；模型支持 `--model` / `DRAWING_API_MODEL` 且仅允许 `gpt-image-2.6-flare`（默认）与 `gpt-image-2.6-sunburst`；Key 仅从 `NK_IMAGE_API_KEY`/`DRAWING_API_KEY`/`OPENAI_API_KEY`（环境或 HKCU）读取，所有错误摘要经 `sanitize` 脱敏。
  - 默认 `--network-retries 0`：超时/连接重置默认**零重试**，只有显式传 `--network-retries N` 才做有界重试；所有 POST 走 `_NoRedirectHandler` 禁止 30x 自动跟随重发（HTTP 307 测试验证只调用 1 次即失败退出）。
  - **修复 HTTP 200 后重复付费隐患**：旧版收到 200 后若 `url` 下载或 JSON/图片解码抛异常会把 `status` 改成 502 触发重新 POST 付费请求；新版在 HTTP 200 后发生下载/解码异常一律记录脱敏错误回执并立即失败返回（离线测试注入坏 JSON 与下载失败，验证 POST 均只调用 **1 次**）。
  - 默认跳过已有原图（防重扣，`--force` 显式重做）；`--dry-run` 无需端点或 key、不写回执/原图，只写提示词；HTTP 400 参数降级仅对明确的 background/size 拒绝保留一次。离线 9 组测试全部通过，仓库内 `.py` 已 grep 确认不含任何硬编码生图域名。
- **`process_pixel.py` 参数补全**：保留 `main()` guard 与 `--only`/`--dry-run`/`--no-legacy`，新增 `--raw-dir`/`--out-dir`（默认仍为 `design/art/pixel_raw` 与 `assets/px`）以及 `xuanming` 原图回退查找（`gen_content_art.py` 把玄冥原图存于 `design/art/raw/xuanming_raw.png`）。已验证 `--help` 与 `--dry-run` 对 `assets/px` 与预览图**零写入**；`--dry-run` 现能解析全部 11 个立绘原图；向临时 `--out-dir` 单独输出 `xuanming.png` 与已入库 `assets/px/xuanming.png` **逐像素完全一致**。
- **`verify_exe_icon.py` 检查**：脚本只把重构出的 ICO/PNG 写到 `design/art/preview/`（已跟踪文件重构字节一致），**从不写 `docs/preview/` 或 `assets/`**。P3 用 `build.ps1` 产出的发布 exe 实测 Windows Shell `ExtractIconExW` 图标数 = 1，重构 ICO 含全部 7 种尺寸（16/24/32/48/64/128/256）。
- **交付预览同步**：`docs/preview/` 已按最新生产代码重新渲染 `TestRenderSnapshots`（当前 58 张测试快照）并逐张目检后更新，替换了此前停留在旧版文案（如「三关」、旧 14 灯印构图）的 12 张旧图并新增亮点图（包含第 4 关灯潮战、第五关潮汐战、玄冥第二波螺旋预警、天赋面板、灯录 Hub、夜行图鉴、进阶挑战面板）；所有已入库 PNG 均与对应测试输出字节一致。

---

## 第八轮：美术批次 C —— 四角色平滑赛璐璐立绘、胸像与六灯器

### 已确认美术口径（用户指定）

- **星璃**：保留称号「蓝蝶提灯人」，立绘右肩领口带幽蓝珐琅蓝蝶徽记；被动「星芒」弹的短蝶翼光片在批次 A 已实装。标题页固定保留星璃作看板娘（`ui_title.go` 始终绘制 `g.art.uiXingli`，不随整备选择改变）。
- **画风**：四位角色与六把灯器统一为**平滑赛璐璐精灵**（粗深紫黑描线、赛璐璐块面阴影、连续抗锯齿 alpha、色数不设像素级上限）；默认零全局 `hitstop` 改动版。

### 生图通道使用记录（如实记录环境变量接口与内置 ImageGen 两条路径）

1. **文档环境变量接口（`design/art/gen_content_art.py`）**
   - 读取 `DRAWING_API_URL` / `DRAWING_API_KEY` / `DRAWING_API_MODEL`（白名单模型 `gpt-image-2.6-flare`，端点主机 `717333.xyz`，请求 `size="1024x1024"`、`background="transparent"`），Key 与完整 URL 绝不写入脚本、提示词、回执或清单。
   - 本轮新增 10 个 key：`hero_xingli_gothic`、`hero_feiyue_gothic`、`hero_bailu_gothic`、`hero_qingzhi_gothic` 与 `weapon_blade/greatsword/bow/crossbow/staff/chakram`，提示词在 `pixel_prompts/<key>.txt`，回执在 `receipts/content_<key>.json`。
   - **每个 key 只发一次请求**（不 `--force`、超时/429/5xx/HTTP 200 解码失败零自动重试）：**成功 7/10**（4 把武器 `blade/greatsword/staff/chakram` + 3 张人物直出，实返 `1254×1254 RGBA`，`alpha_min=0`）；**失败 3 个**（`hero_xingli_gothic`、`weapon_bow`、`weapon_crossbow`）：网关返回 **HTTP 200 但 JSON 缺少 `data` 字段**（`KeyError: 'data'`，`error_kind="decode_or_save_error"`，`ok=false` 回执已归档）。因 HTTP 200 无法排除上游已计费，严格遵守防重扣纪律未重发。
   - **3 张成功的环境变量人物直出未采用进包**：`pixel_raw/hero_{feiyue,bailu,qingzhi}_gothic.png` 实际为约 7 头身正比例半厚涂立绘（非 Q 版统一比例），且存在青栀单脚悬空踮起、白露辫与灯同侧等问题，仅作为对照参考原样保留在 `pixel_raw/`（处理管线英雄只读 `smooth_raw/`，从不读取这三张）。
2. **WorkBuddy 内置 `ImageGen` 工具补齐与 Q 版单参考精修（消耗对话内置生图 credits）**
   - **补齐 2 把环境变量失败武器**：`weapon_bow`、`weapon_crossbow` 用 `ImageGen` 文生图各生成一次（`2048×2048 RGBA`、`alpha_min=0`，sha256 前 16 见下表），在确认目标文件原本不存在后复制到 `pixel_raw/`（绝不覆盖任何已有原图）。这 2 张保留 `pixel_raw/weapon_*.png` 作为其定稿原图（回执中对应的 `content_weapon_bow.json` / `content_weapon_crossbow.json` 仍为环境变量接口的 `ok:false` 失败回执，二者并存如实可查）。
   - **人物 Q 版比例精修**：双参考图（画风参考 + 正比例参考）试稿中，除星璃外其余三人仍被正比例参考带偏成偏高头身；随后改为**各自旧 Q 版原画单参考图精修**成功锁定 Q 版比例。4 张最终采用母版存于 `design/art/smooth_raw/hero_<slug>.png`（`2048×2048 RGBA`，`alpha_min=0`），实际提示词存于 `smooth_prompts/hero_<slug>.txt`，来源工具、参考图（星璃参考为 commit `e9b754e` 时的旧 `assets/ui/ui_xingli.png`）、文件 SHA256 完整记录在 `design/art/smooth_raw/manifest.json`。探索迭代阶段另产生过未采用的候选图（仅留在 gitignored 的本地 `build/` 缓存，不进仓库）；定稿立绘目检确认四人统一约 2.6–2.7 头身、同一粗描线赛璐璐画法：
     - **星璃**：左（画面左侧）挂暖灯、右前空手为武器手、右肩领口蓝蝶徽记与深蓝星纹披风、月冠，称号「蓝蝶提灯人」不变。
     - **绯月**：高马尾大红羽饰、纯色红围巾、左腰挂铜风灯、后腰入鞘佩刀（作服饰配件保留）、右前握拳为武器手、双靴落地。
     - **白露**：月白发配金羽饰、左手提圆月宫灯、右侧大粗辫、前手微抬为武器手、月扣袍饰、双靴落地。
     - **青栀**：白花发饰与青玉耳坠、腰间青铜星盘灯（作灯芯光晕挂点）、左指诀、右前掌为武器手；已去掉多余漂浮蓝火球与背后大星盘，双靴落地。

### 原图、后处理参数与像素级核验

- 立绘后处理（`build_smooth_portrait` + `smooth_hero_tiers`）：清理 `alpha<16` 薄雾并 `alpha_composite` 透明黑清除全透明像素残留 RGB → 4 连通域 BFS 清除孤立小碎点 → 按实体 `alpha≥48` 外接框外扩 3px 裁切 → **预乘 `RGBa` 空间 LANCZOS** 等比缩放（高占画布 `0.84`、宽高上限 `0.80`，不拉伸）→ 脚底对齐基线（输出实测 `footV = 588/640 = 0.91875`，四人完全一致）→ 同源派生：
  - `assets/ui/ui_<slug>.png`（640×640 立绘，其中 `ui_xingli.png` 直接覆盖嵌入同名文件，故 `artSet.uiXingli` 与 `uiHeroes[heroXingli]` 同步更新）；
  - `assets/px/hero_<slug>.png`（256×256 战斗精灵，同源 LANCZOS 抗锯齿，**不做 64 色量化/二值 alpha/最近邻放大**）；
  - `assets/ui/avatar_<slug>.png`（192×192 胸像，按 `AVATAR_CROPS` 在 640 母版上裁头部至衣领区域，星璃 `(290,50,512,272)`、绯月 `(300,86,524,310)`、白露 `(225,72,449,296)`、青栀 `(262,84,502,324)`）。
- 武器后处理（`process_weapon`）：按原图网格实测的 `grip` 像素与 `rot_deg` 倾角在预乘 `RGBa` 空间做 BICUBIC 旋转对齐轴向（刀/剑/弩/杖轴向 `+X`，弓 `axis="y"` 弓臂沿 `±Y`、弦在左、射向 `+X`，月轮 `center_grip=True` 环心在画布中心），缩放到 `span_target` 后把**握柄精确放在 256 画布 `(128,128)`**，确保瞄准旋转不偏心。

| 资产 | 定稿原图与来源 | 原图尺寸 / `alpha_min` / sha256 前 16 | 运行时 256 输出外接框 | 实测 `spanPx` → 屏幕显示跨度 `dispSpan` | 像素审计 |
|---|---|---|---|---|---|
| 星璃立绘/精灵/胸像 | `smooth_raw/hero_xingli.png`（ImageGen 单参考精修） | 2048×2048 / 0 / `8fd7cc16facf3f69` | `(50,20,206,236)` | 不适用 | 半透明像素 2563、不透明色数 13681、四角 alpha=0 |
| 绯月立绘/精灵/胸像 | `smooth_raw/hero_feiyue.png`（ImageGen 旧 Q 版单参考精修） | 2048×2048 / 0 / `ca0a725b9c8bf499` | `(47,20,209,236)` | 不适用 | 半透明像素 3125、不透明色数 7547、四角 alpha=0 |
| 白露立绘/精灵/胸像 | `smooth_raw/hero_bailu.png`（ImageGen 旧 Q 版单参考精修） | 2048×2048 / 0 / `e9a227052a9d04ed` | `(62,20,194,236)` | 不适用 | 半透明像素 2019、不透明色数 12664、四角 alpha=0 |
| 青栀立绘/精灵/胸像 | `smooth_raw/hero_qingzhi.png`（ImageGen 旧 Q 版单参考精修） | 2048×2048 / 0 / `1596ba0de69170c8` | `(62,20,193,236)` | 不适用 | 半透明像素 3277、不透明色数 11475、四角 alpha=0 |
| 残月刀 | `pixel_raw/weapon_blade.png`（环境变量接口） | 1254×1254 / 0 / `e5f6e65a20b2896c` | `(112,124,240,137)` | 128 → 52px | 握柄中心实心、四角 alpha=0 |
| 镇岳大剑 | `pixel_raw/weapon_greatsword.png`（环境变量接口） | 1254×1254 / 0 / `b79a6fd5509ba790` | `(111,116,243,143)` | 132 → 68px | 握柄中心实心、四角 alpha=0 |
| 风铃弓 | `pixel_raw/weapon_bow.png`（ImageGen 文生图补齐） | 2048×2048 / 0 / `de9945a90360c7ee` | `(71,30,154,226)` | 196（纵向弓展）→ 56px | 发射轴线居中、四角 alpha=0 |
| 逐星弩 | `pixel_raw/weapon_crossbow.png`（ImageGen 文生图补齐） | 2048×2048 / 0 / `2e24d63a51227741` | `(68,70,238,194)` | 170 → 48px | 握柄中心实心、四角 alpha=0 |
| 星火杖 | `pixel_raw/weapon_staff.png`（环境变量接口） | 1254×1254 / 0 / `818db996cb2e379e` | `(84,114,240,144)` | 156 → 62px | 握柄中心实心、四角 alpha=0 |
| 月轮 | `pixel_raw/weapon_chakram.png`（环境变量接口） | 1254×1254 / 0 / `f08382012df66d9c` | `(50,51,206,204)` | 156 → 30px | 环心留空、环身实心、四角 alpha=0 |

- **离线可重复性实测**：`py -3 design/art/process_pixel.py --batch-c --write-assets` 正式写出的 18 个 PNG 与之前审计通过的暂存 PNG **SHA256 全部逐字节一致（18/18 `True`）**；重复执行离线处理不消耗任何生图费用。
- 联络表：`design/art/preview/batch_c/heroes_sheet.png`（深/浅底立绘、188 整备框、胸像方/圆对照、木色地面与暗石地面 106px/48px 精灵可读性）、`weapons_sheet.png`（深/浅底武器与握柄十字线、实战绘制框尺寸预览）、`batch_c_meta.json`（实测 `footV`/`spanPx`/`drawBoxPx` 等）。18 个正式 PNG 已直接写入 `assets/px` 与 `assets/ui` 并随 `go:embed` 打包，暂存目录不重复存放二进制副本；`process_pixel.py` 无参旧模式只处理敌人（`SPRITE_SPECS` 与 `LEGACY_COPY` 均不含英雄），不会把平滑英雄覆盖回像素图。

### 游戏内集成与目检修正记录

1. **立绘 / 胸像 / 头像分流**：`artSet` 新增 `uiHeroes`、`avatars`、`weaponArt` 与预建白剪影缓存，经 `heroPortrait(h)` / `heroAvatar(h)` 访问。整备主立绘用 640 `heroPortrait`；左栏 4 张切换卡与 HUD 圆形裁剪头像（圆心对应胸像 UV `(0.5,0.5)`、半径 `0.467`）统一用 192 `heroAvatar` 胸像（方框切四角预期透明，圆裁完整包住面部，目检四人脸部居中无裁下巴/额冠问题）。
2. **整备立绘持械预览**：`drawSetupHeroColumn` 在 188px 立绘前手挂点（`handSocket` UV × 188）按 `188/106` 等比缩放调用 `drawHeldWeapon` 预览当前主武（`hideHeld=false`、静态角度曲线），大剑/杖等长兵允许伸入立绘框右侧开放拱廊空间，但严格限制在顶部分隔线（y=133）与姓名字（y=343）及左栏内边距之间（有测试锁死）。`desc` 四人统一改为两行纯被动说明（去掉「外观：」前缀，避免与立绘冲突），`heroAccent` 与 `keeperLighting.accent` 同步为星蓝紫 / 绯红 / 月白暖金 / 翠青玉绿四色区分。
3. **挂点 UV 实测修正**：通过 4 倍局部放大 UV 标尺卡逐张复核（修正了初版凭缩略图误读坐标），最终 `heroVisualSpecs`：
   - `handSocket`：星璃 `(0.776,0.520)`、绯月 `(0.712,0.558)`、白露 `(0.678,0.432)`、青栀 `(0.738,0.452)`（均位于前手心/指节内，握柄落在拳/掌心）。
   - `lampPos`（灯芯光晕中心）：星璃 `(0.425,0.650)`（披风内悬挂提灯玻璃罩火焰，修正了误配在腰带扣宝石上的旧值）、绯月 `(0.370,0.624)`（左腰铜风灯焰心）、白露 `(0.280,0.647)`（左提圆灯球心）、青栀 `(0.573,0.572)`（腰间青铜星盘绿灯核，修正了偏到袖口的问题）。`footV=0.91875`（四人脚底基线 588/640），立绘脚底与脚下影子中心 `at.y+17` 精确对齐。
4. **战斗光晕精简**：去掉旧像素小人时期遗留的脚底两段 28px 白色半透明 `strokeArc` 括号弧和头顶旁第二光斑（叠加在平滑立绘上像半透明罩子），改为低强度背后柔光 + 精确落在 `geom.lamp` 的小半径灯焰光晕；被动/徽章与冲刺白剪影残影同步共享 `computeHeroFrame` 脚底支点与实测 UV。
5. **刀光与刀身一体（本批次目检发现并修复的真实缺陷）**：检视新立绘战斗快照时发现旧 `drawBladeCrescent` 的等宽对称正弦剖面在部分挥砍进度（`travel<1`）下会画成两端尖细、肚子鼓在中间、脱离刀尖悬空的「金橄榄豆」，外加一圈整条细铁丝弧。现重构为：
   - **手部支点极坐标拖尾**：以掌心 `geom.hand` 为极心，刀光前缘角 `lead = weaponScreenAngle(curPose, look)`（与 `drawHeldWeapon` 共用同一角度函数），尾缘角取 `heldWeaponStrikeStartElapsed` 钳制后的 `pastElapsed = max(strikeStart, elapsed - lag)` 对应刀身角度（前摇不拖光尾，反手 step 1 与朝左挥砍方向自动正确镜像，永不从身后绕行）。
   - **径向带剖面 `swingRibbonRadii`**：`t=0`（尾尖）内外径都等于 `tipDist`（`lag` 秒前刀尖精确位置，收成针尖）；`t=1`（当前刀轴）内径 `0.86*tipDist`（落在钢刀刃身内侧）到外径 `tipDist + extend`（越出刀尖的亮刃能量边），前缘光刃与钢刀尖端物理重叠，杜绝脱节。轻刀 `extend=22`、重剑 `28`、终结 `26`。
   - **分层平滑赛璐璐色带绘制**：用池化 `ui.Path`（`sync.Pool` 复用命令切片，稳态零堆分配）做外柔光层（单层均匀 alpha，无重叠堆色）、主色层、内侧淡高光层与外缘亮刃层共 3–4 个闭合月牙多边形 `FillPath`（无梳齿状笔刷接缝），刀光层序仍在 `drawKeeper` 之上（刀光盖刃口、柄握手中）。保留月金/赤铜配色、终结月芒刻度与满月进化银金外环，所有 `hitstop` 数值与触发条件零改动。
6. **验证门禁**：
   - `TestKeeperArtAndStageText` 按 Q2 平滑赛璐璐规格重写（4 人 `hero_*` 256 安全边距、>1000 抗锯齿半透明像素、>500 色数、四角/外接框核验、`ui_*` 640、`avatar_*` 192 中心不透明、6 武器 256 与月轮空心环检测）。
   - 新增 `view_feedback_c_test.go`：立绘/胸像/武器位图与固定星璃看板娘像素级不变契约、24 组（4 人×6 武器）双侧挂点真实绘制与隐藏零像素、整备持械安全区与被动文案 ≤2 行、刀光前摇不画/刀尖贴合/不向前冲过刀尖/左右镜像对称/纯函数零分配。
   - 快照 `TestRenderSnapshots`、`TestBattleArtSnapshots` 与三张检查图（24 格持械矩阵、挥砍镜像图、整备四栏+HUD 头像图）已渲染并经 `ViewImage` 逐张目检；`docs/preview/` 本批次未改动，留待批次 D 统一全量目检后字节一致同步。
   - `py -3 design/art/build_fonts.py --check` 两个内嵌字体均为 `missing=0`；完整 `scripts/check.ps1`（gofmt、`go vet`、非 short 全量 `go test`）通过；非测试 `go build` 通过。

### 离线重建命令（仓库根目录，无需任何密钥/网络）

```powershell
# 1. 从 smooth_raw（4 人）与 pixel_raw（6 武器）重建全部 18 个平滑资产并写入 assets/
py -3 design/art/process_pixel.py --batch-c --write-assets

# 2. 可选：只输出到暂存目录（design/art/preview/batch_c）预览、不动 assets/
py -3 design/art/process_pixel.py --batch-c

# 3. 字体覆盖自检（无需重新生成字体）
py -3 design/art/build_fonts.py --check
```

如需重跑生图（不建议、会产生新费用或额度消耗）：`gen_content_art.py` 默认跳过 `pixel_raw/` 已存在文件，切勿随意加 `--force`；HTTP 200 解码错误（如缺 `data`）不可盲目重试以防重复扣费。

---

## 第九轮：美术批次 D —— 潮门遗将独立 Boss 立绘与交付预览同步

### 生图来源与防重扣记录（仅用环境变量接口，`ImageGen` 零调用）

- **模型与接口**：沿用文档 `DRAWING_API_*` 环境变量接口与 `design/art/gen_content_art.py`，模型 `gpt-image-2.6-flare`，端点主机 `717333.xyz`（`/v1/images/generations`）。本轮在 `SPECS` 新增 `tide_warden`（`raw: "raw/tide_warden_raw.png"`、`prompt_file: "prompts/tide_warden.txt"`、`sizes: ["1024x1024"]`、`transparent: True`），提示词从方案 HTML `<pre class="prompt-pre">` 原样提取（脚本比对与 HTML 文本完全一致，772 字符）。
- **单次调用一次成功**：先 `--dry-run --only tide_warden` 核对提示词并确认 `raw/tide_warden_raw.png` 原本不存在，随后仅执行一次 `py -3 design/art/gen_content_art.py --only tide_warden`（无 `--force`、脚本自带零重试/禁止 30x 重定向/HTTP 200 解码失败不重发保护）。结果 **HTTP 200，24.97s**，实返 **1254×1254 RGBA**，`alpha_min=0`，原始 PNG `sha256 = b29c72a6ed9afc5a96740bade85e0a0258eda410ccfcebee67a6c08cc820b07c`。
  - 原图：`design/art/raw/tide_warden_raw.png`；提示词：`design/art/prompts/tide_warden.txt`；成功回执：`design/art/receipts/content_tide_warden.json`（`ok: true`，无密钥）。
  - **批次 D `ImageGen` 调用次数 = 0，消耗对话生图额度 = 0**，未发生任何重试或重复扣费风险。
- **累计本轮环境变量接口统计**：批次 C 对 10 个新 key 各请求 1 次（成功 7 张：`blade`/`greatsword`/`staff`/`chakram` 4 把武器 + 3 张正比例人物直出；HTTP 200 缺 `data` 失败 3 个：`hero_xingli_gothic`、`weapon_bow`、`weapon_crossbow`），加批次 D `tide_warden` 1 次成功 → 文档环境变量接口合计 **11 次请求、8 次成功、3 次失败且 3 次失败全部零重试**。8 张成功原图中**直接采用进包 5 张**（4 把武器 + 潮门 Boss），其余 **3 张正比例人物直出未进包**（仅留档参考）；未产出的星璃立绘与弓/弩 2 把失败武器改由内置 `ImageGen` 补齐/精修（另用 `ImageGen` 单参考精修其余 3 位角色的 Q 版母版）。

### 后处理、像素审计与原画目检

- **离线后处理**：`process_pixel.py` 的 `SPRITE_SPECS` 追加 `("tide_warden", "tide_warden", 384)`，`raw_fallbacks` 增加 `"tide_warden": HERE / "raw" / "tide_warden_raw.png"`，并允许旧路径接受 `--preview-dir` 重定向（避免定点处理覆盖已跟踪的 `process_only_sheet.png`）。先输出到 `build/tide_preview` 目检，确认后执行 `py -3 design/art/process_pixel.py --only tide_warden --preview-dir build/tide_preview/review` 写入 `assets/px/tide_warden.png`（`process_sprite(src, 384)`：alpha `<18` 噪点清理 → 外接框裁切 + 6% 留白正方形居中 → **预乘 `RGBa` LANCZOS 缩放 384×384**）。
  - 运行时成品：`assets/px/tide_warden.png`（384×384 RGBA，`sha256 = 59f84d22c5693028907bcd146b173cc7d491ea439da55d19f7d40b4470602909`，与暂存目检文件逐字节一致）。
  - 像素审计：`alpha≥40` 外接框 `(37,21,347,363)`；实体底行（`alpha≥150` 且 ≥4 像素的最末行）`y=362` → **`footV = 363/384 = 0.945312`**（沿用 `enemyFootV(kindTideWarden)=0.9453` 精确吻合）；四角 `alpha=0`；连续抗锯齿半透明像素 **4796**；**青绿荧光像素 0 个（0.00%）**。
- **原画目检结论**：断角尖顶铁战盔、两侧后弯暗银海兽角、冷银哑光覆面面具两道细窄冷白目缝（非红眼）、深靛铁青鳞甲配古铜旧金边、双海兽首吞肩甲、残破银蓝战袍左肩斜披右腰且下摆撕裂浪形尖条；右手（画面左）长柄阔刃潮头战戟（刃如浪峰、冷银亮刃），左手腰前虚抬托棱角几何多面体潮汐星核（外绕两圈断口细银刻度弧），肩后竖向缺月银色半环背饰（开口朝前上方）。全身战盔至战靴与战戟尖完整入画，无地面阴影、无文字/Logo/边框，深靛与中灰底无黑白杂边。
- **三 Boss 剪影差异化验证**：将吞光魇、玄冥灯主、潮门遗将三张 384 立绘转为纯黑并排，剪影分别为**横向圆宽墨焰巨兽 / 宽袍弯钩杖冥官 / 长戟战盔半环重甲武将**，无需颜色即可一眼分辨。

### 代码绑定与表现收口

- `art.go`：`artSet` 新增 `tideWarden *ui.Bitmap`（`loadArt` 必读加载 `assets/px/tide_warden.png`）；`enemySpriteFile` 拆开 `kindXuanming → "xuanming.png"` 与 `kindTideWarden → "tide_warden.png"`，因此 `loadArt` 的 `enemyWhite` 缓存循环自动为潮门遗将建立**同源新立绘白剪影**（`fx_d_tide_warden_flash_pair.png` 实测白闪轮廓含长戟与缺月半环，不再串玄冥轮廓）。
- `render.go`：`bitmapForKind` 拆开 `case kindXuanming` 与 `case kindTideWarden`（后者返回 `a.tideWarden`，仅在 nil 时防御性回退 `xuanming`）。抽出纯函数 `enemyBaseTint(e)` 替代局部 tint 逻辑：**潮门遗将一/二阶段一律返回 `ui.Color{}`**，彻底移除旧乘法蓝染 `RGB(207,225,255)` 并跳过通用 Boss 二阶段粉染（`xuanming` 的二阶段粉染保持不变，有测试断言）。潮门 aura 由 `uiSpirit` 灵青改为冷银蓝 `RGB(156,196,240)`（避开 QTE 灵青），常态 bob 收敛为 1.5px（`scaleY` 振幅 0.012）让重甲战靴稳稳踩在影子中心，二阶段与蓄力时另有战术星弧提示。
- `render_stage5.go`：新增纯函数 `tideWardenCrownVisible(e)`（仅 `e.kind == kindTideWarden && (e.phase >= 2 || e.action == actTideWindup)` 为真）；`drawTideCrown` 配色改为冷银蓝（常态 `RGB(166,204,248)`、二阶段 `RGB(132,190,250)`），不再使用 `uiSpirit`。所有潮门 AI 数值、伤害、引信、弹体与 `hitstop` 均未改动。
- 自动生效路径：`g.enemyBitmap` 被夜行图鉴（列表 40px 圆标与详情 104px 肖像，含未遭遇时的暗剪影染色）与训练场目标卡/双首连战图引用，绑定拆分后这些路径对 `kindTideWarden` 自动使用新立绘（已渲染图鉴潮门遗将已解锁详情目检通过：立绘清晰、称号与 1080 HP 属性无误）。
- **范围边界如实说明（不借美术批次偷改玩法池）**：训练场 `practiceEnemyKinds` 仍是固定的 4×2 = 8 项精选靶单（`practiceEnemyRect` 第 9 项会落到 y=506..608 压住 y=570 的「进入训练场」按钮，故未硬塞）；`endlessBossKind` 在无尽逢五波仍交替 `kindBoss`/`kindXuanming`；`bossRushKinds` 仍为吞光魇→玄冥。方案 HTML 中关于「训练场选择详情 / 无尽逢五波潮门」的预期描述属于早期设想，本批次按用户「只改立绘与打击表现、不改平衡」口径保持玩法列表原样，并在 HTML 交付记录中显式标注此差异。

### 目检与交付快照同步记录

- 归档的美术审查图（存于 `design/art/preview/batch_d/`）：`fx_d_three_boss_lineup.png`（三 Boss 在第五关地面实战立绘与 104px/64px 图标对照）、`fx_d_tide_warden_phase_compare.png`（一阶段常态无头顶星弧 vs 二阶段战术星弧）、`fx_d_tide_warden_flash_pair.png`（常态无蓝染立绘 vs 潮门独立白剪影命中闪）。
- **`docs/preview/` 全量同步**：设置 `NIGHTKEEPER_SNAPSHOT_DIR` 到临时目录运行 `TestRenderSnapshots`、`TestBatch4RenderSnapshots`、`TestBatch5RenderSnapshots`、`TestBatch6RenderSnapshots` 及 `TestBattleArtSnapshots`（全部通过），30 张 `docs/preview/` 目标图先拼成 3 张联络表 `ViewImage` 全量目检，关键图（标题、两幅整备、第五关潮门、选印、Boss 战、QTE 对照等）另单张放大目检，确认无立绘穿帮、挂点错位、脚底离影或头像裁切问题后，按映射用 Python `shutil.copyfile` **字节一致复制**（并逐文件断言复制后与源字节完全相等）：
  - 23 张同名复制；7 张历史别名映射：`setup_alt.png`←`setup.png`、`battle_boss.png`←`stage3_boss.png`、`battle_caster.png`←`staff_battle.png`、`battle_chakram.png`←`chakram_battle.png`、`qte_dodge.png`←`battle_qte.png`、`qte_dodge_reduced.png`←`battle_qte_reduced.png`、`upgrade.png`←`upgrade_lv3_reroll.png`（与 `README.md` 第 363 行公开映射一致）。
  - 结果：**30/30 文件 SHA256 与旧版本不同**（四英雄战斗精灵/立绘/HUD 胸像、标题星璃新立绘、背景/受击/震屏表现升级，连纯覆层截图因底层背景含新标题立绘或新配装立绘而全部产生差异），**0 个新增文件、0 个删除文件**，`README.md` 全部 `docs/preview/*.png` 链接仍存在且指向有效文件。`small_*.png` 只留在临时输出目录，不写入 `docs/preview/`。
- **门禁**：`go vet ./...`、非测试 `go build`、字体 `py -3 design/art/build_fonts.py --check`（0 缺失）与全量 `.\scripts\check.ps1` 均通过，并使用 `go test -count=1 ./...` 做无缓存全量复验。`build.ps1` 更新 `build/NightKeeper.exe`，按用户要求只做本地 Conventional Commit（不 push、不 `--amend`、不 `--no-verify`）。

### 离线重建命令（立绘后处理部分，无需密钥）

```powershell
# 若已有 raw/tide_warden_raw.png 与 receipts 回执（切勿 --force 重发生图），离线重建 384 Boss 贴图：
py -3 design/art/process_pixel.py --only tide_warden
```
