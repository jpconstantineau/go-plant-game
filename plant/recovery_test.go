package plant_test

import (
	"database/sql"
	"github.com/jpconstantineau/go-plant-game/plant"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestRecovery(t *testing.T) {
	dir := t.TempDir()
	s := plant.Library(dir)
	v, err := s.Create("Forge", "Bay")
	if err != nil {
		t.Fatal(err)
	}
	id := v.World.ID
	a := plant.Action{ID: id, Kind: "Speed", Value: 10}
	if _, err = s.Apply(a); err != nil {
		t.Fatal(err)
	}
	plant.StorageTrial(s, true, false)
	if err = s.Save(); err == nil || s.Snapshot().Speed != 0 {
		t.Fatal("full disk", err)
	}
	plant.StorageTrial(s, false, true)
	if err = s.Save(); err != nil {
		t.Fatal("lost acknowledgement", err)
	}
	if err = s.Save(); err != nil {
		t.Fatal(err)
	}
	copyID, err := s.Export()
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	external := func(q string) {
		db, e := sql.Open("sqlite", filepath.Join(dir, id+".sqlite"))
		if e != nil {
			t.Fatal(e)
		}
		defer db.Close()
		var n int
		if db.QueryRow("select count(*) from saves").Scan(&n) != nil || (q[0] == 'U' && n != 2) {
			t.Fatal("duplicate generation", n)
		}
		if _, e = db.Exec(q); e != nil {
			t.Fatal(e)
		}
	}
	external("UPDATE saves SET payload=x'00' WHERE revision=2")
	if _, err = s.Open(id); err == nil || !strings.Contains(err.Error(), "Recover") {
		t.Fatal("silent recovery", err)
	}
	recovered, err := s.Recover(id)
	if err != nil || recovered.World.Revision != 0 {
		t.Fatal(err, recovered)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	external("PRAGMA user_version=90")
	if _, err = s.Open(id); err == nil {
		t.Fatal("opened newer file")
	}
	backup, err := s.Open(copyID)
	if err != nil || backup.World.Revision != 1 {
		t.Fatal(err)
	}
	s.Close()
}
func TestFormatBackup(t *testing.T) {
	dir := t.TempDir()
	s := plant.Library(dir)
	v, err := s.Create("Old mill", "Shell")
	if err != nil {
		t.Fatal(err)
	}
	id := v.World.ID
	s.Close()
	filename := filepath.Join(dir, id+".sqlite")
	db, err := sql.Open("sqlite", filename)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec("PRAGMA user_version=1")
	if err != nil {
		t.Fatal(err)
	}
	db.Close()
	if _, err = s.Open(id); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(filename + ".v1.bak"); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(v.World.People, s.Snapshot().World.People) {
		t.Fatal("migration changed workers")
	}
	s.Close()
	db, _ = sql.Open("sqlite", filename)
	defer db.Close()
	var ver int
	if db.QueryRow("PRAGMA user_version").Scan(&ver) != nil || ver != 2 {
		t.Fatal(ver)
	}
}
func TestComplexReplay(t *testing.T) {
	for _, mode := range []string{"Plant:pump,drive", "Resume"} {
		s := market(t, mode)
		command(t, s, "Staff", 9)
		command(t, s, "Template", 0)
		if mode == "Resume" {
			command(t, s, "Conveyor", 1)
		}
		command(t, s, "Approve", 0)
		command(t, s, "Research", 30)
		w := command(t, s, "Advance", 1830)
		if w.Portfolio != nil {
			if err := send(s, plant.Action{Kind: "Products", Tool: "pump,drive,wall"}); err != nil {
				t.Fatal(err)
			}
			command(t, s, "Approve", 0)
		}
		id, err := s.Export()
		if err != nil {
			t.Fatal(err)
		}
		run := func() plant.World { command(t, s, "Advance", 8460); return command(t, s, "Advance", 14000) }
		a := run()
		s.Close()
		v, err := s.Open(id)
		if err != nil || v.Speed != 0 {
			t.Fatal(err)
		}
		if _, err = s.Apply(plant.Action{ID: w.ID, Revision: v.World.Revision, Kind: "Speed", Value: 60}); err == nil {
			t.Fatal("stale application")
		}
		b := run()
		a.Name = b.Name
		a.ID = b.ID
		if !reflect.DeepEqual(a, b) {
			t.Fatal("restore mismatch", mode, a.Cash, b.Cash)
		}
	}
}
