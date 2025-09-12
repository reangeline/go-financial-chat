package message

import (
	"errors"
	"strings"
)

const (
	MaxContentLen = 1000
)

var (
	ErrEmptyContent   = errors.New("content must not be empty")
	ErrContentTooLong = errors.New("content too long")
)

type Content struct {
	v string
}

func NewContent(s string) (Content, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return Content{}, ErrEmptyContent
	}
	if len(s) > MaxContentLen {
		return Content{}, ErrContentTooLong
	}
	return Content{v: s}, nil
}

func (c Content) String() string { return c.v }
