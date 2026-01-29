package ui

import (
	"image/color"
	"strings"
	"unicode"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// ActivationDialog 激活码输入对话框
type ActivationDialog struct {
	visible    bool
	inputCode  string
	cursorBlink int
	onActivate func(code string)
	onCancel   func()

	// UI 尺寸
	x, y          int
	width, height int
	bgImage       *ebiten.Image
}

// NewActivationDialog 创建激活对话框
func NewActivationDialog(onActivate func(string), onCancel func()) *ActivationDialog {
	d := &ActivationDialog{
		x:          16,
		y:          40,
		width:      96,
		height:     80,
		onActivate: onActivate,
		onCancel:   onCancel,
	}
	d.createBackground()
	return d
}

// createBackground 创建背景
func (d *ActivationDialog) createBackground() {
	d.bgImage = ebiten.NewImage(d.width, d.height)

	// 米色背景
	bgColor := color.RGBA{250, 245, 235, 250}
	d.bgImage.Fill(bgColor)

	// 深棕色边框
	borderColor := color.RGBA{80, 50, 30, 255}
	for i := 0; i < d.width; i++ {
		d.bgImage.Set(i, 0, borderColor)
		d.bgImage.Set(i, d.height-1, borderColor)
	}
	for i := 0; i < d.height; i++ {
		d.bgImage.Set(0, i, borderColor)
		d.bgImage.Set(d.width-1, i, borderColor)
	}

	// 标题区域背景
	titleColor := color.RGBA{200, 180, 160, 255}
	for y := 1; y < 16; y++ {
		for x := 1; x < d.width-1; x++ {
			d.bgImage.Set(x, y, titleColor)
		}
	}
}

// Show 显示对话框
func (d *ActivationDialog) Show() {
	d.visible = true
	d.inputCode = ""
}

// Hide 隐藏对话框
func (d *ActivationDialog) Hide() {
	d.visible = false
}

// IsVisible 是否可见
func (d *ActivationDialog) IsVisible() bool {
	return d.visible
}

// Update 更新对话框
func (d *ActivationDialog) Update() {
	if !d.visible {
		return
	}

	// 光标闪烁
	d.cursorBlink++
	if d.cursorBlink > 60 {
		d.cursorBlink = 0
	}

	// 处理键盘输入
	d.handleInput()
}

// handleInput 处理键盘输入
func (d *ActivationDialog) handleInput() {
	// 获取输入的字符
	inputChars := ebiten.AppendInputChars(nil)
	for _, c := range inputChars {
		// 只接受字母和数字
		if unicode.IsLetter(c) || unicode.IsDigit(c) {
			c = unicode.ToUpper(c)
			d.appendChar(c)
		}
	}

	// 退格键
	if inpututil.IsKeyJustPressed(ebiten.KeyBackspace) {
		d.removeChar()
	}

	// 回车键 - 确认
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
		if len(d.inputCode) == 19 && d.onActivate != nil {
			d.onActivate(d.inputCode)
		}
	}

	// ESC 键 - 取消
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		if d.onCancel != nil {
			d.onCancel()
		}
	}
}

// appendChar 添加字符
func (d *ActivationDialog) appendChar(c rune) {
	// 移除格式化中的横线以计算实际长度
	raw := strings.ReplaceAll(d.inputCode, "-", "")
	if len(raw) >= 16 {
		return
	}

	raw += string(c)

	// 重新格式化
	d.inputCode = formatActivationCode(raw)
}

// removeChar 删除字符
func (d *ActivationDialog) removeChar() {
	raw := strings.ReplaceAll(d.inputCode, "-", "")
	if len(raw) > 0 {
		raw = raw[:len(raw)-1]
	}
	d.inputCode = formatActivationCode(raw)
}

// formatActivationCode 格式化激活码 (XXXX-XXXX-XXXX-XXXX)
func formatActivationCode(raw string) string {
	var result strings.Builder
	for i, c := range raw {
		if i > 0 && i%4 == 0 {
			result.WriteRune('-')
		}
		result.WriteRune(c)
	}
	return result.String()
}

// Draw 绘制对话框
func (d *ActivationDialog) Draw(screen *ebiten.Image) {
	if !d.visible {
		return
	}

	// 绘制半透明遮罩
	overlay := ebiten.NewImage(screen.Bounds().Dx(), screen.Bounds().Dy())
	overlay.Fill(color.RGBA{0, 0, 0, 128})
	screen.DrawImage(overlay, nil)

	// 绘制对话框背景
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(d.x), float64(d.y))
	screen.DrawImage(d.bgImage, op)

	// 绘制输入框
	d.drawInputBox(screen)

	// 绘制按钮
	d.drawButtons(screen)
}

// drawInputBox 绘制输入框
func (d *ActivationDialog) drawInputBox(screen *ebiten.Image) {
	boxX := d.x + 8
	boxY := d.y + 24
	boxW := d.width - 16
	boxH := 20

	// 输入框背景
	inputBg := ebiten.NewImage(boxW, boxH)
	inputBg.Fill(color.RGBA{255, 255, 255, 255})

	// 边框
	borderColor := color.RGBA{100, 80, 60, 255}
	for i := 0; i < boxW; i++ {
		inputBg.Set(i, 0, borderColor)
		inputBg.Set(i, boxH-1, borderColor)
	}
	for i := 0; i < boxH; i++ {
		inputBg.Set(0, i, borderColor)
		inputBg.Set(boxW-1, i, borderColor)
	}

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(boxX), float64(boxY))
	screen.DrawImage(inputBg, op)

	// TODO: 绘制输入的文字（需要字体支持）
	// 暂时用简单的指示器表示输入状态

	// 绘制输入进度指示
	raw := strings.ReplaceAll(d.inputCode, "-", "")
	progress := len(raw)
	indicatorColor := color.RGBA{100, 150, 100, 255}
	for i := 0; i < progress && i < 16; i++ {
		px := boxX + 4 + i*5
		py := boxY + 8
		for dy := 0; dy < 4; dy++ {
			for dx := 0; dx < 4; dx++ {
				screen.Set(px+dx, py+dy, indicatorColor)
			}
		}
	}

	// 光标
	if d.cursorBlink < 30 && progress < 16 {
		cursorX := boxX + 4 + progress*5
		cursorY := boxY + 6
		cursorColor := color.RGBA{60, 60, 60, 255}
		for dy := 0; dy < 8; dy++ {
			screen.Set(cursorX, cursorY+dy, cursorColor)
		}
	}
}

// drawButtons 绘制按钮
func (d *ActivationDialog) drawButtons(screen *ebiten.Image) {
	// 确认按钮
	btnY := d.y + 52
	btnW := 36
	btnH := 16

	// 确认按钮（绿色）
	confirmBtn := ebiten.NewImage(btnW, btnH)
	raw := strings.ReplaceAll(d.inputCode, "-", "")
	if len(raw) == 16 {
		confirmBtn.Fill(color.RGBA{100, 160, 100, 255})
	} else {
		confirmBtn.Fill(color.RGBA{160, 160, 160, 255})
	}

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(d.x+12), float64(btnY))
	screen.DrawImage(confirmBtn, op)

	// 取消按钮（红色）
	cancelBtn := ebiten.NewImage(btnW, btnH)
	cancelBtn.Fill(color.RGBA{180, 100, 100, 255})

	op2 := &ebiten.DrawImageOptions{}
	op2.GeoM.Translate(float64(d.x+d.width-12-btnW), float64(btnY))
	screen.DrawImage(cancelBtn, op2)
}

// HandleClick 处理点击事件
func (d *ActivationDialog) HandleClick(x, y int) bool {
	if !d.visible {
		return false
	}

	btnY := d.y + 52
	btnW := 36
	btnH := 16

	// 确认按钮
	confirmX := d.x + 12
	if x >= confirmX && x < confirmX+btnW && y >= btnY && y < btnY+btnH {
		raw := strings.ReplaceAll(d.inputCode, "-", "")
		if len(raw) == 16 && d.onActivate != nil {
			d.onActivate(d.inputCode)
		}
		return true
	}

	// 取消按钮
	cancelX := d.x + d.width - 12 - btnW
	if x >= cancelX && x < cancelX+btnW && y >= btnY && y < btnY+btnH {
		if d.onCancel != nil {
			d.onCancel()
		}
		return true
	}

	return true // 消费点击事件，防止穿透
}
