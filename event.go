package gopowerstore

import (
	"context"
	"fmt"

	"github.com/dell/gopowerstore/api"
)

const (
	eventURL = "event"
)

func getEventsDefaultQueryParams(c Client) api.QueryParamsEncoder {
	event := Event{}
	return c.APIClient().QueryParamsWithFields(&event)
}

// GetVolumes returns a list of volumes
func (c *ClientIMPL) GetEvents(ctx context.Context) ([]Event, error) {
	var result []Event
	qp := getEventsDefaultQueryParams(c)
	qp.Order("generated_timestamp.desc")

	_, err := c.APIClient().Query(
		ctx,
		RequestConfig{
			Method:      "GET",
			Endpoint:    eventURL,
			QueryParams: qp,
		},
		&result)
	err = WrapErr(err)
	if err != nil {
		return nil, err
	}

	return result, nil
}

func (c *ClientIMPL) GetEventsByName(ctx context.Context, resourceNames string) ([]Event, error) {
	var result []Event
	qp := getEventsDefaultQueryParams(c)
	qp.Order("generated_timestamp.desc")

	if resourceNames != "" {
		qp.RawArg("resource_name", fmt.Sprintf("eq.%s", resourceNames))
	}

	_, err := c.APIClient().Query(
		ctx,
		RequestConfig{
			Method:      "GET",
			Endpoint:    eventURL,
			QueryParams: qp,
		},
		&result)
	err = WrapErr(err)
	if err != nil {
		return nil, err
	}

	return result, nil
}
