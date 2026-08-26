package light

import (
	"fmt"
	"time"

	"streetlighting/internal/record"
)

func (s *Service) recordChange(kind string, detail string) error {
	if s.recorder == nil {
		return nil
	}
	entry := record.Entry{
		Timestamp: time.Now().Unix(),
		SourceID:  "light",
		Kind:      kind,
		Detail:    detail,
	}
	if err := s.recorder.Append(entry); err != nil {
		return fmt.Errorf("append %s record failed: %w", kind, err)
	}
	if err := s.recorder.Release(); err != nil {
		return fmt.Errorf("release %s record failed: %w", kind, err)
	}
	return nil
}
