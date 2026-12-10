package main

type Command interface {
	isCommand()
}

type Oct struct{}

func (Oct) isCommand() {}

type Bksp struct{}

func (Bksp) isCommand() {}

// [A->B]
type Map struct {
	before int
	after  int
}

func (Map) isCommand() {}

type Div struct{}
