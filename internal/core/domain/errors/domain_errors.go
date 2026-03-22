package errors

import (
	stderrors "errors"
	"fmt"
)

type ErrorCode string

const (
	ErrorCodeRoomNotFound      ErrorCode = "ROOM_NOT_FOUND"
	ErrorCodeSlotNotFound      ErrorCode = "SLOT_NOT_FOUND"
	ErrorCodeBookingNotFound   ErrorCode = "BOOKING_NOT_FOUND"
	ErrorCodeForbidden         ErrorCode = "FORBIDDEN"
	ErrorCodeUnauthorized      ErrorCode = "UNAUTHORIZED"
	ErrorCodeScheduleExists    ErrorCode = "SCHEDULE_EXISTS"
	ErrorCodeSlotAlreadyBooked ErrorCode = "SLOT_ALREADY_BOOKED"
	ErrorCodeInvalidRequest    ErrorCode = "INVALID_REQUEST"
)

var (
	ErrRoomNotFound      = stderrors.New("room not found")
	ErrSlotNotFound      = stderrors.New("slot not found")
	ErrBookingNotFound   = stderrors.New("booking not found")
	ErrForbidden         = stderrors.New("forbidden")
	ErrUnauthorized      = stderrors.New("unauthorized")
	ErrScheduleExists    = stderrors.New("schedule already exists")
	ErrSlotAlreadyBooked = stderrors.New("slot already booked")
	ErrInvalidRequest    = stderrors.New("invalid request")
)

type DomainError struct {
	cause   error
	code    ErrorCode
	message string
}

func (e DomainError) Error() string {
	return fmt.Sprintf("%s: %s", e.code, e.message)
}

func (e DomainError) Unwrap() error {
	return e.cause
}

func (e DomainError) Code() ErrorCode {
	return e.code
}

func (e DomainError) Message() string {
	return e.message
}

func newDomainError(cause error, code ErrorCode, message string) error {
	return DomainError{
		cause:   cause,
		code:    code,
		message: message,
	}
}

func RoomNotFound(roomID string) error {
	return newDomainError(ErrRoomNotFound, ErrorCodeRoomNotFound, fmt.Sprintf("room %s not found", roomID))
}

func SlotNotFound(slotID string) error {
	return newDomainError(ErrSlotNotFound, ErrorCodeSlotNotFound, fmt.Sprintf("slot %s not found", slotID))
}

func BookingNotFound(bookingID string) error {
	return newDomainError(ErrBookingNotFound, ErrorCodeBookingNotFound, fmt.Sprintf("booking %s not found", bookingID))
}

func Forbidden(message string) error {
	if message == "" {
		message = "operation is forbidden"
	}
	return newDomainError(ErrForbidden, ErrorCodeForbidden, message)
}

func Unauthorized(message string) error {
	if message == "" {
		message = "authentication is required"
	}
	return newDomainError(ErrUnauthorized, ErrorCodeUnauthorized, message)
}

func ScheduleExists(roomID string) error {
	return newDomainError(ErrScheduleExists, ErrorCodeScheduleExists, fmt.Sprintf("schedule for room %s already exists", roomID))
}

func SlotAlreadyBooked(slotID string) error {
	return newDomainError(ErrSlotAlreadyBooked, ErrorCodeSlotAlreadyBooked, fmt.Sprintf("slot %s is already booked", slotID))
}

func InvalidRequest(message string) error {
	if message == "" {
		message = "request is invalid"
	}
	return newDomainError(ErrInvalidRequest, ErrorCodeInvalidRequest, message)
}
