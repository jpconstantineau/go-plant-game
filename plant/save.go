package plant

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/google/uuid"
	_ "modernc.org/sqlite"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type Person struct {
	Post                     int         `json:",omitempty"`
	Effort, AbsentUntil      int         `json:",omitempty"`
	Specialist               bool        `json:",omitempty"`
	Skills                   [4]Practice `json:",omitzero"`
	Finishing                bool        `json:",omitempty"`
	Overtime                 int         `json:",omitempty"`
	TrafficWait              int         `json:",omitempty"`
	SecondTrade, Learning    string      `json:",omitempty"`
	Study, StudyAt, MentorID int         `json:",omitempty"`
	Teaching                 bool        `json:",omitempty"`
	Trade                    string      `json:",omitempty"`
	Walking                  bool        `json:",omitempty"`
	WalkTo                   Point       `json:",omitzero"`
	Fatigue, NextWalk        int
	Wages                    int64
	ID                       int
	Name, Role, Duty         string
	X, Z, Changes, Worked    int
	History                  uint64 `json:",string"`
}
type World struct {
	travel                                     []TravelLeg // presentation history only, never authoritative
	Factory                                    *Industry   `json:",omitempty"`
	Halls                                      []*World    `json:",omitempty"`
	Focus                                      int         `json:",omitempty"`
	WorkshopSpeed                              int         `json:",omitempty"`
	AisleClosed                                bool
	Attempt                                    *Attempt
	Observation                                Observation
	Portfolio                                  *Portfolio
	Market                                     *Market
	Site                                       *Site
	Line                                       *Line
	ID, Name, Mode                             string
	Time, Revision, BreakMinutes, PendingBreak int
	Cash                                       int64 // cents
	Services                                   []string
	People                                     []Person
	Events                                     Timeline
	OffShift                                   bool
}
type View struct {
	Travel    []TravelLeg `json:",omitempty"`
	Campus    []HallSummary
	Inquiries []Inquiry
	Machines  []MachineOffer
	Outlook   []Offer
	Report    Diagnosis
	World     World
	Speed     int
	SaveError string
}
type Session struct {
	last     time.Time
	lastSave int

	beforeWrite, afterWrite func() error
	remainder               time.Duration
	mu                      sync.Mutex
	dir                     string
	db                      *sql.DB
	view                    View
}
type Entry struct{ ID, Name string }

func Library(dir string) *Session { return &Session{dir: dir} }
func (s *Session) List() ([]Entry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return listLibrary(s.dir)
}
func listLibrary(dir string) ([]Entry, error) {
	files, err := os.ReadDir(dir)
	rows := []Entry{}
	if os.IsNotExist(err) {
		return rows, nil
	}
	if err != nil {
		return nil, err
	}
	for _, f := range files {
		id := strings.TrimSuffix(f.Name(), ".sqlite")
		if !f.Type().IsRegular() || id == f.Name() || !saveID(id) {
			continue
		}
		db, err := readOnly(filepath.Join(dir, f.Name()))
		if err != nil {
			return nil, err
		}
		var name string
		if db.QueryRow("SELECT name FROM saves ORDER BY revision DESC LIMIT 1").Scan(&name) != nil {
			name = "Unavailable · " + id[:8]
		}
		db.Close()
		rows = append(rows, Entry{id, name})
	}
	return rows, nil
}
func connect(dir, id string, create bool) (*sql.DB, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	if len(id) != 36 || uuid.Validate(id) != nil {
		return nil, errors.New("invalid plant ID")
	}
	path := filepath.Join(dir, id+".sqlite")
	if !create {
		if _, err := os.Stat(path); err != nil {
			return nil, err
		}
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	_, err = db.Exec("PRAGMA foreign_keys=ON; PRAGMA locking_mode=EXCLUSIVE; BEGIN EXCLUSIVE; COMMIT;")
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("plant is busy or unavailable: %w", err)
	}
	var enabled int
	if db.QueryRow("PRAGMA foreign_keys").Scan(&enabled) != nil || enabled != 1 {
		db.Close()
		return nil, errors.New("SQLite foreign keys disabled")
	}
	return db, nil
}
func (s *Session) Create(name, mode string) (View, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	name = strings.TrimSpace(name)
	greenfield := mode == "Greenfield"
	industrial, campus := greenfield || mode == "Factory" || mode == "Campus", mode == "Campus"
	if industrial {
		mode = "Workshop"
	}
	var portfolio *Portfolio
	if mode == "Workshop" {
		portfolio = &Portfolio{Vehicle: 2, Staging: 2, Technicians: 1, RepeatPolicy: 2, Estimate: Estimate{Cash: 1209400, Tools: []string{"Assembly", "Test"}}, Selected: []string{"kit"}}
	}
	stress := mode == "Works"
	if industrial {
		portfolio.Cash = 3500000
		if campus {
			portfolio.Cash = 500000000
		}
	}
	if stress {
		codes := []string{}
		for _, p := range s.Catalog() {
			codes = append(codes, p.Recipe.Code)
		}
		mode = "Plant:" + strings.Join(codes, ",")
	}
	if strings.HasPrefix(mode, "Plant:") {
		q, err := s.Estimate(strings.Split(strings.TrimPrefix(mode, "Plant:"), ","))
		if err != nil {
			return View{}, err
		}
		portfolio = &Portfolio{Vehicle: 2, Staging: 12, Technicians: 1, Estimate: q, Funded: q.Families, Selected: q.Products, NextOrder: 0}
		mode = "Portfolio"
	}
	if s.db != nil || name == "" || len([]rune(name)) > 40 || (portfolio == nil && !siteMode(mode) && mode != "Bay" && mode != "Hall" && !lineMode(mode) && !marketMode(mode) && !isRescue(mode)) {
		return View{}, errors.New("close the current plant or check name and site")
	}
	id := uuid.NewString()
	db, err := connect(s.dir, id, true)
	if err != nil {
		return View{}, err
	}
	_, err = db.Exec(schema)
	if err != nil {
		db.Close()
		return View{}, err
	}
	s.db = db
	s.view = View{World: World{ID: id, Name: name, Mode: mode, Cash: 1209400, Services: []string{"Electricity", "Water", "Compressed air", "Waste"}, BreakMinutes: 30, People: []Person{{ID: 1, Name: "Elena Silva", Role: "Manager"}}}}
	if mode == "Hall" {
		for id := 2; id <= 500; id++ {
			s.view.World.People = append(s.view.World.People, Person{ID: id, Name: fmt.Sprintf("Operator %03d", id), Role: "Operator"})
		}
	}
	if portfolio != nil {
		s.view.World.Portfolio = portfolio
		s.view.World.Cash = portfolio.Cash
		s.view.World.Site = newSite(portfolio.Cash)
		s.view.World.Site.equip("Shell")
		if mode == "Workshop" {
			if industrial {
				s.view.World.Factory = &Industry{}
			}
			if greenfield {
				w := &s.view.World
				w.Site.Greenfield = true
				w.Site.Layout = []Asset{}
				w.Portfolio.Tools = []string{}
				w.Portfolio.Selected = []string{}
				w.Site.Target = 1
				w.Site.Crossing.Lanes = 2
				w.Market = &Market{Jobs: []Job{}, Orders: []Contract{}, Limit: 4, Repeat: 100, Last: map[string]string{}}
				w.manage()
			} else {
				s.view.World.openWorkshop()
			}
			s.view.Speed = 60
			s.view.World.WorkshopSpeed = 60
		}
	}
	if siteMode(mode) {
		s.view.World.Site = newSite(s.view.World.Cash)
		s.view.World.Site.equip(mode)
	}
	if isRescue(mode) {
		s.view.World.startRescue()
	}
	if marketMode(mode) {
		s.view.World.openMarket()
	}
	if lineMode(mode) {
		s.view.World.commission()
	}
	s.lastSave = 0
	s.view.World.Events.Schedule(Event{At: s.view.World.shiftEnd() * 60, Phase: Availability})
	s.view.World.schedule()
	if campus {
		if err := s.view.World.campusStart(); err != nil {
			s.db = nil
			db.Close()
			return View{}, err
		}
	}
	if stress {
		w := &s.view.World
		w.Mode = "Works"
		if err := w.blueprint(w.Portfolio.Estimate); err != nil {
			s.db = nil
			db.Close()
			return View{}, err
		}
		w.Site.Target = 9
		w.Site.Approved = true
		w.decide()
		for w.Time < 1800 {
			w.step()
		}
		w.pay("Warehouse budget", 10000000)
		for id := len(w.People) + 1; id <= 500; id++ {
			w.People = append(w.People, Person{ID: id, Name: fmt.Sprintf("Auditor %03d", id), Role: "Stock auditor"})
		}
		w.schedule()
	}
	s.last = time.Time{}
	s.remainder = 0
	if err = s.save(); err != nil {
		db.Close()
		s.db = nil
		return View{}, err
	}
	return s.snapshot(), nil
}

const schema = "CREATE TABLE saves(revision INTEGER PRIMARY KEY, name TEXT NOT NULL, payload BLOB NOT NULL, digest BLOB NOT NULL); PRAGMA user_version=2"

func (s *Session) Save() error { s.mu.Lock(); defer s.mu.Unlock(); return s.save() }
func (s *Session) save() error {
	if s.db == nil {
		return errors.New("no plant")
	}
	if err := s.commit(); err != nil {
		s.view.Speed = 0
		s.view.SaveError = err.Error()
		return err
	}
	s.lastSave = s.view.World.Time
	s.view.SaveError = ""
	return nil
}
func (s *Session) commit() error {
	if err := s.view.World.Validate(); err != nil {
		return err
	}
	data, err := json.Marshal(s.view.World)
	if err != nil {
		return err
	}
	hash := sha256.Sum256(data)
	var previous []byte
	if err = s.db.QueryRow("SELECT digest FROM saves ORDER BY revision DESC LIMIT 1").Scan(&previous); err != nil && err != sql.ErrNoRows {
		return err
	}
	if bytes.Equal(hash[:], previous) {
		return nil
	}
	if s.beforeWrite != nil {
		if err = s.beforeWrite(); err != nil {
			return err
		}
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.Exec("INSERT INTO saves(name,payload,digest) VALUES(?,?,?)", s.view.World.Name, data, hash[:]); err != nil {
		return err
	}
	if _, err = tx.Exec("DELETE FROM saves WHERE revision <= (SELECT MAX(revision)-3 FROM saves)"); err != nil {
		return err
	}
	if err = tx.Commit(); err == nil && s.afterWrite != nil {
		err = s.afterWrite()
	}
	if err != nil {
		var actual []byte
		if s.db.QueryRow("SELECT digest FROM saves ORDER BY revision DESC LIMIT 1").Scan(&actual) == nil && bytes.Equal(actual, hash[:]) {
			return nil
		}
	}
	return err
}
func (s *Session) Export() (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.db == nil {
		return "", errors.New("no plant")
	}
	id := uuid.NewString()
	db, err := connect(s.dir, id, true)
	if err != nil {
		return "", err
	}
	defer db.Close()
	if _, err = db.Exec(schema); err != nil {
		return "", err
	}
	fork := Session{db: db, view: s.view}
	fork.view.World.ID = id
	fork.view.World.Name += " · Copy"
	if c := s.view.World.Attempt; c != nil && c.Scored {
		a := *c
		a.Free = true
		fork.view.World.Attempt = &a
		fork.view.World.Name = s.view.World.Name + " · Sandbox"
	}
	if err = fork.save(); err != nil {
		return "", err
	}
	return id, nil
}

func (s *Session) Open(id string) (View, error)    { return s.load(id, false) }
func (s *Session) Recover(id string) (View, error) { return s.load(id, true) }
func (s *Session) load(id string, recoverOlder bool) (View, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.db != nil {
		return View{}, errors.New("close current plant first")
	}
	db, err := connect(s.dir, id, false)
	if err != nil {
		return View{}, err
	}
	defer func() {
		if s.db == nil {
			db.Close()
		}
	}()
	var format, broken int
	var ok string
	if db.QueryRow("PRAGMA user_version").Scan(&format) != nil || (format != 1 && format != 2) {
		return View{}, errors.New("unsupported format, file left intact")
	}
	if db.QueryRow("PRAGMA quick_check").Scan(&ok) != nil || ok != "ok" || db.QueryRow("SELECT COUNT(*) FROM pragma_foreign_key_check").Scan(&broken) != nil || broken != 0 {
		return View{}, errors.New("database damaged, use a backup")
	}
	rows, err := db.Query("SELECT payload,digest FROM saves ORDER BY revision DESC")
	if err != nil {
		return View{}, err
	}
	defer rows.Close()
	for i := 0; rows.Next(); i++ {
		var b, digest []byte
		var w World
		if err = rows.Scan(&b, &digest); err != nil {
			return View{}, err
		}
		hash := sha256.Sum256(b)
		if !bytes.Equal(hash[:], digest) || json.Unmarshal(b, &w) != nil || w.ID != id || w.Validate() != nil {
			continue
		}
		if i > 0 && !recoverOlder {
			return View{}, fmt.Errorf("Latest save damaged. Recover checkpoint at %d seconds?", w.Time)
		}
		if format == 1 {
			if err = rows.Close(); err != nil {
				return View{}, err
			}
			backup := filepath.Join(s.dir, id+".sqlite.v1.bak")
			if _, stat := os.Stat(backup); !os.IsNotExist(stat) {
				backup += "." + uuid.NewString()
			}
			if _, err = db.Exec("VACUUM INTO ?", backup); err != nil {
				return View{}, fmt.Errorf("legacy backup failed, original unchanged: %w", err)
			}
			if _, err = db.Exec("PRAGMA user_version=2"); err != nil {
				return View{}, err
			}
		}
		s.db = db
		s.last = time.Time{}
		s.remainder = 0
		s.lastSave = w.Time
		if w.Mode == "Shell" && w.Site == nil {
			w.Site = newSite(w.Cash)
		}
		if w.Mode == "Workshop" {
			w.qualifyIncumbents()
			for i := 0; i <= len(w.Halls); i++ {
				h := w.hall(i)
				h.positionPosts()
			}
			if f := w.Site.Fleet; len(f) == 2 && f[0].At == f[1].At && f[0].Lane == f[1].Lane {
				f[1].Lane = 1 - f[0].Lane
				f[0].Yielded = false
				f[1].Yielded = false
			}
			w.syncOutputs()
		}
		s.view = View{World: w}
		if w.Mode == "Workshop" && !recoverOlder {
			s.view.Speed = w.WorkshopSpeed
		}
		return s.snapshot(), nil
	}
	return View{}, errors.New("no valid checkpoint")
}
func (s *Session) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.db == nil {
		return nil
	}
	if err := s.save(); err != nil {
		return err
	}
	err := s.db.Close()
	s.db = nil
	s.view = View{}
	return err
}
