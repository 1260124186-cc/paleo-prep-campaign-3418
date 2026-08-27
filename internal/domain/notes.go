package domain

import (
	"fmt"
	"strings"
)

type NoteFacts struct {
	WordCount            int  `json:"word_count"`
	HasStabilityLanguage bool `json:"has_stability_language"`
	HasImagingLanguage   bool `json:"has_imaging_language"`
}

func InspectNote(text string) NoteFacts {
	lower := strings.ToLower(strings.TrimSpace(text))
	words := strings.Fields(lower)
	return NoteFacts{WordCount: len(words), HasStabilityLanguage: strings.Contains(lower, "stable") || strings.Contains(lower, "stability"), HasImagingLanguage: strings.Contains(lower, "image") || strings.Contains(lower, "imaging")}
}

func ValidateNoteForMaterial(material string, item Observation) error {
	profile, err := ProfileForMaterial(material)
	if err != nil {
		return err
	}
	facts := InspectNote(item.Note)
	if len([]rune(item.Note)) < profile.MinimumNoteLength {
		return fmt.Errorf("%w: note is too short for %s", ErrInvalid, profile.Family)
	}
	if profile.RequiresStability && item.Stage == StageStabilizing && !facts.HasStabilityLanguage {
		return fmt.Errorf("%w: stabilizing observation must mention stability", ErrInvalid)
	}
	if item.Stage == StageImaging && !facts.HasImagingLanguage {
		return fmt.Errorf("%w: imaging observation must mention imaging evidence", ErrInvalid)
	}
	return nil
}
