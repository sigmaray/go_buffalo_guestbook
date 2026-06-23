package grifts

import (
	"fmt"
	"strings"
)

func printTable(headers []string, rows [][]string) {
	if len(headers) == 0 {
		return
	}

	widths := make([]int, len(headers))
	for i, h := range headers {
		widths[i] = len(h)
	}
	for _, row := range rows {
		for i, cell := range row {
			if i < len(widths) && len(cell) > widths[i] {
				widths[i] = len(cell)
			}
		}
	}

	fmt.Println(tableBorder(widths, "┌", "┬", "┐"))
	fmt.Println(tableRow(headers, widths))
	fmt.Println(tableBorder(widths, "├", "┼", "┤"))
	for _, row := range rows {
		fmt.Println(tableRow(row, widths))
	}
	fmt.Println(tableBorder(widths, "└", "┴", "┘"))
}

func tableBorder(widths []int, left, mid, right string) string {
	parts := make([]string, len(widths))
	for i, w := range widths {
		parts[i] = strings.Repeat("─", w+2)
	}
	return left + strings.Join(parts, mid) + right
}

func tableRow(cells []string, widths []int) string {
	parts := make([]string, len(widths))
	for i, w := range widths {
		cell := ""
		if i < len(cells) {
			cell = cells[i]
		}
		parts[i] = " " + padRight(cell, w) + " "
	}
	return "│" + strings.Join(parts, "│") + "│"
}

func padRight(s string, width int) string {
	if len(s) >= width {
		return s
	}
	return s + strings.Repeat(" ", width-len(s))
}
