package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// AppUI 表示应用程序的用户界面
type AppUI struct {
	app    fyne.App
	window fyne.Window
	server *FileServer

	// UI组件
	dirEntry    *widget.Entry
	ipSelect    *widget.Select
	portEntry   *widget.Entry
	startBtn    *widget.Button
	statusLabel *widget.Label
}

// NewAppUI 创建一个新的应用程序界面实例
func NewAppUI() *AppUI {
	// 创建应用程序
	myApp := app.New()
	// 创建主窗口
	window := myApp.NewWindow("HTTP文件服务器")
	window.Resize(fyne.NewSize(600, 400))

	// 创建文件服务器实例
	server := NewFileServer()

	return &AppUI{
		app:    myApp,
		window: window,
		server: server,
	}
}

// SetupUI 设置用户界面组件
func (ui *AppUI) SetupUI() {
	// 创建标题标签
	header := canvas.NewText("HTTP文件服务器", theme.PrimaryColor())
	header.TextSize = 20
	header.TextStyle = fyne.TextStyle{Bold: true}
	header.Alignment = fyne.TextAlignCenter

	// 目录选择
	dirLabel := widget.NewLabel("服务目录:")
	ui.dirEntry = widget.NewEntry()
	ui.dirEntry.SetPlaceHolder("选择要共享的目录")
	browseBtn := widget.NewButton("浏览", func() {
		ui.browseDirectory()
	})
	browseBtn.Importance = widget.HighImportance // 设置为高重要性按钮（通常显示为蓝色）

	// IP地址选择
	ipLabel := widget.NewLabel("监听地址:")
	ui.ipSelect = widget.NewSelect([]string{}, func(selected string) {
		log.Printf("选择的IP地址: %s", selected)
	})
	refreshIPBtn := widget.NewButton("刷新IP", func() {
		ui.refreshIPs()
	})
	refreshIPBtn.Importance = widget.MediumImportance // 设置为中等重要性按钮

	// 端口配置
	portLabel := widget.NewLabel("端口号:")
	ui.portEntry = widget.NewEntry()
	ui.portEntry.SetText("80") // 默认80端口
	ui.portEntry.SetPlaceHolder("输入端口号")

	// 状态标签
	ui.statusLabel = widget.NewLabel("就绪")
	ui.statusLabel.Alignment = fyne.TextAlignCenter
	ui.statusLabel.Wrapping = fyne.TextWrapWord

	// 启动/停止按钮
	ui.startBtn = widget.NewButton("启动服务", func() {
		ui.toggleServer()
	})
	ui.startBtn.Importance = widget.HighImportance // 设置为高重要性按钮

	// 创建设置区域
	settingsForm := container.NewVBox(
		container.NewGridWithColumns(3,
			dirLabel, ui.dirEntry, browseBtn,
		),
		container.NewGridWithColumns(3,
			ipLabel, ui.ipSelect, refreshIPBtn,
		),
		container.NewGridWithColumns(3,
			portLabel, ui.portEntry, widget.NewLabel(""),
		),
	)

	// 创建分隔线
	separator := canvas.NewLine(theme.TextColor())
	separator.StrokeWidth = 1

	// 创建主容器
	content := container.NewVBox(
		header,
		widget.NewSeparator(),
		container.NewPadded(settingsForm),
		separator,
		ui.statusLabel,
		ui.startBtn,
	)
	content = container.NewPadded(content)

	// 设置窗口内容
	ui.window.SetContent(content)

	// 初始刷新IP列表
	ui.refreshIPs()
}

// browseDirectory 打开目录选择对话框（使用Windows原生风格）
func (ui *AppUI) browseDirectory() {
	// 使用兼容的方式创建文件夹选择对话框
	// 有些Fyne版本中，NewFolderOpen创建的对话框已经自动设置了合适的标题
	dialog.ShowFolderOpen(func(uri fyne.ListableURI, err error) {
		if err != nil {
			log.Printf("目录选择出错: %v", err)
			dialog.ShowError(fmt.Errorf("选择目录时出错: %v", err), ui.window)
			return
		}
		if uri == nil {
			log.Printf("目录选择已取消")
			return
		}

		// 获取选择的目录路径
		dirPath := filepath.Clean(uri.Path())
		ui.dirEntry.SetText(dirPath)
		log.Printf("选择的目录: %s", dirPath)
	}, ui.window)
}

// refreshIPs 刷新IP地址列表
func (ui *AppUI) refreshIPs() {
	// 获取本机IP地址
	ips, err := GetLocalIPs()
	if err != nil {
		log.Printf("获取IP地址失败: %v", err)
		dialog.ShowError(err, ui.window)
		return
	}

	// 更新IP选择下拉框
	ui.ipSelect.SetOptions(ips)
	if len(ips) > 0 {
		ui.ipSelect.SetSelected(ips[0])
	}
}

// toggleServer 切换服务器状态（启动/停止）
func (ui *AppUI) toggleServer() {
	if ui.server.IsRunning() {
		// 停止服务器
		if err := ui.server.Stop(); err != nil {
			dialog.ShowError(fmt.Errorf("停止服务器失败: %v", err), ui.window)
			return
		}
		ui.startBtn.SetText("启动服务")
		ui.startBtn.Importance = widget.HighImportance // 恢复为高重要性（蓝色）
		ui.statusLabel.SetText("已停止")
		// 创建红色状态标签
		statusText := canvas.NewText("已停止", theme.ErrorColor())
		statusText.Alignment = fyne.TextAlignCenter
		// 添加类型检查，避免类型转换失败
		if content, ok := ui.window.Content().(*fyne.Container); ok {
			if len(content.Objects) > 4 {
				content.Objects[4] = statusText
				content.Refresh() // 刷新容器以更新UI
			}
		}
	} else {
		// 启动服务器
		dir := ui.dirEntry.Text
		ip := ui.ipSelect.Selected
		port := ui.portEntry.Text

		// 验证输入
		if dir == "" {
			dialog.ShowError(fmt.Errorf("请选择服务目录"), ui.window)
			return
		}
		if ip == "" {
			dialog.ShowError(fmt.Errorf("请选择监听地址"), ui.window)
			return
		}
		if port == "" {
			dialog.ShowError(fmt.Errorf("请输入端口号"), ui.window)
			return
		}
		// 验证端口号是否为有效数字
		portNum, err := strconv.Atoi(port)
		if err != nil || portNum <= 0 || portNum > 65535 {
			dialog.ShowError(fmt.Errorf("端口号必须是1-65535之间的数字"), ui.window)
			return
		}

		// 验证目录是否存在
		if _, err := os.Stat(dir); os.IsNotExist(err) {
			dialog.ShowError(fmt.Errorf("目录不存在: %s", dir), ui.window)
			return
		}

		// 启动服务器
		if err := ui.server.Start(dir, ip, port); err != nil {
			dialog.ShowError(fmt.Errorf("启动服务器失败: %v", err), ui.window)
			return
		}

		ui.startBtn.SetText("停止服务")
		ui.startBtn.Importance = widget.DangerImportance // 更改为危险重要性（红色）
		statusText := fmt.Sprintf("运行中: http://%s:%s", ip, port)
		// 创建绿色状态标签
		runningStatus := canvas.NewText(statusText, theme.SuccessColor())
		runningStatus.Alignment = fyne.TextAlignCenter
		// 添加类型检查，避免类型转换失败
		if content, ok := ui.window.Content().(*fyne.Container); ok {
			if len(content.Objects) > 4 {
				content.Objects[4] = runningStatus
				content.Refresh() // 刷新容器以更新UI
			}
		}
	}

}

// Run 运行应用程序
func (ui *AppUI) Run() {
	ui.SetupUI()
	ui.window.ShowAndRun()
}
