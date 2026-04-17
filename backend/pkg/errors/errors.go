package errors

import (
	"fmt"

	goerrors "github.com/go-errors/errors"
)

// Error кастомная ошибка с трейсом
type Error struct {
	Err   error
	Stack *goerrors.Error
	Code  string
}

func (e *Error) Error() string {
	if e.Err != nil {
		return e.Err.Error()
	}
	return ""
}

// New создает новую ошибку
func New(message string) *Error {
	return &Error{
		Err:   fmt.Errorf(message),
		Stack: goerrors.New(message),
	}
}

// Newf создает форматированную ошибку
func Newf(format string, args ...interface{}) *Error {
	msg := fmt.Sprintf(format, args...)
	return &Error{
		Err:   fmt.Errorf(msg),
		Stack: goerrors.New(msg),
	}
}

// Wrap оборачивает существующую ошибку
func Wrap(err error, message string) *Error {
	if err == nil {
		return nil
	}
	return &Error{
		Err:   fmt.Errorf("%s: %w", message, err),
		Stack: goerrors.New(message),
	}
}

// Wrapf оборачивает существующую ошибку с форматированием
func Wrapf(err error, format string, args ...interface{}) *Error {
	if err == nil {
		return nil
	}
	msg := fmt.Sprintf(format, args...)
	return &Error{
		Err:   fmt.Errorf("%s: %w", msg, err),
		Stack: goerrors.New(msg),
	}
}

// GetStack возвращает стек-трейс
func GetStack(err error) string {
	if e, ok := err.(*Error); ok && e.Stack != nil {
		return string(e.Stack.Stack())
	}
	return ""
}

// Is проверяет тип ошибки
func Is(err error, target error) bool {
	if e, ok := err.(*Error); ok {
		return e.Err == target
	}
	return err == target
}

// Стандартные ошибки
var (
	ErrNotFound       = New("resource not found")
	ErrUnauthorized   = New("unauthorized")
	ErrForbidden      = New("forbidden")
	ErrInvalidInput   = New("invalid input")
	ErrDuplicate      = New("duplicate entry")
	ErrInternalServer = New("internal server error")
	ErrDatabase       = New("database error")
)
