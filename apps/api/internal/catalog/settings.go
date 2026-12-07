package catalog

import (
	"time"

	"github.com/Ringyuki/shionlib/apps/api/internal/setting"
)

var (
	RefreshInterval = setting.Duration(setting.Spec[time.Duration]{
		Name:        "catalog.refresh_interval",
		Label:       "条目重新同步间隔",
		Description: "距上次同步超过该时长的条目将重新从数据源获取。",
		Default:     7 * 24 * time.Hour, Min: time.Hour, Max: 365 * 24 * time.Hour,
	})
	RefreshBatch = setting.Int(setting.Spec[int]{
		Name:        "catalog.refresh_batch",
		Label:       "每轮重新同步的条目数",
		Description: "定时任务每次加入队列重新同步的条目数量。",
		Default:     50, Min: 1, Max: 1000,
	})
	ChangesBatch = setting.Int(setting.Spec[int]{
		Name:        "catalog.changes_batch",
		Label:       "每次获取的变更条数",
		Description: "从数据源增量获取变更时，每页的条目数量；从快照起步时，每批核对的条目数量也取此值。",
		Default:     200, Min: 1, Max: 500,
	})
	ShownLanguages = setting.Text(setting.Spec[string]{
		Name:        "catalog.shown_languages",
		Label:       "同步后显示的原始语言",
		Description: "每个游戏在第一次同步时判定一次：原始语言与其中一行相同或未注明的保持原状，其余没有资源的游戏设为隐藏。已判定的游戏不再改动，可在「游戏」页改为显示。每行一个语言代码，例如 ja、zh-Hans、en。",
		Default:     "ja\nzh\nzh-Hans\nzh-Hant",
		MaxLength:   500,
	})
)
