package model

import "encoding/json"

// Record is the envelope expected by the service.
// Keep id as a string; data may contain fields from your model.json.
type Record struct {
    ID   string          `json:"id"`
    Data json.RawMessage `json:"data"`
}
