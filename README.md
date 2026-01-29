# 桌宠工具箱

一个 Windows 桌面宠物应用，为游戏策划提供便捷的工具访问入口。

## 预览视频
> 素材使用 Google Gemini 生成

https://github.com/user-attachments/assets/de55a478-0970-40ac-b0db-f274e5a04442

## 功能

- 透明窗口桌宠，可拖拽移动
- 点击桌宠展开/收起工具栏
- 激活码认证系统
- 可扩展的工具系统（REST API 调用）

## 技术栈

- Go 1.21+
- [Ebiten v2](https://github.com/hajimehoshi/ebiten) - 2D 游戏引擎

## 构建

```bash
go build -o pet.exe ./cmd/pet
```

## 运行

```bash
./pet.exe
```

首次运行需要输入激活码。

## 配置

默认配置在 `internal/app/config.go`：

| 配置项 | 说明 | 默认值 |
|--------|------|--------|
| Window.Width | 窗口宽度（逻辑像素） | 100 |
| Window.Height | 窗口高度（逻辑像素） | 200 |
| Window.Scale | 窗口缩放比例 | 2 |
| Pet.SpriteSize | 桌宠最大宽度 | 40 |
| Pet.AnimationFPS | 动画帧率 | 5 |

## 目录结构

```
├── cmd/pet/          # 应用入口
├── internal/
│   ├── app/          # 应用主体
│   ├── pet/          # 桌宠逻辑和动画
│   ├── ui/           # UI 组件（工具栏、对话框、提示）
│   ├── tool/         # 工具系统
│   ├── auth/         # 认证模块
│   └── api/          # API 客户端
└── configs/          # 配置文件
```

## 许可证

MIT
