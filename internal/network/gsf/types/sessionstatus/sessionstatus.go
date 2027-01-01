//go:generate go tool stringer -type=SessionStatus

package sessionstatus

type SessionStatus int32

const (
	IN_PROGRESS SessionStatus = iota
	LOGGED_OUT
	TIMED_OUT
	FORCED_LOGOUT
	LOGOUT_IN_PROGRESS
	INCORRECT_PASSWORD
	INVALID_LOGIN
	SYSTEM_ERROR
	USER_NOT_ACTIVE
	USER_UNAPPROVED
	ACCOUNT_EXPIRED
	USER_EXISTS
)
