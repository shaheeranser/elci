//go:build !linux

package main

func controlVerbs() map[string]verbFunc {
	return nil
}
