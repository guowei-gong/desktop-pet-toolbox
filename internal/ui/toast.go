package ui

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
)

// Toast 提示消息
type Toast struct {
	message  string
	isError  bool
	lifetime int
	alpha    float64
}

// ToastManager 提示消息管理器
type ToastManager struct {
	toasts   []*Toast
	maxShow  int
	duration int
}

// NewToastManager 创建提示管理器
func NewToastManager() *ToastManager {
	return &ToastManager{
		maxShow:  3,
		duration: 180, // 3 秒（60 TPS）
	}
}

// Add 添加提示消息
func (tm *ToastManager) Add(message string, isError bool) {
	toast := &Toast{
		message:  message,
		isError:  isError,
		lifetime: tm.duration,
		alpha:    1.0,
	}
	tm.toasts = append(tm.toasts, toast)

	// 限制最大显示数量
	if len(tm.toasts) > tm.maxShow {
		tm.toasts = tm.toasts[1:]
	}
}

// Update 更新提示消息
func (tm *ToastManager) Update() {
	var active []*Toast
	for _, t := range tm.toasts {
		t.lifetime--
		if t.lifetime > 0 {
			// 淡出效果
			if t.lifetime < 30 {
				t.alpha = float64(t.lifetime) / 30.0
			}
			active = append(active, t)
		}
	}
	tm.toasts = active
}

// Draw 绘制提示消息
func (tm *ToastManager) Draw(screen *ebiten.Image) {
	y := 4
	for _, t := range tm.toasts {
		tm.drawToast(screen, t, y)
		y += 20
	}
}

// drawToast 绘制单个提示
func (tm *ToastManager) drawToast(screen *ebiten.Image, t *Toast, y int) {
	// 计算文本宽度（简单估算）
	width := len(t.message)*6 + 16
	height := 16
	x := 4

	// 背景颜色
	var bgColor color.RGBA
	if t.isError {
		bgColor = color.RGBA{180, 60, 60, uint8(200 * t.alpha)}
	} else {
		bgColor = color.RGBA{60, 120, 60, uint8(200 * t.alpha)}
	}

	// 绘制背景
	bg := ebiten.NewImage(width, height)
	bg.Fill(bgColor)

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(x), float64(y))
	screen.DrawImage(bg, op)

	// TODO: 后续加载像素字体绘制文本
}
