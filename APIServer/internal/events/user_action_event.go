package events

import "time"

type UserActionEvent struct {
	UserID    string    `json:"user_id"`
	Action    string    `json:"action"`
	Method    string    `json:"method"`
	Timestamp time.Time `json:"timestamp"`
	TraceID   string    `json:"trace_id"`
}
