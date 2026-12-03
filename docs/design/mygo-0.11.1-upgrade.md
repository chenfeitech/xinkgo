# MyGo 0.10.0 → 0.11.1 升级评估

日期：2026-12-03。状态：**可以升级，已在 `feature/mygo-0.11.1` 完成升级并通过全部静态门禁与打包验证，待真机验收与合并**。

## 1 结论先行

`go.mod` 的依赖表只从 `v0.10.0` 改到 `v0.11.1`，`go mod tidy` 没有新增或
升级间接依赖，`go tool mygo version` 输出 `mygo 0.11.1`。与上一轮不同，
**这次有一处业务代码要改**：0.11.1 的 `parser.GFM` 加入了
`ExtTagFilter`（cmark-gfm 的 tagfilter），影响公众号排版与 HTML 导出读
`parser.Parse(src).HTML()` 的结果，见 §3。改完
`CGO_ENABLED=0` 五平台编译、`go test ./...`、`go vet ./...`、
`go tool mygo generate`（catalog 不变）、`go tool mygo i18n check`、
`scripts/check.sh`、`make package-macos`、`make package-windows` 全绿。

## 2 版本与依赖

| 项 | 0.10.0 | 0.11.1 |
| --- | --- | --- |
| Go 版本 | 1.27.3 | 1.27.3（一致） |
| 直接依赖 | `mygo v0.10.0` | `mygo v0.11.1` |
| CLI | `go tool mygo version` → `mygo 0.10.0` | → `mygo 0.11.1` |

上游 `go.mod` 只把 `oggvorbis` 从 v1.0.5 升到 v1.0.6 并去掉了间接依赖
`jfreymuth/vorbis`；两者都只用于 MyGo 的音频解码（Xinkgo 未 import），
本仓库 `go.mod` 的 12 个 indirect 依赖一个都没变。`go.sum` 只换了 mygo
自身的两行（+2/-2），`go mod verify` 通过。

公开 API 面核对：顶层 `App` / `Dialog` / `Clipboard` / `NewWindow` /
`WatchFiles` / `Shell` 等符号、`ui` 生成器的 `api_gen.go` 里 `AutoFocus`
改为可选参数（本仓库没调用 `AutoFocus`）、新增的 margin / padding /
split 方法都是加法，没有删签名。`markdown.View` 的 `Options` 新增
`HTML`、`LinkColor` 等钩子，本仓库的预览、大纲、AI 对话都不传，
编译零错误。

## 3 行为变化：GFM 的 tagfilter

`parser.GFM` 现在包含 `ExtTagFilter`，`parser.Default` 跟着带上。它把
原始 HTML 中 `title` / `textarea` / `style` / `xmp` / `iframe` /
`noembed` / `noframes` / `script` / `plaintext` 的标签首字母 `<` 转义为
`&lt;`，但**标签内容照原样保留**。`ui/markdown` 的原生 UI 预览不读
`Document.HTML()`，它按 AST 画 HTML 块，所以预览观感不变；读 HTML 的
两处受影响：

| 链路 | 0.10.0 | 0.11.1 默认 | 处理 |
| --- | --- | --- | --- |
| 公众号排版 `internal/wechat` | `styled` 见到 `<style>` / `<script>` 就整段丢掉 | 只见到 `&lt;style>` 文本，内容 `p { margin: 1px }` / `x()` 漏进文章 | `html(src)` 把被转义的 `<style>` / `<script>`（含大小写变体、闭合标签）还原成标签，仍由 `styled` 整段丢掉；`skipThrough` 与闭合标签匹配改为大小写不敏感 |
| HTML 导出 `internal/export` | 页面保留笔记自己的 `<style>` / `<script>` | 变成 `&lt;style>` 文本 | `HTML` 用 `parser.New(parser.Default &^ parser.ExtTagFilter)`，按 0.10.0 的扩展集渲染，页面与预览一致 |

两处都补了回归测试：公众号断言样式表与脚本的内容都不在文章里、
笔记自己的属性仍在；导出断言 `<style>` / `<script>` 仍是完整标签。
`<iframe>` 等其余 tagfilter 种类不在公众号里丢弃，继续按转义文本
呈现，避免把上游新加的安全过滤又打开。

其余上游改动与本仓库行为无关：`ExtFrontmatter` 是 opt-in（不在
`Default` 里），`ui/markdown` 的 front matter 折叠块要显式
`EnableFrontmatter`；解析器顺带修了反引号扫描与表格里 `\|` 的转义、
代码跨度的边界，方向是更贴合 CommonMark / GFM。CLI 新增
`-version` / `-max-size` / `macos.signCommand`，打包脚本都没用到。

## 4 打包产物

`make package-macos`：`build/darwin-arm64/Xinkgo.app` 21.1 MB、
`xinkgo-0.1.2-arm64.dmg` 8.5 MB；`darwin/amd64` 的 .app 23.0 MB、
.dmg 9.7 MB。`make package-windows`：两个 .exe（21.7 MB / 19.6 MB），
本机没有 NSIS 所以安装器按既有行为跳过。四个产物的插件资源门禁
`scripts/check-resources.sh` 全过。产物比 0.10.0 略增，属框架自身增长。

## 5 验收清单

静态门禁与打包已全绿，以下**需要真机**：

1. `make run` 打开窗口，确认主窗口布局、菜单、明暗主题、目录树与
   编辑器都正常。
2. 打开一篇 Markdown 笔记：普通段落、表格、代码块、公式、告警块，
   以及 `**结论。**` 这类 CJK 强调和表格里 `\|` 的显示。
3. 公众号排版：选一个主题，预览里 `<style>` / `<script>` 不应作为
   文字出现；复制后粘到公众号后台，确认文章外观与预览一致。
4. 导出 HTML：笔记里带 `<style>` / `<script>` 时，导出的页面仍含
   完整标签；不带时页面与以前一致；PDF 打印通路正常。
5. Windows / Linux 上的 WebView 差异（P1/P2，按 AGENTS.md 的平台
   优先级）。

## 6 文档更新范围

已把**当前环境**的版本引用改为 0.11.1：`AGENTS.md`、`README.md`、
`docs/HARNESS.md`、`docs/PROJECT.md`（含 CLI 输出与打包输出示例），
并把本文登记到 `docs/INDEX.md`。历史调研文档里的 `v0.7.4` /
`v0.8.3` / `v0.10.0` 是当时的基线，保留不改；其中
`design/markdown-style-extensions.md` 的结论（行内样式能力）不受
tagfilter 影响，它的观察对象仍是 AST 与 `spanStyle`。

## 7 回退与风险

- 回退：`go.mod` / `go.sum` 各还原一处，删掉 `internal/wechat/parse.go`
  与两个新测试，还原 4 个业务文件与 4 个当前环境文档即可，无迁移数据。
- 主要风险是 §3 两条 HTML 链路的真机观感，以及 0.11.x 上游范围较大
  （音频、移动端、CLI 打包）带来的未写入文档的运行期变化；静态编译
  不能替代真机验收。
- 合并前建议先按 §5 走一遍真机验收；本次未合并、未推送。

## 8 参考

- 上一轮升级评估：`design/mygo-0.10.0-upgrade.md`
- 上游 `mygo v0.10.0` 与 `v0.11.1` 模块源码：`ui/markdown/parser/document.go`、
  `ui/markdown/parser/html.go`、`ui/api_gen.go`、`ui/markdown/view.go`、
  `cmd/mygo/build.go`、`go.mod`
- `scripts/check.sh`、`scripts/package.sh`：门禁与打包链路
