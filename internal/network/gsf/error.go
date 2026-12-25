package gsf

import "github.com/dv1x3r/amazing-core/internal/network/gsf/types/appcode"

// Error is a handler error the server sends to the client as the error response,
// it keeps the connection, any other handler error closes it.
type Error struct {
	err     error
	appCode appcode.AppCode
}

func NewError(err error, appCode appcode.AppCode) error {
	return Error{
		err:     err,
		appCode: appCode,
	}
}

func (e Error) Error() string {
	return e.err.Error()
}

func (e Error) Unwrap() error {
	return e.err
}

func (e Error) AppCode() appcode.AppCode {
	return e.appCode
}
