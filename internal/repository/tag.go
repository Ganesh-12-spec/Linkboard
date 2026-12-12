package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type TagRepository struct {
	db *pgxpool.Pool
}

type Tag struct {
	ID   int64
	Name string
}

func NewTagRepository(db *pgxpool.Pool) TagRepository {
	return TagRepository{db: db}
}
func (r TagRepository) CreateTag(
	ctx context.Context,
	name string,
) (Tag, error) {
	var tag Tag

	err := r.db.QueryRow(
		ctx,
		`INSERT INTO tags (name)
         VALUES ($1)
         ON CONFLICT (LOWER(name))
         DO UPDATE SET name = EXCLUDED.name
         RETURNING id, name`,
		name,
	).Scan(&tag.ID, &tag.Name)

	if err != nil {
		return Tag{}, err
	}

	return tag, nil
}
func (r TagRepository) AssignTag(
	ctx context.Context,
	bookmarkID int64,
	tagID int64,
) error {
	_, err := r.db.Exec(
		ctx,
		`INSERT INTO bookmark_tags (bookmark_id, tag_id)
         VALUES ($1, $2)
         ON CONFLICT DO NOTHING`,
		bookmarkID,
		tagID,
	)

	return err
}

// GetTagByName retrieves a tag without considering capitalization.
func (r TagRepository) GetTagByName(
	ctx context.Context,
	name string,
) (Tag, error) {
	var tag Tag

	err := r.db.QueryRow(
		ctx,
		`SELECT id, name
         FROM tags
         WHERE LOWER(name) = LOWER($1)`,
		name,
	).Scan(
		&tag.ID,
		&tag.Name,
	)

	if err != nil {
		return Tag{}, err
	}

	return tag, nil
}
