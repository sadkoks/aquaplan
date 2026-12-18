package clock

import "time"

type Clock interface {
	Now() time.Time
}

type System struct{}

func (System) Now() time.Time { return time.Now().UTC() }

type Fixed struct {
	T time.Time
}

func (f Fixed) Now() time.Time { return f.T.UTC() }

type Sequence struct {
	Times []time.Time
	i     int
}

func (s *Sequence) Now() time.Time {
	if len(s.Times) == 0 {
		return time.Now().UTC()
	}
	if s.i >= len(s.Times) {
		return s.Times[len(s.Times)-1].UTC()
	}
	t := s.Times[s.i]
	s.i++
	return t.UTC()
}
