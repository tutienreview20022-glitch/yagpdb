import (
	_ "embed"
	"encoding/json"
	"strings"
)

//go:embed swearwords.json
var extraSwearJSON []byte

func init() {
	var words []string
	if err := json.Unmarshal(extraSwearJSON, &words); err != nil {
		panic(err)
	}
	for _, w := range words {
		w = strings.ToLower(strings.TrimSpace(w))
		if w != "" {
			BuiltinSwearWords[w] = true
		}
	}
}
