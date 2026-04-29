package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
)

func main() {
	// Regex for hex pointers (0x... or 8+ digit hex)
	memRegex := regexp.MustCompile(`\b(0x[0-9a-fA-F]+)\b|\b([0-9a-fA-F]{8,})\b`)

	// ANSI Color Palette (256-color mode)
	palette := []string{
		"\033[38;5;81m",  // Cyan
		"\033[38;5;214m", // Orange
		"\033[38;5;118m", // Green
		"\033[38;5;201m", // Pink/Magenta
		"\033[38;5;226m", // Yellow
		"\033[38;5;161m", // Reddish
		"\033[38;5;141m", // Purple
	}

	colorMap := make(map[string]string)
	colorIdx := 0
	reset := "\033[0m"

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := scanner.Text()

		output := memRegex.ReplaceAllStringFunc(line, func(match string) string {
			color, exists := colorMap[match]
			if !exists {
				color = palette[colorIdx%len(palette)]
				colorMap[match] = color
				colorIdx++
			}
			return color + match + reset
		})

		fmt.Println(output)
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Error reading stdin: %v\n", err)
		os.Exit(1)
	}
}
