//go:build !darwin

package main

import "errors"

// recognizeText would read the text in a picture. Only macOS has a reader the
// app can ask without bringing one of its own; elsewhere pictures are found
// by their names alone.
func recognizeText([]byte) (pictureText, error) {
	return pictureText{}, errors.New("text in pictures is read on macOS only")
}
