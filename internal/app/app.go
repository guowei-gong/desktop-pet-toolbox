package app

import (
	"context"
	"desktop-pet-toolbox/internal/auth"
	"desktop-pet-toolbox/internal/pet"
	"desktop-pet-toolbox/internal/tool"
	"desktop-pet-toolbox/internal/tool/builtin"
	"desktop-pet-toolbox/internal/ui"
	"image/color"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// App 应用主体，实现 ebiten.Game 接口
type App struct {
	config   *Config
	pet      *pet.Pet
	toolbar  *ui.Toolbar
	toasts   *ui.ToastManager
	registry *tool.Registry

	// 认证相关
	authManager      *auth.AuthManager
	activationDialog *ui.ActivationDialog

	// 窗口状态
	windowX, windowY int
	dragging         bool
	wasDragged       bool // 标记本次鼠标按下期间是否发生过拖拽
	dragOffsetX      int
	dragOffsetY      int
}

// New 创建新应用实例
func New(cfg *Config) (*App, error) {
	// 获取数据目录
	dataDir, err := GetDataDir()
	if err != nil {
		return nil, err
	}

	// 创建认证管理器
	authMgr, err := auth.NewAuthManager(dataDir)
	if err != nil {
		return nil, err
	}

	app := &App{
		config:      cfg,
		toasts:      ui.NewToastManager(),
		registry:    tool.NewRegistry(),
		authManager: authMgr,
	}

	// 初始化桌宠
	app.pet = pet.New(cfg.Pet.SpriteSize, cfg.Pet.AnimationFPS)
	// 居中显示
	petW, _ := app.pet.DisplaySize()
	petX := (cfg.Window.Width - petW) / 2
	app.pet.SetPosition(petX, 4)

	// 初始化工具栏
	app.toolbar = ui.NewToolbar()

	// 初始化激活对话框
	app.activationDialog = ui.NewActivationDialog(
		app.onActivate,
		app.onActivateCancel,
	)

	// 注册内置工具
	app.registerBuiltinTools()

	// 检查认证状态
	if !authMgr.IsActivated() {
		app.activationDialog.Show()
	}

	return app, nil
}

// onActivate 激活回调
func (a *App) onActivate(code string) {
	if err := a.authManager.Activate(code); err != nil {
		a.toasts.Add("激活失败: "+err.Error(), true)
		return
	}

	a.toasts.Add("激活成功！", false)
	a.activationDialog.Hide()
}

// onActivateCancel 取消激活回调
func (a *App) onActivateCancel() {
	// 如果未激活就取消，退出应用
	if !a.authManager.IsActivated() {
		// 显示提示后延迟退出
		a.toasts.Add("需要激活码才能使用", true)
	}
}

// registerBuiltinTools 注册内置工具
func (a *App) registerBuiltinTools() {
	// 配置同步工具
	configSyncTool := builtin.NewConfigSyncTool(
		func(msg string) { a.toasts.Add(msg, false) }, // 成功回调
		func(msg string) { a.toasts.Add(msg, true) },  // 错误回调
	)
	a.registry.Register(configSyncTool)

	// 添加到工具栏
	a.toolbar.AddButton(configSyncTool.ID(), configSyncTool.Name(), func() {
		// 检查认证状态
		if !a.authManager.IsActivated() {
			a.toasts.Add("请先激活应用", true)
			return
		}

		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			if err := configSyncTool.Execute(ctx); err != nil {
				a.toasts.Add("执行失败: "+err.Error(), true)
			}
		}()
	})
}

// Update 更新游戏逻辑（每帧调用）
func (a *App) Update() error {
	// 如果激活对话框可见，优先处理
	if a.activationDialog.IsVisible() {
		a.activationDialog.Update()

		// 处理对话框点击
		if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
			x, y := ebiten.CursorPosition()
			a.activationDialog.HandleClick(x, y)
		}

		// 更新提示消息
		a.toasts.Update()
		return nil
	}

	// 处理窗口拖拽
	a.handleDrag()

	// 处理鼠标点击
	a.handleClick()

	// 更新桌宠状态
	a.pet.Update()

	// 更新工具栏
	a.toolbar.Update()

	// 更新提示消息
	a.toasts.Update()

	return nil
}

// Draw 渲染画面（每帧调用）
func (a *App) Draw(screen *ebiten.Image) {
	// 透明背景
	screen.Fill(color.RGBA{0, 0, 0, 0})

	// 绘制桌宠
	a.pet.Draw(screen)

	// 绘制工具栏（如果显示）
	a.toolbar.Draw(screen)

	// 绘制激活对话框（如果显示）
	a.activationDialog.Draw(screen)

	// 绘制提示消息
	a.toasts.Draw(screen)
}

// Layout 返回逻辑屏幕尺寸
func (a *App) Layout(outsideWidth, outsideHeight int) (int, int) {
	return a.config.Window.Width, a.config.Window.Height
}

// handleDrag 处理窗口拖拽
func (a *App) handleDrag() {
	x, y := ebiten.CursorPosition()
	scale := a.config.Window.Scale // 缩放比例

	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		if !a.dragging {
			// 开始拖拽：检查是否在桌宠区域内
			if a.pet.Contains(x, y) && !a.activationDialog.IsVisible() {
				a.dragging = true
				a.wasDragged = false
				// 记录鼠标锚点位置（鼠标在窗口内的位置应保持不变）
				a.dragOffsetX = x
				a.dragOffsetY = y
			}
		} else {
			// 计算鼠标偏离锚点的距离
			dx := x - a.dragOffsetX
			dy := y - a.dragOffsetY

			// 超过阈值算作拖拽
			if dx*dx+dy*dy > 4 {
				a.wasDragged = true
			}

			// 移动窗口使鼠标回到锚点位置（不重置锚点！）
			if dx != 0 || dy != 0 {
				wx, wy := ebiten.WindowPosition()
				ebiten.SetWindowPosition(wx+dx*scale, wy+dy*scale)
			}
		}
	} else {
		a.dragging = false
	}
}

// handleClick 处理鼠标点击
func (a *App) handleClick() {
	// 检测鼠标点击释放
	if inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft) {
		x, y := ebiten.CursorPosition()

		// 如果发生过拖拽，不处理点击
		if a.wasDragged {
			a.wasDragged = false
			return
		}

		// 检查是否点击了桌宠
		if a.pet.Contains(x, y) {
			// 切换工具栏显示状态
			a.pet.OnClick()
			a.toolbar.Toggle()
			return
		}

		// 如果工具栏可见，点击外部区域关闭
		if a.toolbar.IsVisible() && !a.toolbar.Contains(x, y) {
			a.toolbar.Hide()
		}
	}
}

// ShowToast 显示提示消息
func (a *App) ShowToast(message string, isError bool) {
	a.toasts.Add(message, isError)
}
