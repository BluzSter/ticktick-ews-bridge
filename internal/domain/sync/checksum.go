package sync

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"
)

func PlannedTaskChecksum(task PlannedTask) string {
	payload := fmt.Sprintf(
		"%s|%s|%s|%s|%s|%s",
		task.ID,
		task.Title,
		task.Description,
		task.StartAt.UTC().Format(time.RFC3339Nano),
		task.DueAt.UTC().Format(time.RFC3339Nano),
		task.TimeZone,
	)

	sum := sha256.Sum256([]byte(payload))
	return hex.EncodeToString(sum[:])
}
