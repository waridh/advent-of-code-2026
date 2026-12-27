/* this file contains the
 */

package main

type ID string

type Expr interface {
	ID() ID
	isExpr()
}

type At struct {
	id ID
	X  int
	Y  int
}

type Between struct {
	id   ID
	Pair [2]ID
}

type From struct {
	id  ID
	X   int
	Y   int
	Ref ID
}

func (Between) isExpr() {}
func (At) isExpr()      {}
func (From) isExpr()    {}
func (b Between) ID() ID {
	return b.id
}
func (a At) ID() ID {
	return a.id
}
func (f From) ID() ID {
	return f.id
}
