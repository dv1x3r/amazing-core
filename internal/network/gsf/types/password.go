package types

// Password is a player password, hidden from the logs.
type Password string

func (Password) String() string {
	return "***"
}

func (Password) MarshalJSON() ([]byte, error) {
	return []byte(`"***"`), nil
}
