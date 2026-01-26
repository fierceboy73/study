package library

import (
	"encoding/json"
	"errors"
	"time"
)

type BookDTO struct {
	Title  string `json:"title"`
	Author string `json:"author"`
	Pages  int    `json:"pages"`
}

type ErrorDTO struct {
	Message string
	Time    time.Time
}

func NewErrorDTO(message string) ErrorDTO {
	return ErrorDTO{
		Message: message,
		Time:    time.Now(),
	}
}

func (e ErrorDTO) ToString() string {

	b, _ := json.MarshalIndent(e, "", "    ")
	return string(b)
}

func (b BookDTO) ValidateForCreate() error {
	if b.Title == "" {
		return errors.New("title is empty")
	}
	if b.Author == "" {
		return errors.New("author is empty")
	}
	if b.Pages == 0 {
		return errors.New("pages cannot be 0")
	}
	return nil
}
