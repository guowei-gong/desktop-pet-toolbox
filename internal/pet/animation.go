package pet

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
)

// Animation 动画控制器
type Animation struct {
	size       int
	fps        int
	frameCount int
	tick       int
	frames     map[State][]*ebiten.Image
}

// NewAnimation 创建动画控制器
func NewAnimation(size int, fps int) *Animation {
	a := &Animation{
		size:       size,
		fps:        fps,
		frameCount: 4,
		frames:     make(map[State][]*ebiten.Image),
	}

	// 创建各状态的占位动画帧
	a.createPlaceholderFrames()

	return a
}

// createPlaceholderFrames 创建占位动画帧
func (a *Animation) createPlaceholderFrames() {
	// 待机状态 - 蓝色系渐变
	idleColors := []color.RGBA{
		{100, 149, 237, 255}, // 矢车菊蓝
		{135, 206, 235, 255}, // 天蓝
		{100, 149, 237, 255},
		{70, 130, 180, 255}, // 钢蓝
	}
	a.frames[StateIdle] = a.createFrames(idleColors)

	// 悬停状态 - 黄色系
	hoverColors := []color.RGBA{
		{255, 215, 0, 255},   // 金色
		{255, 223, 100, 255}, // 浅金
		{255, 215, 0, 255},
		{218, 165, 32, 255}, // 金菊黄
	}
	a.frames[StateHover] = a.createFrames(hoverColors)

	// 点击状态 - 粉色系
	clickedColors := []color.RGBA{
		{255, 182, 193, 255}, // 浅粉红
		{255, 105, 180, 255}, // 热粉红
		{255, 182, 193, 255},
		{219, 112, 147, 255}, // 苍紫罗兰红
	}
	a.frames[StateClicked] = a.createFrames(clickedColors)

	// 拖拽状态 - 绿色系
	draggingColors := []color.RGBA{
		{144, 238, 144, 255}, // 浅绿
		{50, 205, 50, 255},   // 酸橙绿
		{144, 238, 144, 255},
		{34, 139, 34, 255}, // 森林绿
	}
	a.frames[StateDragging] = a.createFrames(draggingColors)

	// 睡眠状态 - 紫色系
	sleepingColors := []color.RGBA{
		{216, 191, 216, 255}, // 蓟紫
		{221, 160, 221, 255}, // 梅红
		{216, 191, 216, 255},
		{186, 85, 211, 255}, // 中紫
	}
	a.frames[StateSleeping] = a.createFrames(sleepingColors)
}

// createFrames 根据颜色列表创建动画帧
func (a *Animation) createFrames(colors []color.RGBA) []*ebiten.Image {
	frames := make([]*ebiten.Image, len(colors))
	for i, c := range colors {
		frames[i] = a.createFrame(c)
	}
	return frames
}

// createFrame 创建单帧图像
func (a *Animation) createFrame(fillColor color.RGBA) *ebiten.Image {
	img := ebiten.NewImage(a.size, a.size)
	img.Fill(fillColor)

	// 深棕色边框（星露谷风格）
	borderColor := color.RGBA{60, 40, 30, 255}
	for i := 0; i < a.size; i++ {
		img.Set(i, 0, borderColor)
		img.Set(i, a.size-1, borderColor)
		img.Set(0, i, borderColor)
		img.Set(a.size-1, i, borderColor)
	}

	// 添加简单的眼睛
	eyeColor := color.RGBA{40, 40, 40, 255}
	eyeY := a.size / 3
	leftEyeX := a.size / 3
	rightEyeX := a.size * 2 / 3

	// 左眼
	img.Set(leftEyeX, eyeY, eyeColor)
	img.Set(leftEyeX+1, eyeY, eyeColor)
	img.Set(leftEyeX, eyeY+1, eyeColor)
	img.Set(leftEyeX+1, eyeY+1, eyeColor)

	// 右眼
	img.Set(rightEyeX, eyeY, eyeColor)
	img.Set(rightEyeX+1, eyeY, eyeColor)
	img.Set(rightEyeX, eyeY+1, eyeColor)
	img.Set(rightEyeX+1, eyeY+1, eyeColor)

	return img
}

// Update 更新动画
func (a *Animation) Update() {
	a.tick++
}

// CurrentFrame 获取当前帧
func (a *Animation) CurrentFrame(state State) *ebiten.Image {
	frames := a.frames[state]
	if frames == nil || len(frames) == 0 {
		frames = a.frames[StateIdle]
	}

	// 计算当前帧索引
	framesPerTick := 60 / a.fps // 假设 60 TPS
	frameIndex := (a.tick / framesPerTick) % len(frames)

	return frames[frameIndex]
}

// Reset 重置动画
func (a *Animation) Reset() {
	a.tick = 0
}
