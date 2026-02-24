package richerror

import (
	"github.com/pkg/errors"
)

type Error struct {
	Label   string
	Wrapped error
	IsFatal bool
}

func (err *Error) Wrap(msg string) *Error {
	if err == nil {
		return nil
	}
	err.Wrapped = errors.Wrap(err.Wrapped, msg)
	return err
}

func (err *Error) Wrapf(format string, msg string) *Error {
	if err == nil {
		return nil
	}
	err.Wrapped = errors.Wrapf(err.Wrapped, format, msg)
	return err
}

func (err *Error) Error() string {
	if err == nil {
		return ""
	}
	return err.Wrapped.Error()
}

func WrapBasic(err error, isFatal bool, label string, wrapMsg string) *Error {
	if err == nil {
		return nil
	}
	if wrapMsg != "" {
		err = errors.Wrap(err, wrapMsg)
	}
	return &Error{
		IsFatal: isFatal,
		Label:   label,
		Wrapped: err,
	}
}

func New(err error, label string) *Error {
	return WrapBasic(err, false, label, "")
}

func NewFatal(err error, label string) *Error {
	return WrapBasic(err, true, label, "")
}

func Wrap(err error, label string, wrapMsg string) *Error {
	return WrapBasic(err, false, label, wrapMsg)
}

func WrapFatal(err error, label string, wrapMsg string) *Error {
	return WrapBasic(err, true, label, wrapMsg)
}
