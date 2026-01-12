package utils

import (
	"fmt"
	"os"
)

// Penting Untuk Dibaca
// fungsi ini kurang lebih megambil raw array dari args yang dikirimkan via cli
func Argsparse(startArgs int) []string {
	args := os.Args[startArgs:]
	if len(args) < 1 {
		fmt.Println("oke")
		return []string{}
	}

	return args
}

// Penting Untuk Dibaca
func SelectedArgs(target int) string {
	args := Argsparse(0)

	if len(args) == 0 {
		return "error: no args"
	}

	if target < 0 || target >= len(args) {
		return "error: index out of range"
	}

	return args[target]
}
