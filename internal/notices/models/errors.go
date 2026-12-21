package models

import "errors"

var (
	ErrInvalidCursor       = errors.New("cursor is not one this list gave out")
	ErrInvalidAnnouncement = errors.New("an announcement needs an audience of everyone, brands or publishers, a title of 1 to 120 characters and a body of 1 to 4000")
)
