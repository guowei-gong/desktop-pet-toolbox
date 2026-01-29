package ui

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
)

// ToolButton 工具按钮
type ToolButton struct {
	ID          string
	Name        string
	Icon        *ebiten.Image
	X, Y        int
	Width       int
	Height      int
	OnClick     func()
	isHovered   bool
	isPressed   bool
}

// Toolbar 工具栏
type Toolbar struct {
	visible bool
	x, y    int
	width   int
	height  int
	buttons []*ToolButton
	bgImage *ebiten.Image
}

// NewToolbar 创建工具栏
func NewToolbar() *Toolbar {
	t := &Toolbar{
		x:      8,
		y:      112, // 桌宠下方 (8 + 96 + 8)
		width:  112,
		height: 80,
	}
	t.createBackground()
	return t
}

// createBackground 创建背景图像
func (t *Toolbar) createBackground() {
	t.bgImage = ebiten.NewImage(t.width, t.height)

	// 填充背景色（米色/奶油色，星露谷风格）
	bgColor := color.RGBA{245, 235, 220, 240}
	t.bgImage.Fill(bgColor)

	// 深棕色边框
	borderColor := color.RGBA{80, 50, 30, 255}
	for i := 0; i < t.width; i++ {
		t.bgImage.Set(i, 0, borderColor)
		t.bgImage.Set(i, t.height-1, borderColor)
	}
	for i := 0; i < t.height; i++ {
		t.bgImage.Set(0, i, borderColor)
		t.bgImage.Set(t.width-1, i, borderColor)
	}

	// 内边框（浅色高光）
	highlightColor := color.RGBA{255, 250, 240, 255}
	for i := 1; i < t.width-1; i++ {
		t.bgImage.Set(i, 1, highlightColor)
	}
	for i := 1; i < t.height-1; i++ {
		t.bgImage.Set(1, i, highlightColor)
	}
}

// AddButton 添加工具按钮
func (t *Toolbar) AddButton(id, name string, onClick func()) {
	btnSize := 24
	padding := 8
	row := len(t.buttons) / 4
	col := len(t.buttons) % 4

	btn := &ToolButton{
		ID:      id,
		Name:    name,
		X:       t.x + padding + col*(btnSize+4),
		Y:       t.y + padding + row*(btnSize+4),
		Width:   btnSize,
		Height:  btnSize,
		OnClick: onClick,
		Icon:    createPlaceholderIcon(btnSize),
	}
	t.buttons = append(t.buttons, btn)
}

// createPlaceholderIcon 创建占位图标
func createPlaceholderIcon(size int) *ebiten.Image {
	img := ebiten.NewImage(size, size)
	img.Fill(color.RGBA{200, 180, 160, 255})

	// 边框
	borderColor := color.RGBA{100, 80, 60, 255}
	for i := 0; i < size; i++ {
		img.Set(i, 0, borderColor)
		img.Set(i, size-1, borderColor)
		img.Set(0, i, borderColor)
		img.Set(size-1, i, borderColor)
	}

	return img
}

// Show 显示工具栏
func (t *Toolbar) Show() {
	t.visible = true
}

// Hide 隐藏工具栏
func (t *Toolbar) Hide() {
	t.visible = false
}

// IsVisible 是否可见
func (t *Toolbar) IsVisible() bool {
	return t.visible
}

// Toggle 切换显示状态
func (t *Toolbar) Toggle() {
	t.visible = !t.visible
}

// Update 更新工具栏
func (t *Toolbar) Update() {
	if !t.visible {
		return
	}

	mx, my := ebiten.CursorPosition()

	for _, btn := range t.buttons {
		btn.isHovered = mx >= btn.X && mx < btn.X+btn.Width &&
			my >= btn.Y && my < btn.Y+btn.Height

		// 检测点击
		if btn.isHovered && ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
			if !btn.isPressed {
				btn.isPressed = true
			}
		} else if btn.isPressed && !ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
			// 按键释放时触发
			if btn.isHovered && btn.OnClick != nil {
				btn.OnClick()
			}
			btn.isPressed = false
		}
	}
}

// Draw 绘制工具栏
func (t *Toolbar) Draw(screen *ebiten.Image) {
	if !t.visible {
		return
	}

	// 绘制背景
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(t.x), float64(t.y))
	screen.DrawImage(t.bgImage, op)

	// 绘制按钮
	for _, btn := range t.buttons {
		t.drawButton(screen, btn)
	}
}

// drawButton 绘制按钮
func (t *Toolbar) drawButton(screen *ebiten.Image, btn *ToolButton) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(btn.X), float64(btn.Y))

	// 悬停/按下效果
	if btn.isPressed {
		op.ColorScale.Scale(0.8, 0.8, 0.8, 1)
	} else if btn.isHovered {
		op.ColorScale.Scale(1.1, 1.1, 1.1, 1)
	}

	screen.DrawImage(btn.Icon, op)
}

// Contains 检查坐标是否在工具栏范围内
func (t *Toolbar) Contains(x, y int) bool {
	if !t.visible {
		return false
	}
	return x >= t.x && x < t.x+t.width &&
		y >= t.y && y < t.y+t.height
}
