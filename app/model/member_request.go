package model

import "encoding/json"

type CreateMemberRequest struct {
	Name    string  `json:"name"`
	Email   string  `json:"email"`
	Phone   *string `json:"phone"`
	Address *string `json:"address"`
}

type ReplaceMemberRequest struct {
	Name    string  `json:"name"`
	Email   string  `json:"email"`
	Phone   *string `json:"phone"`
	Address *string `json:"address"`
}

// PatchString preserves the difference between an omitted field and null.
type PatchString struct {
	Present bool
	Value   *string
}

func (f *PatchString) UnmarshalJSON(data []byte) error {
	f.Present = true
	return json.Unmarshal(data, &f.Value)
}

type PatchMemberRequest struct {
	Name    PatchString `json:"name"`
	Email   PatchString `json:"email"`
	Phone   PatchString `json:"phone"`
	Address PatchString `json:"address"`
}
