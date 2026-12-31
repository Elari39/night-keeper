#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""Generate Night Keeper new content art (enemies, boss, stage background).

Reads credentials ONLY from environment (process env first, then Windows User
registry HKCU\\Environment as fallback) using variable names:
    DRAWING_API_URL     image generation endpoint (OpenAI-compatible /images/generations)
    DRAWING_API_KEY     bearer key (NEVER printed, logged or written to receipts)
    DRAWING_API_MODEL   optional model override; whitelist: gpt-image-2.6-flare (default),
                        gpt-image-2.6-sunburst

Cost & billing safety rules (enforced in code):
  1. NEVER auto-retries on network timeout, connection reset, URLError, HTTP 429
     or HTTP 5xx. Any such failure writes a sanitized failure receipt and exits
     non-zero immediately so no duplicate paid generation can happen blindly.
  2. Only a narrow parameter fallback is allowed: HTTP 400 whose message
     explicitly mentions size for a non-transparent background ("1536x1024" ->
     "1024x1024"), at most once. Transparent sprites NEVER fall back to opaque.
  3. Raw images that already exist with a successful receipt are skipped by
     default; pass --force (with --only) to regenerate explicitly.
  4. Receipts record endpoint_host (hostname only) and never store full signed
     download URLs or keys.

Usage:
    python design/art/gen_content_art.py --only bellpriest,candlepuppet --dry-run
    python design/art/gen_content_art.py --only bellpriest,candlepuppet
"""
from __future__ import annotations

import argparse
import base64
import hashlib
import io
import json
import os
import sys
import time
import urllib.error
import urllib.parse
import urllib.request
from datetime import datetime, timezone
from pathlib import Path

from PIL import Image

if sys.platform == "win32":
    import winreg
else:
    winreg = None

HERE = Path(__file__).resolve().parent
ROOT = HERE.parent.parent
RECEIPT_DIR = HERE / "receipts"

ALLOWED_MODELS = {"gpt-image-2.6-flare", "gpt-image-2.6-sunburst"}
DEFAULT_MODEL = "gpt-image-2.6-flare"
BROWSER_UA = (
    "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 "
    "(KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"
)

PIXEL_STYLE = (
    "16-bit 像素风游戏怪物立绘，单人，全身完整入画。干净的硬边像素块，清晰的阶梯像素轮廓，"
    "有限调色板，16-bit 复古东方志怪 RPG 怪物立绘质感，深色描边外轮廓，不要平滑渐变，不要抗锯齿，"
    "轮廓清楚不散边，缩小到48像素时剪影依然一眼可辨。"
)
PIXEL_TAIL = (
    "纯透明背景 PNG：isolated on transparent background, real alpha channel, no background, no shadow, "
    "no ground, no checkerboard。主体完整居中，占画面约 80% 大小，四周留出约 10% 空白边距避免裁切。"
    "画面中绝对不能出现任何文字、汉字、字母、数字、符咒文字、牌匾字、印章、签名、Logo、水印、UI、边框。"
    "No text, no letters, no numbers, no calligraphy, no seal script, no logo, no watermark, no frame, no shadow."
)
PAINTED_BOSS_STYLE = (
    "东方志怪绘本风格的原创 Boss 游戏立绘，手绘水彩质感叠加厚涂笔触与宣纸肌理，清晰粗犷外轮廓，"
    "极具压迫感与仪式感，适合作为终局巨型首领的 2D 动作游戏立绘。"
)
PAINTED_BOSS_TAIL = (
    "整体轮廓宽大完整，全身从冠顶到袍摆与法器都在画面内，居中，不裁切，占画面约 82%，四周留空白边距；"
    "墨焰与飘带边缘清楚不散成乱烟。纯透明背景：isolated on transparent background, real alpha channel, "
    "no background, no shadow, no ground, no checkerboard。"
    "画面中绝对不能出现任何文字、汉字、字母、数字、印章、签名、Logo、UI、水印、边框、底座。"
    "No text, no letters, no numbers, no logo, no watermark, no frame, no checkerboard, no shadow."
)
BG_STYLE = (
    "东方志怪绘本风格的游戏关卡背景原画，手绘水墨与厚涂质感，深邃靛蓝、墨青与青灰色夜色为主色调，"
    "暖琥珀灯火点缀，克制古雅，不霓虹不赛博，氛围幽暗而层次清晰。"
)

SPECS = {
    "hero_xingli": {
        "kind": "sprite",
        "size": 256,
        "sizes": ["1024x1024"],
        "transparent": True,
        "raw": "pixel_raw/hero_xingli.png",
        "prompt_file": "pixel_prompts/hero_xingli.txt",
        "prompt": (
            "游戏角色立绘，原创 Q 版女性暗夜骑士「星璃」，独自一人，完整全身，二点五头身，稍向画面右侧转身，"
            "坚定又可爱的神情，大而明亮的冰蓝眼睛。蓬松的银灰色齐肩层次短发，发梢微卷，头顶斜戴一枚醒目的金色弯月小冠，"
            "额侧一点蓝色星形宝石。墨黑轻甲配旧金镶边护肩和短靴，蓝黑星纹披风向画面左侧展开，翻出暗酒红内衬，"
            "胸口一颗小巧四芒星搭扣，画面右侧的手提起一盏大而明亮的琥珀色六角提灯，金属提环和灯笼完整可见，"
            "灯与身体之间有负空间，另一只手自然垂在腰侧，双脚分开站稳。无武器，无外置光效。"
            "高精度日系幻想游戏 Q 版手绘插画，细腻赛璐璐分块上色，干净深色外描线，清晰完整的剪影，银发反射冷月光，"
            "灯火轻暖地照亮脸颊和护甲。清楚的大色块，便于缩小为像素精灵，无繁杂细碎装饰。"
            + PIXEL_TAIL
        ),
    },
    "bellpriest": {
        "kind": "sprite",
        "size": 256,
        "sizes": ["1024x1024"],
        "transparent": True,
        "raw": "pixel_raw/bellpriest.png",
        "prompt_file": "pixel_prompts/bellpriest.txt",
        "prompt": (
            PIXEL_STYLE
            + "怪物名称概念「鸣铃祭司」，男性枯瘦妖僧祭司剪影：身形微驼修长，穿古铜土黄与暗朱红色宽袖破袈裟，"
            "肩部披着褪色深褐破蓑衣，头戴一口有裂纹的小铜钟形僧帽，脸上是暗金铜面罩只露两点暖红眼芒；"
            "双手高举一柄系着暗红绸带的青铜大摇铃（铃铛体积醒目，占身体高度约三分之一，是全身最显眼的视觉符号），"
            "铃身刻有几道简洁几何回纹凹槽（纯几何纹样，绝对不是文字），铃口周围环绕两圈暖金色声波弧线。"
            "配色严格限定为古铜金、土黄、暗朱红、深褐与极少量墨紫，绝对不出现青色、青蓝色或碧绿色主光。"
            "身体朝正前方略偏左站立，双脚稳稳落地但脚下不画地面阴影。"
            + PIXEL_TAIL
        ),
    },
    "candlepuppet": {
        "kind": "sprite",
        "size": 256,
        "sizes": ["1024x1024"],
        "transparent": True,
        "raw": "pixel_raw/candlepuppet.png",
        "prompt_file": "pixel_prompts/candlepuppet.txt",
        "prompt": (
            PIXEL_STYLE
            + "怪物名称概念「阴烛傀」，一具惨白蜡泪凝成的瘦长傀儡怪物：身体细长关节分明像木偶，头颅是一颗融化的"
            "白色蜡泪球，脸部裂开一道狰狞细缝透出橙红火光（没有眼睛只有两道暗色细缝），头顶正中央插着一根燃烧的大红烛，"
            "火苗为明亮暖橙金色；双肩与后背斜插着数根高低错落的白蜡烛，蜡泪顺着肩膀流淌凝固成滴状垂挂；"
            "胸腔敞开一个菱形裂口，里面燃烧着一颗暖橙色烛火核心，细瘦双手微微张开向两侧垂落，指尖滴落蜡油。"
            "配色以蜡白、骨白、暖橙、烛火金黄、大红烛朱红与深褐阴影为主，绝对不出现青色或蓝色主光。"
            "滑稽诡异又危险，正面略侧全身完整，脚下不画地面。"
            + PIXEL_TAIL
        ),
    },
    "xuanming": {
        "kind": "boss",
        "size": 384,
        "sizes": ["1024x1024"],
        "transparent": True,
        "raw": "raw/xuanming_raw.png",
        "prompt_file": "prompts/xuanming.txt",
        "prompt": (
            PAINTED_BOSS_STYLE
            + "角色：玄冥灯主，执掌永夜灯冢的冥官灯主（人形枭雄而非野兽），与「吞光魇」的巨兽弯角巨口造型截然不同。"
            "身形高大挺拔而宽袍厚袖，正面略侧、威压沉稳：头戴层叠玄铁灯盏形高冠，冠角挑起几枚细小残破铜铃；"
            "面容冷峻覆在苍白冥面具下，双目为细长的暖金火线；身穿深墨紫与玄黑色的层叠宽袖冥官长袍，衣缘滚着哑光暗金几何边纹，"
            "肩后展开两轮墨紫与暗金交织的环形灯焰背光（像背后悬浮的漆黑日轮外沿镶金火）；"
            "左手在胸前平托一盏倒置的方形黑金古灯，灯内跃动着紫金色火焰与明亮暖金灯芯，右手负于身后握着一柄暗金灯钩长杖斜立身侧。"
            "配色以玄黑、深紫、墨紫为主，辅以浓郁鎏金与琥珀金火（金色面积明显大于紫色，绝不以青色为主色），冷暖对比威严神秘。"
            + PAINTED_BOSS_TAIL
        ),
    },
    "bg_stage4": {
        "kind": "background",
        "sizes": ["1536x1024", "1024x1024"],
        "transparent": False,
        "raw": "raw/bg_stage4_raw.png",
        "prompt_file": "prompts/bg_stage4.txt",
        "prompt": (
            BG_STYLE
            + "主题「永夜灯冢」关卡战斗场地全景俯视略斜（约 30 度俯视视角的 2D 动作游戏竞技场地面）："
            "地底古老石窟中央的一座圆形/椭圆形残破青灰色石板广场，石板缝隙有岁月苔痕与细微裂纹，整体纹理平整、低对比、安静，"
            "方便玩家看清角色、敌方弹幕与脚下预警圈。广场四周外圈环绕层叠的古代石灯冢、半埋的无字石灯龛与残破石柱剪影，"
            "外圈石龛内只有零星极克制、不刺眼的微弱暖橙色余烬光点，广场中央与内圈约 70% 区域保持干净空旷、细节稀疏，"
            "绝对没有大火盆、没有强烈光源、没有高对比涂鸦或符阵图案（符阵干扰玩家预警圈）。"
            "构图重点集中在画面中央横向安全带（垂直方向约 25% 到 75% 之间），上下边缘自然延伸为幽暗石窟岩壁与薄雾，便于裁成 16:9 横幅。"
            "画面中绝对不能出现任何人物、人影、怪物、动物、船只，也不能出现任何文字、汉字、字母、数字、碑文刻字、印章、Logo、水印、UI、血条或边框。"
            "No text, no letters, no numbers, no inscriptions, no people, no monsters, no UI, no watermark, no frame."
        ),
    },
    "hero_xingli_gothic": {
        "kind": "sprite",
        "size": 256,
        "sizes": ["1024x1024"],
        "transparent": True,
        "raw": "pixel_raw/hero_xingli_gothic.png",
        "prompt_file": "pixel_prompts/hero_xingli_gothic.txt",
        "prompt": "游戏角色立绘，原创 Q 版女性暗夜骑士「星璃」，独自一人，完整全身，约 2.7 头身，高精度日系幻想游戏手绘插画，细腻赛璐璐分块上色，干净深紫黑色外描线（外轮廓粗、内部线细一半），清楚的大色块与利落色阶阴影，无繁杂细碎装饰。她稍向画面右侧转身，头略朝镜头回转，神情坚定又可爱，大而明亮的冰蓝色眼睛完全睁开，虹膜清澈有高光点、深黑上睫毛清晰，眉毛微扬显认真，嘴角轻抿带浅浅微笑。蓬松的银灰色齐肩层次短发，发梢微卷，头顶斜戴一枚醒目的金色弯月小冠（冠底有细黑发箍），额侧一枚蓝色四芒星宝石带小巧旧金托座。墨黑轻甲配旧金镶边护肩、门襟金线与黑色甲片短裙，胸口一颗四芒星金搭扣，左右护膝与长靴金饰对称。蓝黑色星纹披风自双肩向左后方扬起，翻出约三成暗酒红内衬，披风下摆为利落斜切双折角，内缘只有简洁金色细线与三颗四芒星纹，右肩领口点缀一枚小巧幽蓝珐琅蓝蝶形金属徽记。双手分工严格固定：画面左侧靠后的手提一盏大而明亮的琥珀色六角提灯自然垂在腰外侧，金属提环与六角灯笼完整可见，灯与身体及披风之间留出干净的透明负空间；画面右侧向前的手为空手半握拳，手腕位于腰前侧略靠外，拳头周围留出干净空白不遮挡身体，不拿任何武器或道具。双脚一前一后自然分开稳稳站在同一地面高度。冷银蓝月光从左上方照亮银发顶面与左肩甲外沿，后手提灯的暖琥珀光轻轻照亮靠近灯一侧的脸颊、下颌与袖口金边，金属肩甲有窄而亮的条状高光，披风布料为哑光色块。主体完整居中，双脚底位于画面高度约 90% 处，四周留约 8% 透明边距。纯透明背景 PNG：isolated on transparent background, real alpha channel, no background, no shadow, no ground, no checkerboard。画面中绝对不能出现任何文字、汉字、字母、数字、符咒文字、印章、签名、Logo、水印、UI、边框。No text, no letters, no numbers, no calligraphy, no seal script, no logo, no watermark, no frame, no shadow.",
    },
    "hero_feiyue_gothic": {
        "kind": "sprite",
        "size": 256,
        "sizes": ["1024x1024"],
        "transparent": True,
        "raw": "pixel_raw/hero_feiyue_gothic.png",
        "prompt_file": "pixel_prompts/hero_feiyue_gothic.txt",
        "prompt": "游戏角色立绘，原创国风暗夜奇幻少女「绯月」，称号赤羽夜行者，独自一人，完整全身，约 2.7 头身，高精度日系幻想游戏手绘插画，细腻赛璐璐分块上色，干净深紫黑色外描线（外轮廓粗、内部线细一半），清楚的大色块与利落色阶阴影，无繁杂细碎装饰。绯红色锐利上挑眼睛，清澈高光，眉峰利落英气，神情冷静自信略带锋芒，黑色长发束成一束醒目的高马尾向身后甩起，马尾根部系红发带并插着三根醒目的朱红赤色羽毛。身穿深玄色交领劲装短衣与暗红轻甲护肩，手腕戴暗红皮质护腕配小铜扣，腰束红绳腰带挂一枚小巧赤羽金坠，肩头一条鲜红短围巾向身后飘起但长度只到腰际，下身暗红前短后长斜裁甲裙配旧金细边，黑色金属护膝长靴。一把带暗红柄绳的短刀已经入鞘佩在后腰，双手均不拿刀。双手分工严格固定：画面右侧向前的手为空手半握拳，手腕位于腰前侧略靠外，拳头周围留出干净空白不遮挡身体；画面左侧靠后的手自然微曲收于腰侧，不拿任何武器。左腰带上悬挂一盏只有手掌大小、带红流苏的小巧六角铜风灯，内有一点暗红火苗。姿态为双脚一前一后弓步蓄势、双脚稳稳站在同一地面高度，身体重心微沉前倾像随时要闪步出击，但绝不是单脚抬起跳跃。配色严格限定为深玄黑、暗红、朱红、旧金铜色与少量冷蓝月光高光，不出现青色荧光。冷月光从左上方勾勒黑发与左肩轮廓，赤红暖光轻染红围巾边缘与侧脸，皮衣哑光、铜扣细亮高光。主体完整居中，脚底位于画面高度约 90% 处，四周留约 8% 透明边距。纯透明背景 PNG：isolated on transparent background, real alpha channel, no background, no shadow, no ground, no checkerboard。画面中绝对不能出现任何文字、汉字、字母、数字、符咒文字、印章、签名、Logo、水印、UI、边框。No text, no letters, no numbers, no calligraphy, no seal script, no logo, no watermark, no frame, no shadow.",
    },
    "hero_bailu_gothic": {
        "kind": "sprite",
        "size": 256,
        "sizes": ["1024x1024"],
        "transparent": True,
        "raw": "pixel_raw/hero_bailu_gothic.png",
        "prompt_file": "pixel_prompts/hero_bailu_gothic.txt",
        "prompt": "游戏角色立绘，原创国风奇幻守夜少女「白露」，称号守月灯官，独自一人，完整全身，约 2.7 头身（头身比例偏可爱 Q 版，脸部圆润不要窄长成熟脸），高精度日系幻想游戏手绘插画，细腻赛璐璐分块上色，干净深紫黑色外描线（外轮廓粗、内部线细一半），清楚的大色块与柔和色阶阴影，无繁杂细碎装饰。温柔的琥珀金色圆润大眼睛，清澈有高光点、睫毛柔和，浅淡眉毛，神情沉静温柔而坚定，嘴角浅浅微笑。银白色长发编成一条清晰分节的大粗辫垂在画面左侧肩前至胸前，辫尾系金绳与小流苏，发间别着一枚醒目的金色羽毛饰物。身穿米白与浅赭色右衽交领长衣，领口内外两层缘边清晰，胸前一枚金色弯月形小胸扣，外披灰蓝色长斗篷至小腿中段，袖口有简洁清晰的三大朵金色云纹，腰束灰蓝色织带配小玉佩，米白裙摆下缘一圈简洁金云纹。双手分工严格固定：画面左侧靠后的手提一盏精致的圆月形宫灯（米白绢面灯罩带金线云纹、圆形顶盖小珠与底部金红流苏）垂在腰外侧，灯与身体及斗篷之间留出干净的透明负空间；画面右侧向前的手为空手半握拳，手腕位于腰前侧略靠外，拳头周围留出干净空白，不拿任何武器。双脚自然开立稳稳站在同一地面高度，不踮脚悬浮。配色为米白、浅赭、灰蓝、银白与柔和暖金，严格避开青蓝荧光色。左上方冷月白光照亮银发顶面与斗篷肩线，圆月宫灯的暖光自下而上轻暖照亮袖口内沿与下颌，衣料暗部带淡紫灰色不死白，金饰为细窄金属高光。主体完整居中，脚底位于画面高度约 90% 处，四周留约 8% 透明边距。纯透明背景 PNG：isolated on transparent background, real alpha channel, no background, no shadow, no ground, no checkerboard。画面中绝对不能出现任何文字、汉字、字母、数字、符咒文字、印章、签名、Logo、水印、UI、边框。No text, no letters, no numbers, no calligraphy, no seal script, no logo, no watermark, no frame, no shadow.",
    },
    "hero_qingzhi_gothic": {
        "kind": "sprite",
        "size": 256,
        "sizes": ["1024x1024"],
        "transparent": True,
        "raw": "pixel_raw/hero_qingzhi_gothic.png",
        "prompt_file": "pixel_prompts/hero_qingzhi_gothic.txt",
        "prompt": "游戏角色立绘，原创国风奇幻术士少女「青栀」，称号青灯术士，独自一人，完整全身，约 2.7 头身，高精度日系幻想游戏手绘插画，细腻赛璐璐分块上色，干净深紫黑色外描线（外轮廓粗、内部线细一半），清楚的大色块与柔和色阶阴影，无繁杂细碎装饰。灵动的翠绿色杏眼，圆润清澈有星点高光，弯眉舒展，神情聪慧好奇、嘴角轻扬。墨绿色长发盘成对称精致的两个环形双髻，发间只别一朵清晰醒目的五瓣白栀子花与青玉珠小坠，墨绿发丝带柔和青绿高光带。身穿青绿色与月白色搭配的交领短袄配宽袖（宽袖有青绿宽边收口与月白内袖，袖口只有少量简洁几何星点纹），腰束深青细腰带，下身为月白色长裙配正中一片青绿色裙门与简洁金绿下摆边。腰间一侧悬挂一枚小巧的青铜星盘形镂空腰灯，直径不超过肩宽三分之一，盘面只有同心圆和纯几何刻度线，绝对没有文字，内嵌一点温润的青绿色灯火，并垂一缕短青丝绦。双手分工严格固定：画面右侧向前的手为空手半握拳，手腕位于腰前侧略靠外，拳头周围留出干净空白，不拿任何法器、星盘或光球；画面左侧靠后的手在腰侧自然竖起两指结简洁指诀，五指清楚不畸形，掌心周围不出现漂浮的大光球，身体四周也不漂浮大片星火或水滴。双脚一前一后自然站立，裙摆下一双小靴清楚落地在同一地面高度，绝不双脚悬空漂浮。配色为深墨绿、竹青绿、月白、古青铜与少量暖金灯芯，严格避开青蓝荧光色。左上冷月光照亮双髻与左袖顶面，腰间青玉灯火极轻地映照袖口内沿，布料柔和哑光、缎面裙门有窄长亮折痕。主体完整居中，脚底位于画面高度约 90% 处，四周留约 8% 透明边距。纯透明背景 PNG：isolated on transparent background, real alpha channel, no background, no shadow, no ground, no checkerboard。画面中绝对不能出现任何文字、汉字、字母、数字、符咒文字、印章、签名、Logo、水印、UI、边框。No text, no letters, no numbers, no calligraphy, no seal script, no logo, no watermark, no frame, no shadow.",
    },
    "weapon_blade": {
        "kind": "weapon",
        "size": 256,
        "sizes": ["1024x1024"],
        "transparent": True,
        "raw": "pixel_raw/weapon_blade.png",
        "prompt_file": "pixel_prompts/weapon_blade.txt",
        "prompt": "高精度日系幻想游戏武器设定插画，细腻赛璐璐分块上色与利落色阶阴影，干净深紫黑色外描线，金属窄条状高光，非像素风，无像素块锯齿。一柄东方幻想风格的细长弯刃残月刀，刀身修长银白微弯如新弦月，刃口有金色细亮线，小巧圆形旧金护手镡，深黑缠柄带金色菱形柄饰，无刀鞘。整把刀严格沿水平方向伸直，刀尖朝正右方（+X），刀柄在左端。纯透明背景 PNG：isolated on transparent background, real alpha channel, no background, no shadow, no ground, no checkerboard。主体完整居中，四周留出约 8% 空白边距避免裁切。画面中绝对不能出现任何文字、汉字、字母、数字、符咒文字、牌匾字、印章、签名、Logo、水印、UI、边框。No text, no letters, no numbers, no calligraphy, no seal script, no logo, no watermark, no frame, no shadow.",
    },
    "weapon_greatsword": {
        "kind": "weapon",
        "size": 256,
        "sizes": ["1024x1024"],
        "transparent": True,
        "raw": "pixel_raw/weapon_greatsword.png",
        "prompt_file": "pixel_prompts/weapon_greatsword.txt",
        "prompt": "高精度日系幻想游戏武器设定插画，细腻赛璐璐分块上色与利落色阶阴影，干净深紫黑色外描线，金属窄条状高光，非像素风，无像素块锯齿。一柄厚重威严的东方幻想双手镇岳大剑，阔背厚刃，深玄铁灰色剑身带一条旧金色山形脊纹，剑身宽大沉重，剑格如厚重山门横木配古铜纹饰，方形山印剑首。整把大剑严格沿水平方向伸直，剑尖朝正右方（+X），握柄剑首在左端。纯透明背景 PNG：isolated on transparent background, real alpha channel, no background, no shadow, no ground, no checkerboard。主体完整居中，四周留出约 8% 空白边距避免裁切。画面中绝对不能出现任何文字、汉字、字母、数字、符咒文字、牌匾字、印章、签名、Logo、水印、UI、边框。No text, no letters, no numbers, no calligraphy, no seal script, no logo, no watermark, no frame, no shadow.",
    },
    "weapon_bow": {
        "kind": "weapon",
        "size": 256,
        "sizes": ["1024x1024"],
        "transparent": True,
        "raw": "pixel_raw/weapon_bow.png",
        "prompt_file": "pixel_prompts/weapon_bow.txt",
        "prompt": "高精度日系幻想游戏武器设定插画，细腻赛璐璐分块上色与利落色阶阴影，干净深紫黑色外描线，金属窄条状高光，非像素风，无像素块锯齿。一把轻巧的东方幻想反曲长弓，青竹与浅金缠纹弓臂优雅弯曲，弓弦细亮，上下弓梢各挂一枚小巧银色风铃（纯圆铃无字），竖直对称构图，弓的握把在正中间，上下弓臂分别朝正上方与正下方展开，弓弦在左侧，搭箭方向朝正右方（+X），配一根搭在弦上的银青箭矢。纯透明背景 PNG：isolated on transparent background, real alpha channel, no background, no shadow, no ground, no checkerboard。主体完整居中，四周留出约 8% 空白边距避免裁切。画面中绝对不能出现任何文字、汉字、字母、数字、符咒文字、牌匾字、印章、签名、Logo、水印、UI、边框。No text, no letters, no numbers, no calligraphy, no seal script, no logo, no watermark, no frame, no shadow.",
    },
    "weapon_crossbow": {
        "kind": "weapon",
        "size": 256,
        "sizes": ["1024x1024"],
        "transparent": True,
        "raw": "pixel_raw/weapon_crossbow.png",
        "prompt_file": "pixel_prompts/weapon_crossbow.txt",
        "prompt": "高精度日系幻想游戏武器设定插画，细腻赛璐璐分块上色与利落色阶阴影，干净深紫黑色外描线，金属窄条状高光，非像素风，无像素块锯齿。一把重型东方幻想军用十字弩，深色铁木弩身与青铜色机括盒结构清晰，宽而厚的金属弩臂向上与向下两侧展开，粗弦绷紧，弩槽内压着一支宽刃金属弩矢指向正右方（+X），弩身水平伸直。纯透明背景 PNG：isolated on transparent background, real alpha channel, no background, no shadow, no ground, no checkerboard。主体完整居中，四周留出约 8% 空白边距避免裁切。画面中绝对不能出现任何文字、汉字、字母、数字、符咒文字、牌匾字、印章、签名、Logo、水印、UI、边框。No text, no letters, no numbers, no calligraphy, no seal script, no logo, no watermark, no frame, no shadow.",
    },
    "weapon_staff": {
        "kind": "weapon",
        "size": 256,
        "sizes": ["1024x1024"],
        "transparent": True,
        "raw": "pixel_raw/weapon_staff.png",
        "prompt_file": "pixel_prompts/weapon_staff.txt",
        "prompt": "高精度日系幻想游戏武器设定插画，细腻赛璐璐分块上色与利落色阶阴影，干净深紫黑色外描线，金属窄条状高光，非像素风，无像素块锯齿。一柄修长优雅的东方幻想星火法杖，深胡桃木杖身缠绕细旧金线，杖首是四爪镂空金色托座捧着一颗明亮的紫金星晶（菱形多面体，紫边金心），星晶外围有一圈极细的金色几何环，杖尾为小铜锥。整根法杖严格沿水平方向伸直，杖首星晶在正右端（+X），杖尾在左端，杖杆水平通过画面正中。纯透明背景 PNG：isolated on transparent background, real alpha channel, no background, no shadow, no ground, no checkerboard。主体完整居中，四周留出约 8% 空白边距避免裁切。画面中绝对不能出现任何文字、汉字、字母、数字、符咒文字、牌匾字、印章、签名、Logo、水印、UI、边框。No text, no letters, no numbers, no calligraphy, no seal script, no logo, no watermark, no frame, no shadow.",
    },
    "weapon_chakram": {
        "kind": "weapon",
        "size": 256,
        "sizes": ["1024x1024"],
        "transparent": True,
        "raw": "pixel_raw/weapon_chakram.png",
        "prompt_file": "pixel_prompts/weapon_chakram.txt",
        "prompt": "高精度日系幻想游戏武器设定插画，细腻赛璐璐分块上色与利落色阶阴影，干净深紫黑色外描线，金属窄条状高光，非像素风，无像素块锯齿。一枚东方幻想回旋月轮武器，银白色与月金色相间的金属圆环刃盘，外缘锋利明亮，圆环有一处新月形优雅缺口，中央有深色雕花握柄环，整体正对镜头呈正圆形平面图案，圆环中心位于画面几何中心。纯透明背景 PNG：isolated on transparent background, real alpha channel, no background, no shadow, no ground, no checkerboard。主体完整居中，四周留出约 8% 空白边距避免裁切。画面中绝对不能出现任何文字、汉字、字母、数字、符咒文字、牌匾字、印章、签名、Logo、水印、UI、边框。No text, no letters, no numbers, no calligraphy, no seal script, no logo, no watermark, no frame, no shadow.",
    },
    "tide_warden": {
        "kind": "boss",
        "size": 384,
        "sizes": ["1024x1024"],
        "transparent": True,
        "raw": "raw/tide_warden_raw.png",
        "prompt_file": "prompts/tide_warden.txt",
        "prompt": "东方志怪绘本风格的原创 Boss 游戏立绘，手绘水彩质感叠加厚涂笔触与细腻宣纸肌理，清晰粗犷的深墨蓝外轮廓，极具压迫感与终局仪式感，适合作为 2D 动作游戏最终首领的全身立绘。角色为「潮门遗将」，一位魁梧高大的人形潮汐战将，完全不是文官也不是软体巨兽。他头戴断裂的尖顶铁战盔，两侧一对向后弯曲的暗银海兽角，脸部戴着冷银色哑光覆面铁面具，面具眼孔只透出两道细窄的冷白色目缝。身穿深靛铁青色层叠重甲，双肩是凶猛的海兽首吞肩甲，配古铜旧金镶边，左肩斜披一件残破银蓝色战袍斜过身体，下摆撕裂成几道潮浪形尖角。右手单手握持一柄醒目的长柄阔刃潮头战戟，戟刃如翻涌浪峰，刃口泛冷银白光芒，长柄从身体侧旁斜伸向上，轮廓清晰；左手在腰前虚抬，掌心上方悬浮一枚拳头大小的棱角潮汐星核，星核外环绕两圈断开的细银几何刻度弧。肩背之后立着一枚竖向缺月形银色半环背饰，开口朝向前上方。整体配色严格限定为深靛蓝、铁甲蓝灰、月白冷银、少量银蓝冷光与古铜旧金，绝不出现青色、青绿色或碧绿色荧光，也不出现大面积粉红紫光。全身完整从战盔顶到战靴与战戟尖都在画面内，居中，占画面约 82%，四周留透明空白边距，不裁切，脚下不画地面阴影。墨焰与战袍边缘清晰不散成乱烟。纯透明背景：isolated on transparent background, real alpha channel, no background, no shadow, no ground, no checkerboard。画面中绝对不能出现任何文字、汉字、字母、数字、符咒文字、印章、签名、Logo、UI、水印、边框、底座。No text, no letters, no numbers, no logo, no watermark, no frame, no checkerboard, no shadow.",
    },
}


def lookup_secret(name: str) -> str:
    val = (os.environ.get(name) or "").strip()
    if val:
        return val
    if winreg is not None:
        try:
            with winreg.OpenKey(winreg.HKEY_CURRENT_USER, "Environment") as key:
                v, _ = winreg.QueryValueEx(key, name)
                if isinstance(v, str):
                    return v.strip()
        except FileNotFoundError:
            pass
        except OSError:
            pass
    return ""


def sanitize(text: str, api_key: str = "") -> str:
    t = str(text)
    if api_key:
        t = t.replace(api_key, "***REDACTED***")
    return t[:300]


def endpoint_host(endpoint: str) -> str:
    try:
        return urllib.parse.urlparse(endpoint).netloc or "unknown-host"
    except Exception:
        return "unknown-host"


def normalize_endpoint(raw_url: str) -> str:
    """Accept a full generations URL, a `/v1` base URL, `/v1/` or a bare origin.

    DRAWING_API_URL in user config is the base root (`.../v1`); OpenAI-compatible
    image endpoints live at `<base>/images/generations`.
    """
    u = raw_url.strip().rstrip("/")
    low_path = urllib.parse.urlsplit(u).path.lower()
    if low_path == "" or low_path == "/v1":
        return u + "/images/generations" if low_path == "/v1" else u + "/v1/images/generations"
    return u


class _NoRedirectHandler(urllib.request.HTTPRedirectHandler):
    """Never silently re-POST prompts/credentials to a redirect target."""

    def redirect_request(self, req, fp, code, msg, headers, newurl):
        return None


_OPENER = urllib.request.build_opener(_NoRedirectHandler())


def http_post_once(endpoint: str, api_key: str, payload: dict, timeout: int = 300):
    body = json.dumps(payload).encode("utf-8")
    req = urllib.request.Request(
        endpoint,
        data=body,
        method="POST",
        headers={
            "Authorization": f"Bearer {api_key}",
            "Content-Type": "application/json",
            "Accept": "application/json",
            "User-Agent": BROWSER_UA,
        },
    )
    try:
        with _OPENER.open(req, timeout=timeout) as resp:
            return resp.status, resp.read().decode("utf-8", errors="replace"), None
    except urllib.error.HTTPError as exc:
        # HTTP error status received from server: deterministic response, not a timeout.
        raw = exc.read().decode("utf-8", errors="replace")
        return exc.code, raw, None
    except Exception as exc:  # timeout / reset / URLError: DO NOT RETRY
        return 0, "", exc


def download_image_once(url: str, timeout: int = 180) -> bytes:
    req = urllib.request.Request(
        url,
        headers={"User-Agent": BROWSER_UA, "Accept": "image/png,image/*,*/*;q=0.8"},
    )
    with urllib.request.urlopen(req, timeout=timeout) as resp:
        return resp.read()


def receipt_path(key: str) -> Path:
    return RECEIPT_DIR / f"content_{key}.json"


def write_receipt(key: str, data: dict) -> None:
    RECEIPT_DIR.mkdir(parents=True, exist_ok=True)
    data = dict(data)
    data.setdefault("timestamp_utc", datetime.now(timezone.utc).isoformat())
    receipt_path(key).write_text(json.dumps(data, ensure_ascii=False, indent=2), encoding="utf-8")


def should_skip(key: str, raw_path: Path, force: bool) -> bool:
    if force or not raw_path.exists():
        return False
    rp = receipt_path(key)
    if rp.exists():
        try:
            r = json.loads(rp.read_text(encoding="utf-8"))
            if r.get("ok"):
                return True
        except Exception:
            pass
    # Even without receipt, an existing raw PNG means a prior paid run produced it.
    return raw_path.stat().st_size > 10_000


def generate_one(spec_key: str, spec: dict, endpoint: str, api_key: str, model: str, force: bool, dry_run: bool) -> bool:
    name = spec["key"]
    prompt_file = HERE / spec["prompt_file"]
    raw_path = HERE / spec["raw"]
    prompt_file.parent.mkdir(parents=True, exist_ok=True)
    prompt_file.write_text(spec["prompt"], encoding="utf-8")

    if should_skip(spec_key, raw_path, force):
        print(f"[{name}] raw already exists (skip; use --force to regenerate)")
        return True

    attempts = []
    queue = []
    for sz in spec["sizes"]:
        if spec["transparent"]:
            queue.append({"size": sz, "background": "transparent"})
        else:
            queue.append({"size": sz, "background": None})

    start_all = time.time()
    for idx, opts in enumerate(queue):
        payload = {"model": model, "prompt": spec["prompt"], "n": 1, "size": opts["size"]}
        if opts["background"]:
            payload["background"] = opts["background"]

        if dry_run:
            print(f"[dry-run] {name}: size={opts['size']} bg={opts['background']} model={model} prompt_chars={len(spec['prompt'])}")
            continue

        t0 = time.time()
        try:
            status, text, net_exc = http_post_once(endpoint, api_key, payload)
        except Exception as exc:  # extra belt-and-suspenders: never retry
            status, text, net_exc = 0, "", exc
        elapsed = round(time.time() - t0, 2)

        if net_exc is not None:
            msg = sanitize(f"{type(net_exc).__name__}: {net_exc}", api_key)
            print(f"[{name}] NETWORK FAILURE ({msg}); NO retry per safety policy. Stopping.")
            attempts.append({"size": opts["size"], "network_error": msg, "elapsed_seconds": elapsed})
            write_receipt(name, {
                "ok": False, "model": model, "endpoint_host": endpoint_host(endpoint),
                "error_kind": "network_or_timeout", "error": msg, "attempts": attempts,
                "note": "未自动重试以防重复扣费；请确认服务商是否已受理后再手动决定。",
            })
            sys.exit(2)

        print(f"[{name}] size={opts['size']} bg={opts['background']} -> HTTP {status} in {elapsed}s")

        if status != 200:
            body_low = text.lower()
            attempts.append({
                "size": opts["size"], "background": opts["background"],
                "http_status": status, "elapsed_seconds": elapsed, "error_excerpt": sanitize(text, api_key),
            })
            # Narrow parameter-only fallback on explicit HTTP 400 size rejection for backgrounds.
            can_fallback = (
                status == 400
                and opts["background"] is None
                and idx + 1 < len(queue)
                and ("size" in body_low or "1024" in body_low)
            )
            if can_fallback:
                print(f"[{name}] HTTP 400 parameter rejection on size {opts['size']}; trying one explicit size fallback.")
                continue
            write_receipt(name, {
                "ok": False, "model": model, "endpoint_host": endpoint_host(endpoint),
                "error_kind": f"http_{status}", "http_status": status,
                "error": sanitize(text, api_key), "attempts": attempts,
                "note": "非尺寸参数错误不重试（包括超时、5xx、429、内容审核 400 与 transparent 不支持），避免盲目扣费。",
            })
            sys.exit(2)

        try:
            data = json.loads(text)
            item = data["data"][0]
            if item.get("b64_json"):
                b64 = item["b64_json"]
                if "," in b64 and b64.startswith("data:"):
                    b64 = b64.split(",", 1)[1]
                img_bytes = base64.b64decode(b64)
                source_kind = "b64_json"
            elif item.get("url"):
                img_bytes = download_image_once(item["url"])
                source_kind = "url_host:" + endpoint_host(item["url"])
            else:
                raise ValueError("response item has neither b64_json nor url")

            im = Image.open(io.BytesIO(img_bytes))
            im.load()
            fmt = im.format
            sha = hashlib.sha256(img_bytes).hexdigest()
            raw_path.parent.mkdir(parents=True, exist_ok=True)
            if fmt != "PNG":
                im.save(raw_path, format="PNG")
            else:
                raw_path.write_bytes(img_bytes)

            alpha_min = im.getchannel("A").getextrema()[0] if "A" in im.getbands() else 255
            receipt = {
                "ok": True,
                "model": model,
                "endpoint_host": endpoint_host(endpoint),
                "prompt_file": str(Path("design/art") / spec["prompt_file"]).replace("\\", "/"),
                "raw_file": str(Path("design/art") / spec["raw"]).replace("\\", "/"),
                "requested": {k: v for k, v in payload.items() if k != "prompt"},
                "response_source_kind": source_kind,
                "response_format": fmt,
                "width": im.width,
                "height": im.height,
                "mode": im.mode,
                "alpha_min": alpha_min,
                "bytes": raw_path.stat().st_size,
                "sha256": sha,
                "elapsed_seconds": elapsed,
                "total_elapsed_seconds": round(time.time() - start_all, 2),
                "attempts": attempts,
                "timestamp_utc": datetime.now(timezone.utc).isoformat(),
            }
            write_receipt(name, receipt)
            print(f"[{name}] saved {raw_path.name} {im.size} mode={im.mode} alpha_min={alpha_min} ({elapsed}s)")
            if spec["transparent"] and alpha_min == 255:
                print(f"[{name}] WARNING: transparent requested but alpha_min=255 (opaque background!). Inspect before use.")
                return False
            return True
        except SystemExit:
            raise
        except Exception as exc:
            msg = sanitize(f"{type(exc).__name__}: {exc}", api_key)
            write_receipt(name, {
                "ok": False, "model": model, "endpoint_host": endpoint_host(endpoint),
                "error_kind": "decode_or_save_error", "error": msg, "attempts": attempts,
            })
            print(f"[{name}] decode/save failed ({msg}); NOT retrying generation.")
            sys.exit(3)

    if dry_run:
        return True
    write_receipt(name, {"ok": False, "model": model, "endpoint_host": endpoint_host(endpoint), "attempts": attempts, "error_kind": "all_param_fallbacks_failed"})
    print(f"[{name}] all size parameter fallbacks failed; stopped without retrying.")
    return False


def main() -> int:
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--only", default="", help="comma-separated spec keys to run (default: all)")
    ap.add_argument("--dry-run", action="store_true", help="write prompt files only, make zero network calls")
    ap.add_argument("--force", action="store_true", help="regenerate even if raw image already exists")
    ap.add_argument("--list", action="store_true", help="list known spec keys and exit")
    args = ap.parse_args()

    if args.list:
        for k, s in SPECS.items():
            print(f"{k}: kind={s['kind']} sizes={s['sizes']} transparent={s['transparent']}")
        return 0

    keys = list(SPECS.keys()) if not args.only else [k.strip() for k in args.only.split(",") if k.strip()]
    for k in keys:
        if k not in SPECS:
            print(f"Unknown spec key: {k!r} (known: {', '.join(SPECS)})")
            return 2

    if args.dry_run:
        for k in keys:
            s = dict(SPECS[k])
            s["key"] = k
            # Ensure prompt file written in dry-run too.
            prompt_file = HERE / s["prompt_file"]
            prompt_file.parent.mkdir(parents=True, exist_ok=True)
            prompt_file.write_text(s["prompt"], encoding="utf-8")
            print(f"[dry-run] {k}: prompt={prompt_file.relative_to(HERE)} chars={len(s['prompt'])} sizes={s['sizes']} transparent={s['transparent']}")
        return 0

    endpoint = lookup_secret("DRAWING_API_URL")
    api_key = lookup_secret("DRAWING_API_KEY")
    model = lookup_secret("DRAWING_API_MODEL") or DEFAULT_MODEL
    if not endpoint or not api_key:
        print("Missing DRAWING_API_URL or DRAWING_API_KEY in environment / User registry.")
        return 2
    if not (endpoint.startswith("https://") or endpoint.startswith("http://")):
        print("DRAWING_API_URL is not an http(s) URL.")
        return 2
    if model not in ALLOWED_MODELS:
        print(f"DRAWING_API_MODEL={model!r} not in whitelist {sorted(ALLOWED_MODELS)}; refusing to run.")
        return 2

    endpoint = normalize_endpoint(endpoint)
    print(f"Using model={model} host={endpoint_host(endpoint)} path={urllib.parse.urlsplit(endpoint).path} targets={keys} (key hidden)")
    for k in keys:
        spec = dict(SPECS[k])
        spec["key"] = k
        ok = generate_one(k, spec, endpoint, api_key, model, args.force, dry_run=False)
        if not ok:
            return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
