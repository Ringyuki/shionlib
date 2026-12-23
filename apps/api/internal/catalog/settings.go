package catalog

import (
	"github.com/Ringyuki/shionlib/apps/api/internal/setting"
)

var (
	ChangesBatch = setting.Int(setting.Spec[int]{
		Name:        "catalog.changes_batch",
		Label:       "每次获取的变更条数",
		Description: "从数据源增量获取变更时，每页的条目数量；核对每日快照时，每批比对的条目数量也取此值。",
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
