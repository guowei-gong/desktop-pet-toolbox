package pet

// State 桌宠状态
type State int

const (
	StateIdle     State = iota // 待机
	StateHover                 // 鼠标悬停
	StateClicked               // 被点击
	StateDragging              // 拖拽中
	StateSleeping              // 打瞌睡
)

// String 返回状态名称
func (s State) String() string {
	switch s {
	case StateIdle:
		return "idle"
	case StateHover:
		return "hover"
	case StateClicked:
		return "clicked"
	case StateDragging:
		return "dragging"
	case StateSleeping:
		return "sleeping"
	default:
		return "unknown"
	}
}
