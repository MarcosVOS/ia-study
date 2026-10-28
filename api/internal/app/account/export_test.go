package account

import "time"

// SetNow fixes the clock of s, for tests.
func (s *Service) SetNow(now func() time.Time) { s.now = now }

// SetNow fixes the clock of r, for tests.
func (r *Resets) SetNow(now func() time.Time) { r.now = now }
