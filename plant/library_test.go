package plant_test

import (
	"bytes"
	"github.com/jpconstantineau/go-plant-game/plant"
	"os"
	"path/filepath"
	"testing"
)

func TestLibraryMapAndRecovery(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "East #2 & west")
	s := plant.Library(dir)
	v, err := s.Create("South", "Factory")
	if err != nil {
		t.Fatal(err)
	}
	id := v.World.ID
	if s.Delete(id) == nil {
		t.Fatal("moved open plant")
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	read := func() []byte {
		b, err := os.ReadFile(filepath.Join(dir, id+".sqlite"))
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	data := read()
	m, err := s.Preview(id)
	if err != nil || m.Site == nil || len(m.Site.Layout) != len(v.World.Site.Layout) || len(m.Site.Layout) == 0 || !bytes.Equal(data, read()) {
		t.Fatal("preview", err)
	}
	for _, bad := range []string{"../" + id, "", id + ".sqlite"} {
		if _, err := s.Preview(bad); err == nil || s.Delete(bad) == nil || s.Restore(bad) == nil {
			t.Fatal("invalid id", bad)
		}
	}
	if err = s.Delete(id); err != nil {
		t.Fatal(err)
	}
	s = plant.Library(dir)
	if l, err := s.List(); err != nil || len(l) > 0 {
		t.Fatal(l, err)
	}
	if l, err := s.Deleted(); err != nil || len(l) != 1 || l[0].Name != "South" {
		t.Fatal(l, err)
	}
	if err = s.Restore(id); err != nil || !bytes.Equal(data, read()) {
		t.Fatal("restore", err)
	}
	if _, err = s.Open(id); err != nil {
		t.Fatal(err)
	}
	s.Close()
}
