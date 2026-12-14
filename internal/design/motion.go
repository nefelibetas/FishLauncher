package design

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 动效时长。交互反馈与图标显隐用 Fast，空态与滚动用 Base。
const (
	MotionFast = 120 * time.Millisecond
	MotionBase = 180 * time.Millisecond
)

var (
	// MotionColors 只对颜色做短过渡：hover、选中、聚焦和主题切换。
	// 不改变布局，因此可以安全地挂在所有行与选项上。
	MotionColors = ui.Animate(&ui.Transition{
		Animation: ui.Animation{Duration: MotionFast, Ease: ui.EaseOut},
		Colors:    true,
	})

	// MotionPop 是弹出层的进入/退出：颜色、透明度与轻微位移，用 Snappy
	// 的短弹簧，避免菜单出现得太生硬。
	MotionPop = ui.Animate(&ui.Transition{
		Animation: ui.Snappy,
		Colors:    true,
		Opacity:   true,
		Pose:      true,
	})

	// MotionEnter 和 MotionExit 配合 MotionPop：从下方 4 DIP 淡入，
	// 退出时回到下方并淡出。
	MotionEnter = style.Enter(style.Opacity(0), style.Y(4))
	MotionExit  = style.Exit(style.Opacity(0), style.Y(4))

	// MotionFade 是空态、图标和选择器显隐用的短淡入淡出，同时跟颜色
	// 与位置过渡。位置过渡让返回箭头出现/消失时，模式图标和输入框平滑
	// 让位，而不是瞬间跳动。它不用弹簧，退出也更短。
	MotionFade = ui.Animate(&ui.Transition{
		Animation:    ui.Animation{Duration: MotionFast, Ease: ui.EaseOut},
		Colors:       true,
		Opacity:      true,
		Position:     true,
		ExitDuration: 80 * time.Millisecond,
	})

	// MotionVisibility 把 MotionFade 与淡入淡出状态打包，供只改变显隐的
	// 元素使用。
	MotionVisibility = style.Of(
		MotionFade,
		style.Enter(style.Opacity(0)),
		style.Exit(style.Opacity(0)),
	)

	// MotionScroll 是键盘选中项滚入视野的曲线，避免列表直接跳过去。
	MotionScroll = ui.Animation{Duration: MotionBase, Ease: ui.EaseOut}
)
