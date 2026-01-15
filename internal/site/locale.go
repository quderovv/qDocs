package site

import "strings"

type Locale struct {
	Lang              string
	SearchPlaceholder string
	TocTitle          string
	TocEmpty          string
	ThemeToggleLabel  string
	LangUnsupported   string
	BackHome          string
	NotFoundTitle     string
	NotFoundDesc      string
	CalloutWarning    string
	CalloutInfo       string
	CalloutTip        string
	CalloutDanger     string
	CalloutNote       string
}

func GetLocale(lang string) Locale {
	base := Locale{
		Lang:              lang,
		SearchPlaceholder: "Search",
		TocTitle:          "Contents",
		TocEmpty:          "No sections",
		ThemeToggleLabel:  "Toggle theme",
		LangUnsupported:   "This language is not supported!",
		BackHome:          "Back to home",
		NotFoundTitle:     "404",
		NotFoundDesc:      "Page not found.",
		CalloutWarning:    "Warning",
		CalloutInfo:       "Info",
		CalloutTip:        "Tip",
		CalloutDanger:     "Danger",
		CalloutNote:       "Note",
	}
	switch strings.ToLower(lang) {
	case "ru":
		base.SearchPlaceholder = "Поиск"
		base.TocTitle = "Оглавление"
		base.TocEmpty = "Нет секций"
		base.ThemeToggleLabel = "Сменить тему"
		base.LangUnsupported = "Этот язык не поддерживается!"
		base.BackHome = "Вернуться на главную"
		base.NotFoundDesc = "Страница не найдена."
		base.CalloutWarning = "Предупреждение"
		base.CalloutInfo = "Информация"
		base.CalloutTip = "Совет"
		base.CalloutDanger = "Опасность"
		base.CalloutNote = "Заметка"
	}
	return base
}
