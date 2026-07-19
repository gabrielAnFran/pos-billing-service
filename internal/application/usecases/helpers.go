package usecases

import (
	"encoding/json"

	"github.com/gabrielAnFran/pos-billing-service/internal/infrastructure/messaging"
)

func unmarshalPayload(ev messaging.Event, out any) error {
	return json.Unmarshal(ev.Payload, out)
}
