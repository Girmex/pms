package utils

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"pms-backend/internal/ports"
)

func RandomHex(nBytes int) string {
	b := make([]byte, nBytes)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func ParseDate(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	layouts := []string{
		"2006-01-02",
		time.RFC3339,
		"2006-01-02 15:04:05",
		"02-01-2006",
		"01/02/2006",
	}
	for _, l := range layouts {
		if t, err := time.Parse(l, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("invalid date format: %s", s)
}

func ParseDateTime(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	layouts := []string{
		time.RFC3339,
		"2006-01-02T15:04",
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
		"2006-01-02 15:04",
		"2006-01-02",
	}
	for _, l := range layouts {
		if t, err := time.Parse(l, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("invalid datetime format: %s", s)
}

func AllowedUploadFormats(ctx context.Context, settings ports.SettingsRepository) []string {
	general := settings.GetMap(ctx, "general")
	fmtStr, _ := general["file_upload_format"].(string)
	if fmtStr == "" {
		fmtStr = "jpg|png|jpeg|zip|doc|docx|pdf|txt"
	}
	return strings.Split(fmtStr, "|")
}

func NotifyAdmins(ctx context.Context, users ports.UserRepository, collab ports.CollaborationRepository, notifType string, typeID, fromID int, text string) {
	admins, err := users.GetAdminIDs(ctx)
	if err != nil {
		return
	}
	for _, adminID := range admins {
		if adminID != fromID {
			collab.CreateNotification(ctx, notifType, typeID, fromID, adminID, text)
		}
	}
}

func MakeShortName(first, last string) string {
	s := ""
	if len(first) > 0 {
		s += strings.ToUpper(string([]rune(first)[0]))
	}
	if len(last) > 0 {
		s += strings.ToUpper(string([]rune(last)[0]))
	}
	return s
}

func JoinInts(ids []int) string {
	if len(ids) == 0 {
		return ""
	}
	strs := make([]string, 0, len(ids))
	seen := map[int]bool{}
	for _, id := range ids {
		if id <= 0 || seen[id] {
			continue
		}
		seen[id] = true
		strs = append(strs, fmt.Sprintf("%d", id))
	}
	return strings.Join(strs, ",")
}