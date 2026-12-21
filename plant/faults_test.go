package plant

import (
	"errors"
	"syscall"
)

func StorageTrial(s *Session, full, lost bool) {
	s.beforeWrite = nil
	s.afterWrite = nil
	if full {
		s.beforeWrite = func() error { return syscall.Errno(112) }
	}
	if lost {
		s.afterWrite = func() error { return errors.New("lost acknowledgement") }
	}
}
