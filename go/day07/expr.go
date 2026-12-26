/* this file contains the
 */

package main

type ID string

type Expr interface {
	isExpr()
}

type At struct {
	X int
	Y int
}

type Between struct {
	Pair [2]ID
}

type From struct {
	X   int
	Y   int
	Ref ID
}

func (Between) isExpr()
func (At) isExpr()
func (From) isExpr()
