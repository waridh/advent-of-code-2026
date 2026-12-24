package main

type ErrParseFailure struct {
	Msg string
}

func (e ErrParseFailure) Error() string {
	return e.Msg
}
