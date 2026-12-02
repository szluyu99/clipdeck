package main

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"

	"github.com/szluyu99/clipdeck/locales"
)

// languageControl picks the language of the whole app: the one it follows from
// the system, or one of its catalogs', named in that language ("简体中文",
// "English"), as people know their own.
//
// The list is made once: asking the app for its languages and the language it
// chose takes the main thread, which a panel being built is already on, and the
// languages do not change as the app runs.
func (a *app) languageControl(c *ui.Context) {
	a.languagesOnce.Do(func() {
		if a.win == nil {
			// Under go test there is no app to ask, and asking waits for one.
			a.languageTags, a.languageNames = []string{""}, []string{locales.LanguageSystem()}
			return
		}
		a.languageTags = []string{""}
		a.languageNames = []string{locales.LanguageSystem()}
		for _, tag := range mygo.App.Languages() {
			if name := i18n.Autonym(tag); name != "" {
				a.languageTags = append(a.languageTags, tag)
				a.languageNames = append(a.languageNames, name)
			}
		}
		a.chosen = mygo.App.ChosenLocale()
	})
	name := a.languageNames[0]
	for k, tag := range a.languageTags {
		if tag != "" && tag == a.chosen {
			name = a.languageNames[k]
		}
	}
	if ui.Select(c, &name, a.languageNames).Width(150).Label(locales.RowLanguage()).Changed() {
		for k, n := range a.languageNames {
			if n == name {
				mygo.App.SetLocale(a.languageTags[k])
				a.chosen = a.languageTags[k]
			}
		}
	}
}
