/* this file contains the representation of the different commands that are a part of day 5
 */

package main

// we need to make representations for the buttons

type Button interface {
	isButton()
}

type Append struct {
	value int
}

func (Append) isButton() {}

type Mult struct {
	value int
}

func (Mult) isButton() {}

type Div struct {
	value int
}

func (Div) isButton() {}

type Convert struct {
	from int
	to   int
}

func (Convert) isButton() {}

type Oct struct{}

func (Oct) isButton() {}

type Bksp struct{}

func (Bksp) isButton() {}
