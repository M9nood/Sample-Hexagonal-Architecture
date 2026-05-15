package domains

import "encoding/json"

type Notice struct {
	Name   string `json:"name"`
	Image  string `json:"image"`
	Header string `json:"header"`
}

func (n *Notice) UnmarshalJSON(data []byte) error {
	// Decode into an alias to avoid recursively calling Notice.UnmarshalJSON.
	type noticeAlias Notice

	var decoded noticeAlias
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	*n = Notice(decoded)
	return nil
}
