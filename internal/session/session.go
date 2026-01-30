package session

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type Conversation struct {
	Title         string
	FilePath      string
	Cwd           string
	LastTimestamp time.Time
	InProgress    bool
}

func FindSessionFiles(baseDir string, now time.Time, days int) ([]string, error) {
	var files []string
	cutoff, hasCutoff := cutoffDate(now, days)
	walkErr := filepath.WalkDir(baseDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, relErr := filepath.Rel(baseDir, path)
		if relErr != nil {
			return relErr
		}
		if d.IsDir() {
			if hasCutoff {
				parts := strings.Split(filepath.ToSlash(rel), "/")
				if len(parts) >= 3 {
					if date, ok := parseDate(parts[0], parts[1], parts[2], now.Location()); ok {
						if date.Before(cutoff) {
							return filepath.SkipDir
						}
					}
				}
			}
			return nil
		}
		name := d.Name()
		if strings.HasPrefix(name, "rollout-") && strings.HasSuffix(name, ".jsonl") {
			if hasCutoff {
				parts := strings.Split(filepath.ToSlash(rel), "/")
				if len(parts) < 4 {
					return nil
				}
				date, ok := parseDate(parts[0], parts[1], parts[2], now.Location())
				if !ok || date.Before(cutoff) || date.After(startOfDay(now)) {
					return nil
				}
			}
			files = append(files, path)
		}
		return nil
	})
	if errors.Is(walkErr, os.ErrNotExist) {
		return nil, nil
	}
	return files, walkErr
}

func TitleFromPath(baseDir, path string) string {
	rel, err := filepath.Rel(baseDir, path)
	if err != nil {
		return strings.TrimSuffix(path, ".jsonl")
	}
	rel = filepath.ToSlash(rel)
	return strings.TrimSuffix(rel, ".jsonl")
}

func cutoffDate(now time.Time, days int) (time.Time, bool) {
	if days <= 0 {
		return time.Time{}, false
	}
	start := startOfDay(now)
	return start.AddDate(0, 0, -(days - 1)), true
}

func startOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

func parseDate(yearStr, monthStr, dayStr string, loc *time.Location) (time.Time, bool) {
	year, err := strconv.Atoi(yearStr)
	if err != nil {
		return time.Time{}, false
	}
	month, err := strconv.Atoi(monthStr)
	if err != nil {
		return time.Time{}, false
	}
	day, err := strconv.Atoi(dayStr)
	if err != nil {
		return time.Time{}, false
	}
	date := time.Date(year, time.Month(month), day, 0, 0, 0, 0, loc)
	if date.Year() != year || int(date.Month()) != month || date.Day() != day {
		return time.Time{}, false
	}
	return date, true
}

type jsonLine struct {
	Timestamp string          `json:"timestamp"`
	Type      string          `json:"type"`
	Payload   json.RawMessage `json:"payload"`
}

type lineInfo struct {
	Timestamp   time.Time
	Type        string
	PayloadType string
	Role        string
}

type sessionMetaPayload struct {
	Cwd string `json:"cwd"`
}

type responsePayload struct {
	Type string `json:"type"`
	Role string `json:"role"`
}

type eventPayload struct {
	Type string `json:"type"`
}

func ParseSessionFile(path string, now time.Time) (string, time.Time, bool, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", time.Time{}, true, err
	}
	defer file.Close()

	cwd := ""
	var lastTimestamp time.Time
	var lastInfo lineInfo
	lastInfoOK := false
	var responseMessages []lineInfo

	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 64*1024), 10*1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		info, ok, metaCwd := parseLineInfo(line)
		if !ok {
			lastInfoOK = false
			continue
		}
		lastInfo = info
		lastInfoOK = true
		if !info.Timestamp.IsZero() {
			lastTimestamp = info.Timestamp
		}
		if metaCwd != "" {
			cwd = metaCwd
		}
		if info.Type == "response_item" && info.PayloadType == "message" && (info.Role == "assistant" || info.Role == "user") {
			responseMessages = append(responseMessages, info)
		}
	}
	if err := scanner.Err(); err != nil && !errors.Is(err, io.EOF) {
		return cwd, lastTimestamp, true, err
	}

	if !lastInfoOK && len(responseMessages) == 0 && lastTimestamp.IsZero() {
		return cwd, lastTimestamp, true, nil
	}

	if !lastInfoOK {
		return cwd, lastTimestamp, true, nil
	}

	inProgress := computeInProgress(lastInfo, responseMessages, now)
	return cwd, lastTimestamp, inProgress, nil
}

func parseLineInfo(line string) (lineInfo, bool, string) {
	var jl jsonLine
	if err := json.Unmarshal([]byte(line), &jl); err != nil {
		return lineInfo{}, false, ""
	}

	info := lineInfo{
		Type: jl.Type,
	}
	if ts, ok := parseTimestampString(jl.Timestamp); ok {
		info.Timestamp = ts
	}

	switch jl.Type {
	case "session_meta":
		var payload sessionMetaPayload
		if err := json.Unmarshal(jl.Payload, &payload); err != nil {
			return info, true, ""
		}
		return info, true, payload.Cwd
	case "response_item":
		var payload responsePayload
		if err := json.Unmarshal(jl.Payload, &payload); err != nil {
			return info, true, ""
		}
		info.PayloadType = payload.Type
		info.Role = payload.Role
	case "event_msg":
		var payload eventPayload
		if err := json.Unmarshal(jl.Payload, &payload); err != nil {
			return info, true, ""
		}
		info.PayloadType = payload.Type
	}

	return info, true, ""
}

func computeInProgress(lastInfo lineInfo, responseMessages []lineInfo, now time.Time) bool {
	if lastInfo.Type == "event_msg" && lastInfo.PayloadType == "turn_aborted" {
		return false
	}
	if lastInfo.Type == "event_msg" && lastInfo.PayloadType == "token_count" {
		return false
	}
	if lastInfo.Type == "response_item" && lastInfo.PayloadType == "message" && lastInfo.Role == "assistant" {
		return false
	}
	if lastInfo.Type == "response_item" && lastInfo.PayloadType == "message" && lastInfo.Role == "user" {
		if !lastInfo.Timestamp.IsZero() && lastInfo.Timestamp.Before(now.Add(-10*time.Second)) {
			return false
		}
	}

	for i := len(responseMessages) - 1; i >= 0; i-- {
		switch responseMessages[i].Role {
		case "assistant":
			return false
		case "user":
			return true
		}
	}

	return true
}

func parseTimestampString(value string) (time.Time, bool) {
	if value == "" {
		return time.Time{}, false
	}
	if ts, err := time.Parse(time.RFC3339Nano, value); err == nil {
		return ts, true
	}
	if ts, err := time.Parse(time.RFC3339, value); err == nil {
		return ts, true
	}
	return time.Time{}, false
}
