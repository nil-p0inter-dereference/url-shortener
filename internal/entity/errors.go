package entity

import "errors"

var ErrUnknownID = BadRequest{errors.New("unknown id")}

var ErrUnknownUID = BadRequest{errors.New("unknown uid")}

type BadRequest struct {
	Err error
}

type ErrConflict struct {
	Err error
}

func (err BadRequest) Error() string {
	return "bad request: " + err.Err.Error()
}

func (err BadRequest) Unwrap() error {
	return err.Err
}

func (err ErrConflict) Error() string {
	return "conflict: " + err.Err.Error()
}

func (err ErrConflict) Unwrap() error {
	return err.Err
}
