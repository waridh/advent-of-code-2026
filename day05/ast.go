package main

type Command interface {
	isCommand()
}

// [oct]
type Oct struct{}

func (Oct) isCommand() {}

// [bksp]
type Bksp struct{}

func (Bksp) isCommand() {}

// [A->B]
type Map struct {
	before int
	after  int
}

func (Map) isCommand() {}

// [/A]
type Div struct {
	value int
}

func (Div) isCommand() {}

// [*A]
type Mult struct {
	value int
}

func (Mult) isCommand() {}

// [A]
type Append struct {
	value int
}

func (Append) isCommand() {}
