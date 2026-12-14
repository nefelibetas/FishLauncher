package launcher

import "time"

type ItemId string

// ContentItem 是 ContentPane 展示的一行，可以是任意类型。
type ContentItem struct {
	Id         ItemId
	Icon       []byte
	Name       string
	Path       string
	Size       int64
	LatestTime time.Time
}
