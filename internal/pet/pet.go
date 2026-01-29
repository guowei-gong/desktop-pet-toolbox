package pet

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
)

// Pet 桌宠实体
type Pet struct {
	x, y       int // 在窗口中的位置
	size       int // 精灵尺寸
	state      State
	animation  *Animation
	stateTimer int // 状态计时器
}

// New 创建桌宠实例
func New(size int, fps int) *Pet {
	p := &Pet{
		x:     48, // 居中显示
		y:     16,
		size:  size,
		state: StateIdle,
	}

	// 创建动画
	p.animation = NewAnimation(size, fps)

	return p
}

// Update 更新桌宠状态
func (p *Pet) Update() {
	// 更新动画
	p.animation.Update()

	// 状态计时器
	if p.stateTimer > 0 {
		p.stateTimer--
		if p.stateTimer == 0 {
			// 恢复到待机状态
			p.SetState(StateIdle)
		}
	}
}

// Draw 绘制桌宠
func (p *Pet) Draw(screen *ebiten.Image) {
	// 获取当前帧
	frame := p.animation.CurrentFrame(p.state)

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(p.x), float64(p.y))

	screen.DrawImage(frame, op)
}

// Contains 检查坐标是否在桌宠范围内
func (p *Pet) Contains(x, y int) bool {
	return x >= p.x && x < p.x+p.size &&
		y >= p.y && y < p.y+p.size
}

// SetState 设置状态
func (p *Pet) SetState(state State) {
	if p.state != state {
		p.state = state
		p.animation.Reset()
	}
}

// OnClick 点击事件
func (p *Pet) OnClick() {
	p.SetState(StateClicked)
	p.stateTimer = 30 // 保持 0.5 秒
}

// OnHover 悬停事件
func (p *Pet) OnHover() {
	if p.state == StateIdle {
		p.SetState(StateHover)
		p.stateTimer = 60 // 保持 1 秒
	}
}

// createPlaceholderSprite 创建占位精灵（简单彩色方块）
func createPlaceholderSprite(size int, c color.Color) *ebiten.Image {
	img := ebiten.NewImage(size, size)
	img.Fill(c)

	// 添加简单边框
	borderColor := color.RGBA{60, 40, 30, 255} // 深棕色边框
	for i := 0; i < size; i++ {
		img.Set(i, 0, borderColor)
		img.Set(i, size-1, borderColor)
		img.Set(0, i, borderColor)
		img.Set(size-1, i, borderColor)
	}

	return img
}
