package db

import (
	"fmt"

	"github.com/Jason-Kng/Side-B/pkg/types"
)

func (s *RecordStore) AddRecord(data *types.ReleaseData) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	r := data.Release
	_, err = tx.Exec(`
		INSERT INTO releases (id, master_id, title, artists_sort, year, release_date,
			country, barcode, notes, thumb_url, raw_json, fetched_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			master_id = excluded.master_id, title = excluded.title,
			artists_sort = excluded.artists_sort, year = excluded.year,
			release_date = excluded.release_date, country = excluded.country,
			barcode = excluded.barcode, notes = excluded.notes, thumb_url = excluded.thumb_url,
			raw_json = excluded.raw_json, fetched_at = excluded.fetched_at`,
		r.ID, r.MasterID, r.Title, r.ArtistsSort, r.Year, r.ReleaseDate,
		r.Country, r.Barcode, r.Notes, r.ThumbURL, r.RawJSON, r.FetchedAt)
	if err != nil {
		return fmt.Errorf("save release %d: %w", r.ID, err)
	}
	for _, artist := range data.Artists {
		_, err := tx.Exec(`INSERT INTO artists (id, name, thumb_url) VALUES (?, ?, ?)
			ON CONFLICT(id) DO UPDATE SET name = excluded.name, thumb_url = excluded.thumb_url`,
			artist.ID, artist.Name, artist.ThumbURL)
		if err != nil {
			return fmt.Errorf("save artist %d: %w", artist.ID, err)
		}
	}

	// A fresh Discogs response replaces this release's credits and track list.
	if _, err := tx.Exec(`DELETE FROM release_artists WHERE release_id = ?`, r.ID); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM tracks WHERE release_id = ?`, r.ID); err != nil {
		return err
	}
	for _, link := range data.Links {
		_, err := tx.Exec(`INSERT INTO release_artists (release_id, artist_id, anv, join_str, position)
			VALUES (?, ?, ?, ?, ?)`, r.ID, link.ArtistID, link.Anv, link.JoinStr, link.Position)
		if err != nil {
			return fmt.Errorf("save artist credit: %w", err)
		}
	}
	for _, track := range data.Tracks {
		_, err := tx.Exec(`INSERT INTO tracks (release_id, position, title, duration, track_index, type_)
			VALUES (?, ?, ?, ?, ?, ?)`, r.ID, track.Position, track.Title, track.Duration, track.TrackIDX, track.Type)
		if err != nil {
			return fmt.Errorf("save track %q: %w", track.Title, err)
		}
	}
	return tx.Commit()
}

func (s *RecordStore) DeleteRecord(recID int) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	result, err := tx.Exec(`DELETE FROM releases WHERE id = ?`, recID)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("release %d is not in your database", recID)
	}
	if _, err := tx.Exec(`DELETE FROM artists WHERE id NOT IN (SELECT artist_id FROM release_artists)`); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *RecordStore) GetAllRecords() ([]types.ReleaseSummary, error) {
	rows, err := s.db.Query(`
		SELECT r.id, COALESCE(group_concat(a.name, ', ' ORDER BY ra.position), ''),
			r.title, COALESCE(r.year, 0), COALESCE(r.country, ''), COALESCE(r.barcode, '')
		FROM releases r
		LEFT JOIN release_artists ra ON ra.release_id = r.id
		LEFT JOIN artists a ON a.id = ra.artist_id
		GROUP BY r.id
		ORDER BY r.artists_sort COLLATE NOCASE, r.title, r.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []types.ReleaseSummary
	for rows.Next() {
		var r types.ReleaseSummary
		if err := rows.Scan(&r.ID, &r.Artists, &r.Title, &r.Year, &r.Country, &r.Barcode); err != nil {
			return nil, err
		}
		records = append(records, r)
	}
	return records, rows.Err()
}
