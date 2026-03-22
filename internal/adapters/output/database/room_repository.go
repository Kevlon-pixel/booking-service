package database

import (
	"context"

	"test-backend-1-kevlon-pixel/internal/core/domain/entities"
	domainerrors "test-backend-1-kevlon-pixel/internal/core/domain/errors"
	coreports "test-backend-1-kevlon-pixel/internal/core/ports/repositories"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

type RoomRepository struct {
	pool   *pgxpool.Pool
	logger *zap.Logger
}

func NewRoomRepository(pool *pgxpool.Pool, logger *zap.Logger) *RoomRepository {
	return &RoomRepository{pool: pool, logger: logger}
}

func (r *RoomRepository) Create(ctx context.Context, room *entities.Room) error {
	db := ResolveDB(DBFromContext(ctx), r.pool)
	const query = `
INSERT INTO rooms (id, name, description, capacity, created_at)
VALUES ($1, $2, $3, $4, $5);
`

	var (
		description any
		capacity    any
	)

	if room.Description != nil {
		description = *room.Description
	}
	if room.Capacity != nil {
		capacity = *room.Capacity
	}

	_, err := db.Exec(ctx, query, room.ID, room.Name, description, capacity, room.CreatedAt.UTC())
	return err
}

func (r *RoomRepository) List(ctx context.Context) ([]*entities.Room, error) {
	db := ResolveDB(DBFromContext(ctx), r.pool)
	const query = `
SELECT id, name, description, capacity, created_at
FROM rooms
ORDER BY created_at ASC, id ASC;
`

	rows, err := db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rooms []*entities.Room
	for rows.Next() {
		room, scanErr := scanRoom(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		rooms = append(rooms, room)
	}

	return rooms, rows.Err()
}

func (r *RoomRepository) GetByID(ctx context.Context, roomID string) (*entities.Room, error) {
	db := ResolveDB(DBFromContext(ctx), r.pool)
	const query = `
SELECT id, name, description, capacity, created_at
FROM rooms
WHERE id = $1;
`

	row := db.QueryRow(ctx, query, roomID)
	room, err := scanRoom(row)
	if err != nil {
		if IsNotFound(err) {
			return nil, domainerrors.RoomNotFound(roomID)
		}
		return nil, err
	}

	return room, nil
}

func scanRoom(scanner interface{ Scan(dest ...any) error }) (*entities.Room, error) {
	var room entities.Room
	err := scanner.Scan(&room.ID, &room.Name, &room.Description, &room.Capacity, &room.CreatedAt)
	if err != nil {
		return nil, err
	}
	room.CreatedAt = room.CreatedAt.UTC()
	return &room, nil
}

var _ coreports.RoomRepository = (*RoomRepository)(nil)
