package pet

import (
	"github.com/hajimehoshi/ebiten/v2"
)

// Pet 桌宠实体
type Pet struct {
	x, y         int     // 在窗口中的位置
	scale        float64 // 缩放比例
	state        State
	animation    *Animation
	stateTimer   int // 状态计时器
}

// New 创建桌宠实例
func New(maxWidth int, fps int) *Pet {
	p := &Pet{
		x:     0,
		y:     0,
		scale: 1.0,
		state: StateIdle,
	}

	// 创建动画
	p.animation = NewAnimation(32, fps) // 默认值，会被实际尺寸覆盖

	// 根据最大宽度计算缩放比例
	frameW := p.animation.FrameWidth()
	if frameW > 0 && frameW > maxWidth {
		p.scale = float64(maxWidth) / float64(frameW)
	}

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
	frame := p.animation.CurrentFrame(p.state)

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(p.scale, p.scale)
	op.GeoM.Translate(float64(p.x), float64(p.y))

	screen.DrawImage(frame, op)
}

// Contains 检查坐标是否在桌宠范围内
func (p *Pet) Contains(x, y int) bool {
	w, h := p.DisplaySize()
	return x >= p.x && x < p.x+w &&
		y >= p.y && y < p.y+h
}

// DisplaySize 获取显示尺寸（宽, 高）
func (p *Pet) DisplaySize() (int, int) {
	w := int(float64(p.animation.FrameWidth()) * p.scale)
	h := int(float64(p.animation.FrameHeight()) * p.scale)
	return w, h
}

// SetPosition 设置位置
func (p *Pet) SetPosition(x, y int) {
	p.x = x
	p.y = y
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

