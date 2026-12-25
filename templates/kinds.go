package templates

import "slices"

// Kind 描述一种可生成的项目类型，对应模板目录 <Name>/。
type Kind struct {
	Name  string
	Short string
}

var kinds = []Kind{
	{Name: "web", Short: "HTTP web service (gin + gorm)"},
}

// Kinds 返回所有支持的项目类型。
func Kinds() []Kind {
	return slices.Clone(kinds)
}

// FindKind 按名称查找项目类型。
func FindKind(name string) (Kind, bool) {
	for _, k := range kinds {
		if k.Name == name {
			return k, true
		}
	}
	return Kind{}, false
}
