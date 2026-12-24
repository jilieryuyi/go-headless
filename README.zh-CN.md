> [!WARNING]
> **实验性项目——仍在积极开发和测试中。** 本项目尚未达到生产可用状态。API、行为和支持的功能可能随时发生变化；部分功能可能尚未完成或不稳定。请勿将其用于生产环境。

# go-headless

一个原生 Go 无头浏览器引擎，涵盖 HTML/CSS 解析、初步 JavaScript 运行时、样式计算和布局。无需依赖 Chrome、Chromium、WebKit、Node.js 或 CGO。

[English](README.md) | **简体中文**

> **项目状态：** 实验性开发阶段。当前实现包括 HTTP 导航、HTML5 解析、DOM 检查与变更、经典 JavaScript 执行、有限 CSS/布局子集、基于字体塑形的文本布局、有序显示列表，以及针对受支持背景/边框/文本/图像命令的纯 Go 光栅化和截图路径。完整浏览器自动化和广泛标准兼容性仍未实现。

## 默认渲染配置

默认渲染视口为 **2560 × 1440 像素（2K/QHD，16:9）**，不受宿主机器物理显示器分辨率影响。默认图像输出格式为 **JPEG**，质量为 90。可以通过浏览器选项配置视口尺寸和输出格式：

```go
browser, err := goheadless.New(
    goheadless.WithViewport(1920, 1080),
    goheadless.WithOutputFormat(goheadless.FormatPNG),
)
```

支持配置的输出格式为 JPEG（默认）和 PNG。光栅后端提供 PNG/JPEG 编码；JPEG 默认质量为 90，可通过选项设置为 1 到 100。`Page.Screenshot()` 使用配置的输出格式。包含文本绘制命令的页面需要调用 `Page.ScreenshotWithText(shaper, rasterizer)`，并传入匹配的字体塑形与字形光栅化后端。受限大小的 HTML 图像资源支持解码和绘制。当前仍是有明确边界的渲染子集，并非完整浏览器渲染。

## 整体架构

引擎采用分层、由 Page 持有的处理流水线：

```text
Browser（共享 HTTP 客户端和默认配置）
  └─ Page（导航状态、回调、响应元数据）
       ├─ Network：请求 -> 有界响应体缓冲 -> 响应钩子
       │    └─ HTTP(S) 导航 / 经典外部脚本
       └─ HTML5 解析器 -> Document / DOM 树
            ├─ DOM 检查和变更通知
            ├─ JavaScript 运行时 -> 支持的经典脚本 + DOM 桥接
            ├─ CSS：分词 -> 解析 -> 选择器匹配 -> 级联
            └─ 样式计算 -> 块级流式布局
                 └─ 显示列表 -> 有界光栅化 -> JPEG 或 PNG
```

公开 API 由 Browser、Page、Document 和 Element 组成。Browser 配置和 HTTP 客户端由多个页面共享；每个 Page 持有自己的当前文档、导航元数据和生命周期状态。DOM 节点及计算后的文档状态均属于各自页面。网络层通过共享的有界资源加载器处理导航文档、外部样式表及 `@import`、经典脚本和受支持的 HTML 图像资源。CSS 解析/级联和布局仍只覆盖有限子集。显示列表、受支持命令的像素光栅化、PNG/JPEG 编码和截图 API 已实现；完整浏览器自动化和广泛浏览器兼容性仍属于后续工作。

生命周期钩子用于观察已经实现的处理边界：`OnLoad` 会在 HTML 解析、受支持的经典脚本调度（解析器阻塞、defer 和异步外部脚本）以及新 Document 提交完成后触发。解析器阻塞脚本在解析过程中的对应位置执行；defer 脚本按文档顺序执行；async 外部脚本则可在各自资源获取完成后执行。当前运行时仍不完整：尚不支持模块脚本和完整的浏览器事件循环 API。

## 设计目标

- **纯 Go：** 核心代码应支持在 `CGO_ENABLED=0` 的环境下构建。
- **自主实现引擎：** 在本仓库中实现面向浏览器的模块；仅在依赖能够提供边界明确的基础能力时使用精简的 Go 库。
- **以标准为依据：** 以 WHATWG 和 W3C 规范作为兼容性参考。
- **渐进式兼容：** 如实记录功能支持情况，并为每项功能编写测试。
- **无头优先：** 优先实现确定性的页面加载、检查和光栅输出，再考虑 GUI。

## Page 生命周期钩子

Page 提供三个导航/文档事件：

- `Page.OnLoad(func(*Page))`：成功导航完成 HTML 解析、完成受支持的经典脚本生命周期（解析器阻塞、defer 和异步外部脚本），并安装新 Document 后触发。
- `Page.OnChange(func(*Document))`：公开 DOM 操作改变文档后触发，变更类型包括属性、文本、HTML 片段或元素树操作。
- `Page.OnRequest(func(*http.Request, *http.Response))`：观察导航请求、经典外部脚本请求及其响应。每个回调都会获得可读取的响应体快照；读取或关闭该快照不会消耗导航解析器或脚本运行时各自独立的缓冲区。发生重定向后，request 参数表示最终返回响应对应的请求；中间重定向请求不会单独报告。

示例：

```go
import (
    "fmt"
    "io"
    "net/http"

    "github.com/jilieryuyi/go-headless"
)
```

```go
page.OnLoad(func(p *goheadless.Page) {
    fmt.Println("loaded:", p.URL())
})
page.OnChange(func(doc *goheadless.Document) {
    fmt.Println("document changed:", doc.Title())
})
page.OnRequest(func(req *http.Request, resp *http.Response) {
    body, _ := io.ReadAll(resp.Body)
    fmt.Println(req.Method, req.URL, resp.StatusCode, len(body))
})
```

初步 JavaScript 运行时由仓库内部自主实现的纯 Go `js` 包提供。当前有限的 DOM 桥接支持文档查询、元素创建、子节点插入/移除、属性、文本和 HTML 片段操作。受支持的经典脚本按调度类型执行：解析器阻塞脚本在 HTML 解析期间执行，defer 脚本在解析完成后按文档顺序执行，async 外部脚本则在各自资源获取完成后执行。导航会等待受支持的脚本生命周期完成，再触发相应的文档/加载事件。当前仍是有限模型：模块脚本和通用浏览器事件循环 API 尚不支持。致命的解析器阻塞脚本错误会导致导航返回错误，并保留此前已经提交的页面文档；异步脚本错误则通过受支持的脚本错误路径报告。

## 在页面中执行 JavaScript

成功导航后，可以通过 `Page.Eval(ctx, source)` 在该页面持久化的 JavaScript Realm 中执行代码。它与受支持的经典脚本共享全局变量以及同一个 `window`/`document` 桥接；多次 Eval 调用之间会保留全局状态。该方法返回最后一个表达式转换为 Go 值后的结果（即运行时的 Go 值导出表示）；JavaScript 的 `null` 和 `undefined` 都会返回 `nil`。

```go
value, err := page.Eval(ctx, `globalThis.answer = 40 + 2; answer`)
if err != nil {
    log.Fatal(err)
}
fmt.Println(value) // 42
```

后续导航成功后，会为新文档安装全新的 JavaScript Realm。在成功导航之前调用 Eval 会返回错误。每次求值都受到脚本源码大小和执行时间限制，并且可以通过 context 中断。每个 Page 内部的运行时调用会串行执行。由 Eval 触发的 DOM 变更会在求值返回后通过 `Page.OnChange` 发送通知。

**安全性与限制：** Eval 会执行调用方提供的可信代码，并允许其访问页面 DOM 桥接；它不是用于运行不可信 JavaScript 的安全沙箱。当前运行时仍只是一个不完整的浏览器子集：尚未提供公开的浏览器事件循环 API、定时器、模块、Worker、fetch/XHR 和完整的浏览器 API。

## 当前支持的功能

- 创建浏览器实例和相互隔离的页面对象。
- 使用 Go 的 `net/http` 导航到 HTTP 和 HTTPS URL。
- 使用 HTML5 解析器解析响应体。
- 在触发 `Page.OnLoad` 前，使用内嵌的纯 Go ECMAScript 运行时执行经典内联和外部 JavaScript。
- 提供初步的 `document`/Element DOM 桥接，支持查询、选择器、元素创建、树结构插入/移除、属性、文本和 HTML 片段变更。
- 读取文档标题和序列化后的 HTML。
- 使用简单的标签、ID 或 class 选择器查询元素。
- 根据嵌入的 `<style>` 块和内联 `style` 属性计算初步 CSS 样式，支持基本优先级、源码顺序、`!important` 和继承。
- 检查响应状态、最终 URL 和响应头。
- 通过 `Document.TextRuns()` 按 DOM 树顺序提取可见文本节点及其初步计算文本样式，原样保留空白，并将可见 `<br>` 转为显式硬换行，供后续行内格式化使用。
- 通过 `Document.DisplayList(width, height)` / `Page.DisplayList()` 检查有序绘制模型，或通过 `Page.Screenshot()` 获取配置格式的 PNG/JPEG 截图。
- 可选的字体塑形布局/显示列表 API 支持测量文本；`Page.ScreenshotWithText(shaper, rasterizer)` 需要调用方提供匹配的字体塑形和字形光栅化后端。
- 对受支持的块级和原子行内图像盒，可解码并绘制有界 PNG/JPEG/GIF 图像资源。

JavaScript 环境目前只实现了初步子集：受支持的经典脚本包括解析器阻塞、defer 和异步外部脚本调度；defer 脚本保持文档顺序，async 外部脚本则根据资源获取完成情况调度。模块脚本、通用浏览器事件循环 API、定时器、Worker、fetch/XHR 和完整浏览器 API 尚未实现。脚本源码大小和执行时间均受到限制；致命的导航脚本错误不会替换此前已提交的文档。DOM 查询和 CSS 选择器 API 尚不完整。CSS 解析、选择器、级联和计算值目前只覆盖初步子集。布局目前仅支持有限的块级流式布局和可选的塑形型行内布局；受支持绘制命令的光栅输出和截图 API 已存在，但完整 CSS 布局/绘制及浏览器自动化尚未实现。

## 快速开始

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/jilieryuyi/go-headless"
)

func main() {
    ctx := context.Background()

    browser, err := goheadless.New()
    if err != nil { log.Fatal(err) }
    defer browser.Close()

    page, err := browser.NewPage()
    if err != nil { log.Fatal(err) }
    if err := page.Navigate(ctx, "https://example.com"); err != nil { log.Fatal(err) }

    title, err := page.Title()
    if err != nil { log.Fatal(err) }
    fmt.Println(title)
}
```

## 开发与验证

```sh
CGO_ENABLED=0 go test ./...
CGO_ENABLED=0 go vet ./...
```

架构说明和分阶段开发计划请参阅 [docs/architecture.md](docs/architecture.md) 与 [docs/roadmap.md](docs/roadmap.md)。

## 当前布局支持范围

第一阶段布局功能可通过 `Page.Layout()`（使用页面配置的视口）或 `Document.Layout(width, height)` 使用。目前会为块级元素计算块级流式几何信息，包括 CSS 像素单位的宽度/高度、百分比宽度、有符号外边距、相对于确定包含块计算的百分比高度、最小/最大高度、相邻块级兄弟元素之间的外边距折叠、CSS 普通流中的自动宽度和水平方向自动外边距解析、最小/最大宽度约束（包括百分比）、margin/padding/border 简写属性，以及 `box-sizing: border-box`。

这还不是完整的 CSS 布局引擎：行内格式化和文本度量、父子元素外边距折叠、固有尺寸计算、定位、Flexbox 和 Grid 尚未实现。布局目前也不会生成截图或编码后的图像。


初步行内文本预处理接口为 `FormatTextRuns()`：覆盖常见 `white-space` 模式、跨文本节点空白折叠和保留的段落换行；目前仍不测量字形，也不构造行盒。


字体塑形接口已由 `text_metrics.go` 中的 `TextShaper` 和 `ShapedText` 定义。后端必须提供塑形簇、实际 advance、合法换行机会以及 ascent/descent/line gap 字体度量。`ResolveTextLineHeight()` 支持 `normal`、无单位倍率和 px 值。目前尚未集成具体字体后端或文字渲染器。


初步行内行构建接口为 `BuildTextLines(items, maxWidth, shaper)`。它使用字体后端提供的塑形簇和实际 advance，只在后端声明的断行点换行，处理显式换行与 nowrap，并返回带位置和行度量的文本片段。目前尚未集成具体字体后端，也未接入块级布局或显示列表绘制。


### 测量型文本行几何

`Document.LayoutWithTextShaper` 和 `Page.LayoutWithTextShaper` 可使用调用方提供的 `TextShaper`，将测量后的文本行附加到符合条件的纯文本块级布局盒。当前不会把混合行内/块级内容错误地扁平化；文字像素绘制和截图仍待实现。详见[实现记录](development/p1-text-lines-attached-to-block-layout.md)。


### 交错行内流几何

可选的字体塑形布局路径现在能够在已表示的块级子元素之间生成测量后的行内内容组，并将其高度计入父块的流布局几何。这仍是渐进式模型，尚不等同于完整 CSS 行内格式化，也尚未绘制文字。详见[实现记录](development/p1-interleaved-inline-flow-groups.md)。


### 文本显示列表命令

`Document.DisplayListWithTextShaper` 和 `Page.DisplayListWithTextShaper` 可将测量后的文字片段加入有序显示列表，并保留行内内容与块级子元素之间的绘制顺序。该接口需要调用方提供 `TextShaper`；字形光栅化和 PNG 截图仍待实现。详见[实现记录](development/p1-text-display-list-commands.md)。


### 初步光栅化与 PNG 输出

`RasterizeDisplayList` 可绘制背景和实线边框；`EncodePNG` 负责编码，`Page.ScreenshotPNG` 提供第一版截图 API。文字绘制命令仍需字形光栅器支持。详见[实现记录](development/p2-first-raster-backend.md)。
