//go:build e2e

package e2e_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"test-backend-1-kevlon-pixel/internal/dto"
)

const (
	adminRole = "admin"
	userRole  = "user"
)

type e2eClient struct {
	baseURL string
	client  *http.Client
}

func TestE2ECreateRoomScheduleAndBooking(t *testing.T) {
	api := newE2EClient()
	adminToken := api.dummyLogin(t, adminRole)
	userToken := api.dummyLogin(t, userRole)

	room := api.createRoom(t, adminToken, dto.CreateRoomRequest{
		Name:        uniqueRoomName("booking-flow"),
		Description: stringPtr("E2E room for booking flow"),
		Capacity:    intPtr(6),
	})

	api.createSchedule(t, adminToken, room.ID, dto.CreateScheduleRequest{
		DaysOfWeek: []int{1, 2, 3, 4, 5, 6, 7},
		StartTime:  "09:00",
		EndTime:    "10:00",
	})

	targetDate := time.Now().UTC().AddDate(0, 0, 1).Format("2006-01-02")
	slotsBefore := api.listSlots(t, userToken, room.ID, targetDate)
	if len(slotsBefore) == 0 {
		t.Fatalf("expected available slots for room %s on %s", room.ID, targetDate)
	}

	booking := api.createBooking(t, userToken, dto.CreateBookingRequest{
		SlotID:               slotsBefore[0].ID,
		CreateConferenceLink: true,
	})

	if booking.Status != "active" {
		t.Fatalf("unexpected booking status: got %q want %q", booking.Status, "active")
	}
	if booking.UserID != "00000000-0000-0000-0000-000000000002" {
		t.Fatalf("unexpected booking user id: got %q", booking.UserID)
	}
	if booking.ConferenceLink == nil || *booking.ConferenceLink == "" {
		t.Fatal("expected conference link to be created")
	}

	slotsAfter := api.listSlots(t, userToken, room.ID, targetDate)
	assertSlotAbsent(t, slotsAfter, booking.SlotID)

	myBookings := api.listMyBookings(t, userToken)
	assertBookingPresent(t, myBookings, booking.ID, "active")

	allBookings := api.listAllBookings(t, adminToken)
	assertBookingPresent(t, allBookings, booking.ID, "active")
}

func TestE2ECancelBookingByUser(t *testing.T) {
	api := newE2EClient()
	adminToken := api.dummyLogin(t, adminRole)
	userToken := api.dummyLogin(t, userRole)

	room := api.createRoom(t, adminToken, dto.CreateRoomRequest{
		Name:        uniqueRoomName("cancel-flow"),
		Description: stringPtr("E2E room for cancellation flow"),
		Capacity:    intPtr(8),
	})

	api.createSchedule(t, adminToken, room.ID, dto.CreateScheduleRequest{
		DaysOfWeek: []int{1, 2, 3, 4, 5, 6, 7},
		StartTime:  "13:00",
		EndTime:    "14:00",
	})

	targetDate := time.Now().UTC().AddDate(0, 0, 1).Format("2006-01-02")
	slotsBeforeBooking := api.listSlots(t, userToken, room.ID, targetDate)
	if len(slotsBeforeBooking) == 0 {
		t.Fatalf("expected available slots for room %s on %s", room.ID, targetDate)
	}

	booking := api.createBooking(t, userToken, dto.CreateBookingRequest{
		SlotID: slotsBeforeBooking[0].ID,
	})

	cancelled := api.cancelBooking(t, userToken, booking.ID)
	if cancelled.Status != "cancelled" {
		t.Fatalf("unexpected cancelled booking status: got %q want %q", cancelled.Status, "cancelled")
	}

	cancelledAgain := api.cancelBooking(t, userToken, booking.ID)
	if cancelledAgain.Status != "cancelled" {
		t.Fatalf("unexpected repeated cancellation status: got %q want %q", cancelledAgain.Status, "cancelled")
	}

	slotsAfterCancel := api.listSlots(t, userToken, room.ID, targetDate)
	assertSlotPresent(t, slotsAfterCancel, booking.SlotID)

	myBookings := api.listMyBookings(t, userToken)
	assertBookingPresent(t, myBookings, booking.ID, "cancelled")
}

func newE2EClient() *e2eClient {
	baseURL := strings.TrimSpace(os.Getenv("BASE_URL"))
	if baseURL == "" {
		baseURL = "http://localhost:8080"
	}
	if !strings.HasPrefix(baseURL, "http://") && !strings.HasPrefix(baseURL, "https://") {
		baseURL = "http://" + baseURL
	}

	return &e2eClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (c *e2eClient) dummyLogin(t *testing.T, role string) string {
	t.Helper()

	response := doJSON[dto.TokenResponse](t, c.client, http.MethodPost, c.baseURL+"/dummyLogin", dto.DummyLoginRequest{
		Role: role,
	}, "", http.StatusOK)

	if strings.TrimSpace(response.Token) == "" {
		t.Fatalf("empty token returned for role %q", role)
	}

	return response.Token
}

func (c *e2eClient) createRoom(t *testing.T, token string, request dto.CreateRoomRequest) *dto.Room {
	t.Helper()

	response := doJSON[dto.RoomResponse](t, c.client, http.MethodPost, c.baseURL+"/rooms/create", request, token, http.StatusCreated)
	if response.Room == nil {
		t.Fatal("create room returned nil room")
	}

	return response.Room
}

func (c *e2eClient) createSchedule(t *testing.T, token, roomID string, request dto.CreateScheduleRequest) *dto.Schedule {
	t.Helper()

	url := fmt.Sprintf("%s/rooms/%s/schedule/create", c.baseURL, roomID)
	response := doJSON[dto.ScheduleResponse](t, c.client, http.MethodPost, url, request, token, http.StatusCreated)
	if response.Schedule == nil {
		t.Fatal("create schedule returned nil schedule")
	}

	return response.Schedule
}

func (c *e2eClient) listSlots(t *testing.T, token, roomID, date string) []*dto.Slot {
	t.Helper()

	url := fmt.Sprintf("%s/rooms/%s/slots/list?date=%s", c.baseURL, roomID, date)
	response := doJSON[dto.SlotsResponse](t, c.client, http.MethodGet, url, nil, token, http.StatusOK)
	return response.Slots
}

func (c *e2eClient) createBooking(t *testing.T, token string, request dto.CreateBookingRequest) *dto.Booking {
	t.Helper()

	response := doJSON[dto.BookingResponse](t, c.client, http.MethodPost, c.baseURL+"/bookings/create", request, token, http.StatusCreated)
	if response.Booking == nil {
		t.Fatal("create booking returned nil booking")
	}

	return response.Booking
}

func (c *e2eClient) cancelBooking(t *testing.T, token, bookingID string) *dto.Booking {
	t.Helper()

	url := fmt.Sprintf("%s/bookings/%s/cancel", c.baseURL, bookingID)
	response := doJSON[dto.BookingResponse](t, c.client, http.MethodPost, url, nil, token, http.StatusOK)
	if response.Booking == nil {
		t.Fatal("cancel booking returned nil booking")
	}

	return response.Booking
}

func (c *e2eClient) listMyBookings(t *testing.T, token string) []*dto.Booking {
	t.Helper()

	response := doJSON[dto.BookingsResponse](t, c.client, http.MethodGet, c.baseURL+"/bookings/my", nil, token, http.StatusOK)
	return response.Bookings
}

func (c *e2eClient) listAllBookings(t *testing.T, token string) []*dto.Booking {
	t.Helper()

	response := doJSON[dto.BookingsResponse](t, c.client, http.MethodGet, c.baseURL+"/bookings/list?page=1&pageSize=100", nil, token, http.StatusOK)
	return response.Bookings
}

func doJSON[T any](t *testing.T, client *http.Client, method, url string, body any, token string, wantStatus int) T {
	t.Helper()

	var reader io.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal request body: %v", err)
		}
		reader = bytes.NewReader(payload)
	}

	req, err := http.NewRequest(method, url, reader)
	if err != nil {
		t.Fatalf("build request %s %s: %v", method, url, err)
	}

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if strings.TrimSpace(token) != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("perform request %s %s: %v", method, url, err)
	}
	defer resp.Body.Close()

	rawBody, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read response body %s %s: %v", method, url, err)
	}

	if resp.StatusCode != wantStatus {
		t.Fatalf("unexpected status for %s %s: got %d want %d, body=%s", method, url, resp.StatusCode, wantStatus, string(rawBody))
	}

	var decoded T
	if len(rawBody) == 0 {
		return decoded
	}

	if err := json.Unmarshal(rawBody, &decoded); err != nil {
		t.Fatalf("decode response %s %s: %v, body=%s", method, url, err, string(rawBody))
	}

	return decoded
}

func assertBookingPresent(t *testing.T, bookings []*dto.Booking, bookingID, status string) {
	t.Helper()

	for _, booking := range bookings {
		if booking == nil || booking.ID != bookingID {
			continue
		}
		if booking.Status != status {
			t.Fatalf("unexpected booking status for %s: got %q want %q", bookingID, booking.Status, status)
		}
		return
	}

	t.Fatalf("booking %s not found in response", bookingID)
}

func assertSlotAbsent(t *testing.T, slots []*dto.Slot, slotID string) {
	t.Helper()

	for _, slot := range slots {
		if slot != nil && slot.ID == slotID {
			t.Fatalf("slot %s should not be available after booking", slotID)
		}
	}
}

func assertSlotPresent(t *testing.T, slots []*dto.Slot, slotID string) {
	t.Helper()

	for _, slot := range slots {
		if slot != nil && slot.ID == slotID {
			return
		}
	}

	t.Fatalf("slot %s not found in available slots", slotID)
}

func uniqueRoomName(prefix string) string {
	return fmt.Sprintf("E2E %s %d", prefix, time.Now().UTC().UnixNano())
}

func stringPtr(value string) *string {
	return &value
}

func intPtr(value int) *int {
	return &value
}
