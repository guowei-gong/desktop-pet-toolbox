package pet

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	"image/color"
	_ "image/jpeg"
	_ "image/png"

	"github.com/hajimehoshi/ebiten/v2"
)

//go:embed assets/*.png
var assetsFS embed.FS

// Animation 动画控制器
type Animation struct {
	fps         int
	tick        int
	frames      map[State][]*ebiten.Image
	frameWidth  int // 帧宽度
	frameHeight int // 帧高度
}

// NewAnimation 创建动画控制器
func NewAnimation(defaultSize int, fps int) *Animation {
	a := &Animation{
		fps:         fps,
		frames:      make(map[State][]*ebiten.Image),
		frameWidth:  defaultSize,
		frameHeight: defaultSize,
	}

	// 尝试加载精灵表，失败则使用占位图
	a.loadSprites()

	return a
}

// loadSprites 加载精灵表
func (a *Animation) loadSprites() {
	// 定义各状态对应的精灵表文件和帧数
	spriteConfigs := map[State]struct {
		file       string
		frameCount int
	}{
		StateIdle:     {"assets/bear_idle.png", 4},
		StateHover:    {"assets/bear_idle.png", 4},    // 暂时复用 idle
		StateClicked:  {"assets/bear_idle.png", 4},    // 暂时复用 idle
		StateDragging: {"assets/bear_idle.png", 4},    // 暂时复用 idle
		StateSleeping: {"assets/bear_idle.png", 4},    // 暂时复用 idle
	}

	for state, cfg := range spriteConfigs {
		frames, err := a.loadSpriteSheet(cfg.file, cfg.frameCount)
		if err != nil {
			a.frames[state] = a.createPlaceholderFrames(state)
		} else {
			a.frames[state] = frames
			if len(frames) > 0 {
				a.frameWidth = frames[0].Bounds().Dx()
				a.frameHeight = frames[0].Bounds().Dy()
			}
		}
	}
}

// loadSpriteSheet 从嵌入资源加载精灵表
func (a *Animation) loadSpriteSheet(path string, frameCount int) ([]*ebiten.Image, error) {
	data, err := assetsFS.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取文件失败: %w", err)
	}

	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("解码图片失败: %w", err)
	}

	eImg := ebiten.NewImageFromImage(img)
	bounds := img.Bounds()
	frameWidth := bounds.Dx() / frameCount
	frameHeight := bounds.Dy()

	frames := make([]*ebiten.Image, frameCount)
	for i := 0; i < frameCount; i++ {
		x := i * frameWidth
		rect := image.Rect(x, 0, x+frameWidth, frameHeight)
		frames[i] = eImg.SubImage(rect).(*ebiten.Image)
	}

	return frames, nil
}

// createPlaceholderFrames 创建占位动画帧
func (a *Animation) createPlaceholderFrames(state State) []*ebiten.Image {
	var colors []color.RGBA

	switch state {
	case StateIdle:
		colors = []color.RGBA{
			{100, 149, 237, 255},
			{135, 206, 235, 255},
			{100, 149, 237, 255},
			{70, 130, 180, 255},
		}
	case StateHover:
		colors = []color.RGBA{
			{255, 215, 0, 255},
			{255, 223, 100, 255},
			{255, 215, 0, 255},
			{218, 165, 32, 255},
		}
	case StateClicked:
		colors = []color.RGBA{
			{255, 182, 193, 255},
			{255, 105, 180, 255},
			{255, 182, 193, 255},
			{219, 112, 147, 255},
		}
	case StateDragging:
		colors = []color.RGBA{
			{144, 238, 144, 255},
			{50, 205, 50, 255},
			{144, 238, 144, 255},
			{34, 139, 34, 255},
		}
	default:
		colors = []color.RGBA{
			{216, 191, 216, 255},
			{221, 160, 221, 255},
			{216, 191, 216, 255},
			{186, 85, 211, 255},
		}
	}

	frames := make([]*ebiten.Image, len(colors))
	for i, c := range colors {
		frames[i] = a.createPlaceholderFrame(c)
	}
	return frames
}

// createPlaceholderFrame 创建占位帧
func (a *Animation) createPlaceholderFrame(fillColor color.RGBA) *ebiten.Image {
	w, h := a.frameWidth, a.frameHeight
	img := ebiten.NewImage(w, h)
	img.Fill(fillColor)

	borderColor := color.RGBA{60, 40, 30, 255}
	for i := 0; i < w; i++ {
		img.Set(i, 0, borderColor)
		img.Set(i, h-1, borderColor)
	}
	for i := 0; i < h; i++ {
		img.Set(0, i, borderColor)
		img.Set(w-1, i, borderColor)
	}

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

	framesPerTick := 60 / a.fps
	if framesPerTick < 1 {
		framesPerTick = 1
	}
	frameIndex := (a.tick / framesPerTick) % len(frames)

	return frames[frameIndex]
}

// Reset 重置动画
func (a *Animation) Reset() {
	a.tick = 0
}

// FrameWidth 获取帧宽度
func (a *Animation) FrameWidth() int {
	return a.frameWidth
}

// FrameHeight 获取帧高度
func (a *Animation) FrameHeight() int {
	return a.frameHeight
}
