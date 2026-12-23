package plant

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
)

func saveID(id string) bool { return len(id) == 36 && uuid.Validate(id) == nil }

func readOnly(path string) (*sql.DB, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	u := url.URL{Scheme: "file", Path: "/" + strings.TrimPrefix(filepath.ToSlash(abs), "/"), RawQuery: "mode=ro"}
	return sql.Open("sqlite", u.String())
}

type MapTile struct {
	Point
	Kind, Unit, State string
	Width, Depth      int
	Narrow            bool
}
type MapFloor struct{ Site *struct{ Layout []MapTile } }
type SaveMap struct {
	ID, Mode    string
	Time, Focus int
	MapFloor
	Halls []MapFloor
}

// Unmarshal only layout data. Never enter the session, run migrations,
// start a clock or write a checkpoint for a preview.
func (s *Session) Preview(id string) (SaveMap, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !saveID(id) {
		return SaveMap{}, errors.New("invalid plant ID")
	}
	path := filepath.Join(s.dir, id+".sqlite")
	if f, err := os.Lstat(path); err != nil || !f.Mode().IsRegular() {
		return SaveMap{}, errors.New("save unavailable")
	}
	db, err := readOnly(path)
	if err != nil {
		return SaveMap{}, err
	}
	defer db.Close()
	var payload, digest []byte
	if err = db.QueryRow("SELECT payload,digest FROM saves ORDER BY revision DESC LIMIT 1").Scan(&payload, &digest); err != nil {
		return SaveMap{}, err
	}
	var m SaveMap
	sum := sha256.Sum256(payload)
	if !bytes.Equal(sum[:], digest) || json.Unmarshal(payload, &m) != nil || m.ID != id {
		return SaveMap{}, errors.New("preview unavailable for this checkpoint")
	}
	return m, nil
}

func (s *Session) Deleted() ([]Entry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	dir := filepath.Join(s.dir, "Deleted")
	if f, err := os.Lstat(dir); err == nil && !f.IsDir() {
		return nil, errors.New("invalid recovery folder")
	}
	return listLibrary(dir)
}
func (s *Session) Delete(id string) error  { return s.moveSave(id, false) }
func (s *Session) Restore(id string) error { return s.moveSave(id, true) }

// Archive a closed, self-contained SQLite file on the same volume.
// Do not replace an existing copy or move a database away from a journal.
func (s *Session) moveSave(id string, restore bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !saveID(id) || s.db != nil {
		return errors.New("choose a closed save from the library")
	}
	src, dst := s.dir, filepath.Join(s.dir, "Deleted")
	if err := os.MkdirAll(dst, 0700); err != nil {
		return err
	}
	if f, err := os.Lstat(dst); err != nil || !f.IsDir() {
		return errors.New("invalid recovery folder")
	}
	if restore {
		src, dst = dst, src
	}
	old, next := filepath.Join(src, id+".sqlite"), filepath.Join(dst, id+".sqlite")
	if f, err := os.Lstat(old); err != nil || !f.Mode().IsRegular() {
		return errors.New("save unavailable")
	}
	if _, err := os.Lstat(next); !os.IsNotExist(err) {
		return errors.New("a save with this ID already exists")
	}
	db, err := connect(src, id, false)
	if err != nil {
		return err
	}
	var saved string
	err = db.QueryRow("SELECT json_extract(CAST(payload AS TEXT),'$.ID') FROM saves ORDER BY revision DESC LIMIT 1").Scan(&saved)
	closeErr := db.Close()
	if err != nil || saved != id || closeErr != nil {
		return errors.New("cannot verify this plant file")
	}
	for _, path := range []string{old, next} {
		for _, suffix := range []string{"-wal", "-shm", "-journal"} {
			if _, err := os.Lstat(path + suffix); !os.IsNotExist(err) {
				return errors.New("save still has a database journal")
			}
		}
	}
	return os.Rename(old, next)
}
