package i18n

import "golang.org/x/sys/windows"

func systemLanguages() []string {
	l, _ := windows.GetUserPreferredUILanguages(windows.MUI_LANGUAGE_NAME)
	return l
}
