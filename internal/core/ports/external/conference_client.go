package external

import "context"

type ConferenceClient interface {
	CreateConferenceLink(ctx context.Context, bookingID string) (string, error)
	DeleteConferenceLink(ctx context.Context, bookingID string) error
}
