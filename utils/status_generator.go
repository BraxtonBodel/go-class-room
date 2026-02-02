package utils

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// Challenge represents a single coding task completion
type Challenge struct {
	Title      string
	Date       string
	Difficulty string // "Easy", "Medium", "Hard"
	Code       string // The actual source code content
}

// GenerateFrontendData creates a JS file with rich object data
func GenerateFrontendData(xp int, level int, completedChallenges []Challenge) {
	path := "frontend/progress_data.js"

	// Create a wrapper struct for JSON marshaling
	data := struct {
		XP         int         `json:"xp"`
		Level      int         `json:"level"`
		Challenges []Challenge `json:"challenges"`
		LastUpdate string      `json:"lastUpdate"`
	}{
		XP:         xp,
		Level:      level,
		Challenges: completedChallenges,
		LastUpdate: time.Now().Format("2006-01-02 15:04:05"),
	}

	// Marshaling to JSON is safer and easier than manual string formatting
	jsonData, err := json.MarshalIndent(data, "", "    ")
	if err != nil {
		fmt.Println("Error marshaling data:", err)
		return
	}

	// Wrap in window assignment
	jsContent := fmt.Sprintf("window.goProgress = %s;", string(jsonData))

	err = os.WriteFile(path, []byte(jsContent), 0644)
	if err != nil {
		fmt.Println("Error updating frontend data:", err)
		return
	}

	fmt.Println("✅ Frontend Data Synced (Rich Metadata)!")
}
