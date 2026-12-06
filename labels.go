package main

import (
	"github.com/egoist/mygo/ui"

	"github.com/szluyu99/clipdeck/locales"
)

// The words of the panel, said once for the language the app shows rather than
// once per row and per frame. Saying one takes the app's language, which reads
// its languages each time: a frame showing the same words on five rows pays for
// each of them, and the words change only when the language does.
type labels struct {
	lang                                    string // the language they are said in
	said                                    bool   // false before they are said at all
	search, pin, unpin, pinned              string
	pinRow, unpinRow, deleteRow             string
	moveUp, moveDown, editRow, openSettings string
	hintPaste, hintCopy                     string
	hintHistory, hintSnippet                string
	emptyMatch, emptyHistory, emptySnippets string
	cardPicture, cardCut                    string
	editorTitle, save, cancel, editHint     string
	fieldTitle, fieldBody                   string
	fromApp                                 string
	openLink                                string
	hintFiles, revealFiles, filesGoneTag    string
	openFiles, previewFiles, copyPaths      string
	openPicture, previewPicture, openFolder string
	copyAsFile                              string
	copyAs, editCopy                        string
	clearFrom                               string
	onlyFrom                                string
}

// said returns the words of the panel in the language it shows, saying them
// again only when that language is another.
func (a *app) said(c *ui.Context) *labels {
	lang := c.Locale()
	if a.labels.said && a.labels.lang == lang {
		return &a.labels
	}
	a.labels = labels{
		said:           true,
		lang:           lang,
		search:         locales.SearchPlaceholder(),
		pin:            locales.PinPanel(),
		unpin:          locales.UnpinPanel(),
		pinned:         locales.PinnedMark(),
		pinRow:         locales.PinRow(),
		unpinRow:       locales.UnpinRow(),
		deleteRow:      locales.DeleteRow(),
		moveUp:         locales.MoveUpRow(),
		moveDown:       locales.MoveDownRow(),
		editRow:        locales.EditRow(),
		openSettings:   locales.OpenSettings(),
		hintPaste:      locales.HintPaste(),
		hintCopy:       locales.HintCopy(),
		hintHistory:    locales.HintHistoryKeys(),
		hintSnippet:    locales.HintSnippetKeys(),
		emptyMatch:     locales.EmptyMatch(),
		emptyHistory:   locales.EmptyHistory(),
		emptySnippets:  locales.EmptySnippets(),
		cardPicture:    locales.CardPicture(),
		cardCut:        locales.CardCut(),
		editorTitle:    locales.EditSnippet(),
		save:           locales.Save(),
		cancel:         locales.Cancel(),
		editHint:       locales.EditHint(),
		fieldTitle:     locales.FieldTitle(),
		fieldBody:      locales.FieldBody(),
		fromApp:        locales.From("%s"),
		openLink:       locales.OpenLink(),
		hintFiles:      locales.HintFileKeys(),
		revealFiles:    locales.RevealFiles(),
		filesGoneTag:   locales.FilesGoneTag(),
		openFiles:      locales.OpenFiles(),
		previewFiles:   locales.PreviewFiles(),
		copyPaths:      locales.CopyPaths(),
		openPicture:    locales.OpenPicture(),
		previewPicture: locales.PreviewPicture(),
		openFolder:     locales.OpenFolder(),
		copyAsFile:     locales.CopyAsFile(),
		copyAs:         locales.CopyAsMenu(),
		editCopy:       locales.EditCopyRow(),
		clearFrom:      locales.ClearFrom(),
		onlyFrom:       locales.OnlyFrom(),
	}
	return &a.labels
}
