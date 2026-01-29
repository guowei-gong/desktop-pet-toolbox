package app

import (
	"github.com/getlantern/systray"
)

// TrayManager 系统托盘管理器
type TrayManager struct {
	onShow func()
	onHide func()
	onQuit func()
}

// NewTrayManager 创建托盘管理器
func NewTrayManager(onShow, onHide, onQuit func()) *TrayManager {
	return &TrayManager{
		onShow: onShow,
		onHide: onHide,
		onQuit: onQuit,
	}
}

// Run 运行托盘（阻塞）
func (t *TrayManager) Run() {
	systray.Run(t.onReady, t.onExit)
}

// onReady 托盘就绪回调
func (t *TrayManager) onReady() {
	// 设置图标（使用简单的占位图标）
	systray.SetIcon(getTrayIcon())
	systray.SetTitle("桌宠工具箱")
	systray.SetTooltip("桌宠工具箱 - 点击显示菜单")

	// 添加菜单项
	mShow := systray.AddMenuItem("显示桌宠", "显示桌面宠物")
	mHide := systray.AddMenuItem("隐藏桌宠", "隐藏桌面宠物")
	systray.AddSeparator()
	mQuit := systray.AddMenuItem("退出", "退出应用程序")

	// 处理菜单点击
	go func() {
		for {
			select {
			case <-mShow.ClickedCh:
				if t.onShow != nil {
					t.onShow()
				}
			case <-mHide.ClickedCh:
				if t.onHide != nil {
					t.onHide()
				}
			case <-mQuit.ClickedCh:
				if t.onQuit != nil {
					t.onQuit()
				}
				systray.Quit()
				return
			}
		}
	}()
}

// onExit 托盘退出回调
func (t *TrayManager) onExit() {
	// 清理资源
}

// getTrayIcon 获取托盘图标（ICO 格式）
func getTrayIcon() []byte {
	// 创建一个简单的 16x16 ICO 图标
	// ICO 文件格式：
	// - 6 字节头部
	// - 16 字节图像入口
	// - 图像数据（BMP 格式，不含文件头）

	// 简化：返回一个最小的有效 ICO（单色 16x16）
	// 实际项目中应该使用嵌入的图标文件

	icon := []byte{
		// ICO 头部
		0x00, 0x00, // 保留
		0x01, 0x00, // 类型：ICO
		0x01, 0x00, // 图像数量：1

		// 图像入口
		0x10,       // 宽度：16
		0x10,       // 高度：16
		0x00,       // 调色板颜色数
		0x00,       // 保留
		0x01, 0x00, // 颜色平面数
		0x20, 0x00, // 每像素位数：32
		0x68, 0x04, 0x00, 0x00, // 图像数据大小
		0x16, 0x00, 0x00, 0x00, // 图像数据偏移

		// BITMAPINFOHEADER (40 字节)
		0x28, 0x00, 0x00, 0x00, // 头部大小：40
		0x10, 0x00, 0x00, 0x00, // 宽度：16
		0x20, 0x00, 0x00, 0x00, // 高度：32 (XOR + AND)
		0x01, 0x00, // 平面数：1
		0x20, 0x00, // 位深度：32
		0x00, 0x00, 0x00, 0x00, // 压缩：无
		0x00, 0x04, 0x00, 0x00, // 图像大小
		0x00, 0x00, 0x00, 0x00, // X 分辨率
		0x00, 0x00, 0x00, 0x00, // Y 分辨率
		0x00, 0x00, 0x00, 0x00, // 使用的颜色
		0x00, 0x00, 0x00, 0x00, // 重要颜色
	}

	// 添加像素数据（16x16 BGRA，从底部开始）
	// 绘制一个简单的蓝色方块
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			// 蓝色背景
			icon = append(icon, 237, 149, 100, 255) // BGRA: 矢车菊蓝
		}
	}

	// AND 掩码（16x16，每行 2 字节 + 2 字节填充）
	for y := 0; y < 16; y++ {
		icon = append(icon, 0x00, 0x00, 0x00, 0x00)
	}

	return icon
}

// Quit 退出托盘
func (t *TrayManager) Quit() {
	systray.Quit()
}
