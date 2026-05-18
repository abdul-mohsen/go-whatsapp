package models

import (
	"encoding/json"
)

// Ensure Timestamp implements json.Unmarshaler
var _ json.Unmarshaler = (*Timestamp)(nil)
