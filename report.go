package main

import (
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
)

/* Report */

func (w *Walks) Report() {

	clearScreen()

	fmt.Println(Bold + Blue + "VK-WALKING" + Reset)
	fmt.Println(("------------------------"))

	w.walksPerYear()
	fmt.Println()
	w.lastTenEntries()
}

/* Helper Functions */
func (w *Walks) lastTenEntries() {
	if len(w.Walks) == 0 {
		fmt.Println("No walks yet.")
		return
	}

	entries := w.Walks[max(0, len(w.Walks)-10):]

	// Find the longest distance and longest time among these entries
	farthest, bestKm := -1, 0.0
	slowest, bestSec := -1, 0
	hungriest, bestCal := -1, 0
	for i, e := range entries {
		km, err := strconv.ParseFloat(fmt.Sprint(e.Distance), 64)
		if err == nil && km >= bestKm {
			farthest, bestKm = i, km
		}
		sec, err := parseSeconds(fmt.Sprint(e.Duration))
		if err == nil && sec >= bestSec {
			slowest, bestSec = i, sec
		}

		cal, err := strconv.Atoi(fmt.Sprint(e.Calories))
		if err == nil && cal >= bestCal {
			hungriest, bestCal = i, cal
		}
	}

	line := strings.Repeat("─", 48)

	fmt.Println(Bold + Blue + "LAST WALKS" + Reset)
	fmt.Println(line)
	fmt.Printf("%s%-4s  %-10s  %9s  %8s  %9s%s\n",
		Bold, "ID", "DATE", "DISTANCE", "TIME", "CALORIES", Reset)
	fmt.Println(line)

	for i, e := range entries {
		distance := fmt.Sprint(e.Distance)
		if km, err := strconv.ParseFloat(distance, 64); err == nil {
			distance = fmt.Sprintf("%.2f km", km)
		}

		duration := fmt.Sprint(e.Duration)
		if sec, err := parseSeconds(duration); err == nil {
			duration = formatTime(sec)
		}

		row := fmt.Sprintf("%-4v  %-10v  %9s  %8s  %4v kcal",
			e.Id, e.Date, distance, duration, e.Calories)

		var labels []string
		color := ""
		if i == len(entries)-1 {
			labels, color = append(labels, "latest"), Yellow
		}
		if i == farthest {
			labels, color = append(labels, "distance"), Green
		}
		if i == slowest {
			labels, color = append(labels, "time"), Cyan
		}
		if i == hungriest {
			labels, color = append(labels, "calories"), Orange
		}
		if len(labels) > 1 {
			color = Purple
		}

		if len(labels) > 0 {
			row = Bold + color + row + "  ★ " + strings.Join(labels, ", ") + Reset
		}
		fmt.Println(row)
	}
	fmt.Println(line)
}

func clearScreen() {

	var c *exec.Cmd

	if runtime.GOOS == "windows" {
		c = exec.Command("cmd", "/c", "cls")
	} else {
		c = exec.Command("clear")
	}

	c.Stdout = os.Stdout

	if err := c.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "Error clearing screen:", err)
	}
}

/* Walks per Year */

var yearPattern = regexp.MustCompile(`\b(19|20)\d{2}\b`)

func parseSeconds(s string) (int, error) {
	total := 0
	for _, part := range strings.Split(s, ":") {
		n, err := strconv.Atoi(part)
		if err != nil {
			return 0, err
		}
		total = total*60 + n
	}
	return total, nil
}

func formatTime(sec int) string {
	return fmt.Sprintf("%dh %02dm", sec/3600, sec%3600/60)
}

func (w *Walks) walksPerYear() {
	if len(w.Walks) == 0 {
		return
	}

	counts := make(map[string]int)
	distances := make(map[string]float64)
	times := make(map[string]int)
	totalKm := 0.0
	totalSec := 0

	for _, e := range w.Walks {
		year := yearPattern.FindString(fmt.Sprint(e.Date))
		if year == "" {
			year = "Unknown"
		}
		counts[year]++

		km, err := strconv.ParseFloat(fmt.Sprint(e.Distance), 64)
		if err != nil {
			notice(fmt.Sprintf("walk %v: invalid distance %q", e.Id, fmt.Sprint(e.Distance)))
		} else {
			distances[year] += km
			totalKm += km
		}

		sec, err := parseSeconds(fmt.Sprint(e.Duration))
		if err != nil {
			notice(fmt.Sprintf("walk %v: invalid duration %q", e.Id, fmt.Sprint(e.Duration)))
		} else {
			times[year] += sec
			totalSec += sec
		}
	}

	years := make([]string, 0, len(counts))
	for y := range counts {
		years = append(years, y)
	}
	sort.Strings(years)

	line := strings.Repeat("─", 39)

	fmt.Println(Bold + Blue + "WALKS BY YEAR" + Reset)
	fmt.Println(line)
	fmt.Printf("%s%-7s %7s %12s %10s%s\n", Bold, "YEAR", "WALKS", "DISTANCE", "TIME", Reset)
	fmt.Println(line)
	for _, y := range years {
		fmt.Printf("%s%-7s%s %7d %9.2f km %10s\n",
			Cyan, y, Reset, counts[y], distances[y], formatTime(times[y]))
	}
	fmt.Println(line)
	fmt.Printf("%s%-7s %7d %9.2f km %10s%s\n",
		Bold+Green, "TOTAL", len(w.Walks), totalKm, formatTime(totalSec), Reset)
}
