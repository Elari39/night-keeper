# 内嵌界面字体说明（Night Keeper UI Fonts）

本目录中的 `.ttf` 文件由 Windows 系统自带的思源黑体 / 思源宋体可变字体（Noto Sans SC / Noto Serif SC）子集化生成，保留 `wght` 可变字重轴，随程序 `go:embed` 打包，并通过 Mygo 的 `ui.RegisterFont` 在启动时注册为 `NK Sans` 与 `NK Serif`。

这样做的好处：
- 跨机器、跨系统区域设置字宽与字形一致，不再依赖 `system-ui`（Segoe UI）回退拼字导致的字重/宽度不一致。
- 子集化后体积小，但仍覆盖项目所有 `.go` 文案字符、ASCII、常用标点/箭头/符号及 GB2312 一级常用汉字（3755 字），运行期动态字符串不会出现豆腐块。
- 若字体文件缺失或注册失败，程序会自动回退到系统字体（`Microsoft YaHei` / `SimSun`），不会崩溃。

## 文件与许可

## Noto Sans SC (`assets/fonts/nk-sans.ttf`)
- 用途：UI body, labels, buttons, HUD and numbers (正文 / 控件 / 数字)
- 子集后大小：1982 KB，字形数：4480，保留 `wght` 可变字重轴（范围 100–900）

## Noto Serif SC (`assets/fonts/nk-serif.ttf`)
- 用途：Display titles and headings (标题展示字)
- 子集后大小：2739 KB，字形数：4481，保留 `wght` 可变字重轴（范围 200–900）

两份字体均采用 **SIL Open Font License 1.1**，完整版权与许可证文本见同目录 [`OFL.txt`](./OFL.txt)。

## 重新生成子集

```powershell
# 1. 在临时目录安装 fontTools（不污染全局 Python）
$ftDir = Join-Path $env:TEMP "nk_fonttools"
py -3 -m pip install --target $ftDir fonttools -i https://pypi.org/simple
# 2. 指定 PYTHONPATH 运行构建脚本
$env:PYTHONPATH = $ftDir
py -3 design/art/build_fonts.py
Remove-Item Env:\PYTHONPATH
```
