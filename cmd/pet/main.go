package main

import (
	"desktop-pet-toolbox/internal/app"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
)

func main() {
	// 加载配置
	cfg := app.DefaultConfig()

	// 创建应用
	game, err := app.New(cfg)
	if err != nil {
		log.Fatal("初始化应用失败:", err)
	}

	// 配置窗口
	ebiten.SetWindowSize(cfg.Window.Width*cfg.Window.Scale, cfg.Window.Height*cfg.Window.Scale)
	ebiten.SetWindowTitle("桌宠工具箱")
	ebiten.SetWindowDecorated(false)        // 无边框
	ebiten.SetWindowFloating(true)          // 置顶
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeDisabled)

	// 运行游戏（启用透明窗口）
	op := &ebiten.RunGameOptions{
		ScreenTransparent: true, // 关键：启用透明背景
	}
	if err := ebiten.RunGameWithOptions(game, op); err != nil {
		log.Fatal(err)
	}
}
