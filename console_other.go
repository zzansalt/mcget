//go:build !windows

package main

func configureConsole() func() {
	return func() {}
}
