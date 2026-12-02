package main

import (
	"testing"

	"github.com/egoist/mygo/transfer"
)

// TestASecretCopyIsNotRecorded covers what a password manager says of its copy:
// the concealed type among the formats offered, which the history must heed
// however the copy otherwise looks.
func TestASecretCopyIsNotRecorded(t *testing.T) {
	secret := []transfer.Format{transfer.Text, concealedType}
	if !saysSecret(secret) {
		t.Error("a copy marked secret was not seen as one")
	}
	// A password manager usually offers the text alone as well, in a different
	// order, and sometimes the marker first.
	if !saysSecret([]transfer.Format{concealedType, transfer.Text}) {
		t.Error("the marker first was not seen")
	}
	// Everything else is recorded.
	for _, formats := range [][]transfer.Format{
		{transfer.Text},
		{transfer.Text, transfer.HTML},
		{transfer.PNG},
		{},
	} {
		if saysSecret(formats) {
			t.Errorf("%v was taken for a secret copy", formats)
		}
	}
}
