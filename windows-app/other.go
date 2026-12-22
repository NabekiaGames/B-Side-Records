//go:build !windows

package main

import "fmt"

func browsers() []string     { return []string{"/usr/bin/google-chrome"} }
func openAny(p string) error { return fmt.Errorf("no browser") }
func tell(s string)          { fmt.Println(s) }
