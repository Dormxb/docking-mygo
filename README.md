# Docking for MyGo

一个供其他 MyGo 原生 UI 应用导入的轻量 Go 库，支持独立浮动窗口和四边停靠。宿主应用保留自己的窗口、界面和面板状态，按需将停靠工作区嵌入现有布局。交互参考 [Qt Advanced Docking System](https://github.com/githubuser0xFFFF/Qt-Advanced-Docking-System)，不追求功能一一对应。

## 接入自己的 MyGo 项目

### 1. 安装依赖

需要 Go 1.27.3 或更新版本。`beta` 分支使用 MyGo `v1.0.0-beta.10`。在宿主项目的 `go.mod` 所在目录执行以下命令安装：

```sh
go get github.com/Dormxb/docking-mygo@beta
```

已发布的 `docking-mygo v0.1.0` 对应 MyGo v0.11.1。下方示例使用 MyGo 1.0 的视图 API。

如果要新建一个独立项目试运行，可以先执行 `go mod init example.com/docking-example`，再安装依赖。

### 2. 创建工作区并注册面板

下面是可直接运行的完整程序。将它保存为新项目的 `main.go`；接入已有项目时，将其中的工作区、面板注册和窗口绑定步骤合并到现有代码中。

```go
// Package main demonstrates embedding a workspace with one independent panel.
package main

import (
	"log"

	docking "github.com/Dormxb/docking-mygo"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func main() {
	var workspace docking.Workspace
	notes := ui.NewSignal("Hello from a docking panel.")
	if err := workspace.Register(docking.Panel{
		ID: "notes", Title: "Notes",
		Content: func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(180), s.Padding(12)).Children(func() {
				ui.TextArea(notes).Style(s.Width(s.Fill), s.Height(s.Fill))
			})
		},
	}, docking.Left); err != nil {
		log.Fatal(err)
	}
	mygo.App.WhenReady(func() {
		window := mygo.NewWindow(mygo.WindowOptions{
			Title: "Docking example", Width: 900, Height: 600,
			Content: ui.View(func() {
				workspace.View(func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() { ui.Text("Main content") })
				})
			}),
		})
		if err := workspace.AttachWindow(window); err != nil {
			log.Fatal(err)
		}
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```

在该新项目目录运行：

```sh
go run .
```

示例源码也在 [`examples/minimal`](examples/minimal/main.go) 中。

### 3. 合并到已有应用

1. 在宿主应用的状态中持有一个 `docking.Workspace`，以及需要在面板切换后保留的数据。
2. 调用 `Register` 添加面板，为每个面板提供唯一 `ID`、`Title` 和 `Content func()`，并指定 `docking.Left`、`docking.Right`、`docking.Top` 或 `docking.Bottom` 作为初始位置。
3. 在宿主的视图中调用 `workspace.View(central)`。`central` 是绘制原有中央内容的 `func()`。工作区会填满父容器，可以放在已有工具栏下方。
4. 创建宿主的 `mygo.Window` 后，在主线程调用 `workspace.AttachWindow(window)`，再打开浮动面板。

面板视图可以放在宿主自己的独立 Go 包中，再由应用注册；示例见 [`examples/demopanels`](examples/demopanels/panels.go)。目前这些包在编译时导入。

通过 `Dock`、`Float`、`Close`、`Show` 可以编程控制已注册面板，`SetAutoHide(id, true/false)` 控制边缘自动收起，`Visible`、`AutoHidden` 和 `LocationOf` 可以读取状态。`Close` 隐藏面板而不注销；自动收起的面板仍算可见。关闭并重新显示保留自动收起设置；移动到其他边缘或浮动会恢复普通停靠状态。组件及其状态应在 MyGo 窗口的主线程使用；从后台任务调用时用 `Window.Update` 切回主线程，保证窗口重绘。一个 `Workspace` 对应一个视图，不要同时挂到多个窗口。

面板切换位置或隐藏时，MyGo 可能卸载并重新构建对应 UI 元素。将需要保留的输入值等数据放在面板提供者持有的 `ui.Signal` 中，重新挂载时绑定同一信号。

## 运行演示

在本仓库中运行：

```sh
go run ./cmd/demo
# 最小接入示例
go run ./examples/minimal
```

按住面板标题开始拖动后，独立浮动窗口会出现并跟随指针。将它移到工作区中间或主窗口外松开，即可保持浮动；移到工作区左、右、上、下边缘时，方向标记和半透明区域会提示停靠位置，松开即可停靠。浮动窗口可独立移动和调整大小，随主窗口关闭。

拖动分隔线可调整停靠区域大小；点击标题栏的关闭按钮隐藏面板，示例顶部的同名按钮可重新显示。

停靠区过窄时，标签栏可横向滚动，图钉和关闭按钮保持可用。面板内容可纵向滚动；面板提供者可以为内容根元素设置 `MinHeight`，确保空间不足时能滚动到下方控件。

点击停靠面板标题栏的图钉按钮可将该面板收起到对应边缘。悬停或点击边缘标签临时展开，鼠标离开后会自动收起；在面板内编辑时保持展开，点击外部可收起。展开后再次点击图钉可固定回停靠区，按 `Esc` 可收起临时面板。

标题获得键盘焦点后，也可以使用 `Ctrl+Shift+方向键` 停靠，`Ctrl+Shift+F` 浮动；macOS 使用 `Command` 代替 `Ctrl`。`Esc` 或系统取消指针操作会撤销正在进行的拖拽。

## 当前范围

- 四个工作区边缘停靠；同一边缘的多个面板以标签切换。
- 面板按需收起到四边标签，悬停或点击展开，可重新固定。
- 独立的浮动子窗口，可拖出主窗口、拖回停靠、调整大小、关闭和恢复。
- 拖动停靠预览，以及鼠标和键盘操作的停靠区分隔线。
- 面板内容通过 Go 视图函数扩展，跟随当前 MyGo 主题。

当前仅支持在所属主窗口与其浮动窗口之间移动面板；尚未实现布局持久化、嵌套分组或跨不同工作区拖放。面板包在编译时由应用导入，尚不支持运行时加载第三方二进制插件。组件本身使用 MyGo 绘制，不嵌入 Asuka 的系统原生控件。

独立窗口、边缘收起和四边重新停靠已在 Windows 上通过 MyGo 自动化及 CUA Driver 系统鼠标输入验证；macOS、Linux 和多显示器混合缩放尚未验证。系统窗口坐标及移动能力受窗口管理器影响，尤其需要另行验证 Wayland。

## 验证

```sh
go test ./...
go vet ./...
mygo vet
# Windows：启动隔离的桌面进程并验证独立窗口与四边停靠
go test -tags docking_e2e ./e2e
```

Windows GUI 测试需要交互式桌面会话；仓库的 GitHub Actions 工作流运行常规测试、静态检查和示例构建。

## 许可证

本项目使用 [MIT License](LICENSE)。
