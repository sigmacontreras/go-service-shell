package inbound

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"

	"github.com/sigmacontreras/go-service-shell/internal/models"
	"github.com/sigmacontreras/go-service-shell/pkg/options"
)

func Inbound(name string) options.Option[models.OutboundResponse] {
	var response options.Option[models.OutboundResponse]
	req := &models.InboundRequest{
		Name: name,
	}

	jsonData, err := json.Marshal(req)
	if err != nil {
		return options.None[models.OutboundResponse]()
	}

	resp, err := http.Post(models.INBOUNDURL, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return options.None[models.OutboundResponse]()
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return options.None[models.OutboundResponse]()
	}

	err = json.Unmarshal(body, response.ValuePtr())
	if err != nil {
		return options.None[models.OutboundResponse]()
	}
	return response
}
