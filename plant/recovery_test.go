package plant_test

import (
	"database/sql"
	"github.com/jpconstantineau/go-plant-game/plant"
	"path/filepath"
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
