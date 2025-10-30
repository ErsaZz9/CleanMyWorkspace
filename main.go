package main

import (
	"fmt"
	m "github.com/Mentor-Paris/CleanMyWorkspace"
	clean "CleanMyWorkSpace/Clean"
)

func main() {
	ws := m.GenererateWorkSpace()
	if ws == nil {
		fmt.Println("workspace = nil")
		return
	}

	cleaned := clean.CleanWorkSpace(ws)
	if cleaned == nil {
		fmt.Println("cleaned workspace = nil")
		return
	}

	grid := *cleaned
	for _, row := range grid {
		fmt.Print("|")
		for _, cell := range row {
			if cell == nil {
				fmt.Print("nil|")
			} else {
				fmt.Print(*cell + "|")
			}
		}
		fmt.Println()
	}
}