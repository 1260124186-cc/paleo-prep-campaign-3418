package domain

import (
	"fmt"
	"sort"
	"strings"
)

type MaterialFamily string

const (
	MaterialShale      MaterialFamily = "shale"
	MaterialLimestone  MaterialFamily = "limestone"
	MaterialAmber      MaterialFamily = "amber"
	MaterialBone       MaterialFamily = "bone"
	MaterialImpression MaterialFamily = "impression"
)

type MaterialProfile struct {
	Family            MaterialFamily `json:"family"`
	SensitiveToWater  bool           `json:"sensitive_to_water"`
	RequiresStability bool           `json:"requires_stability"`
	Techniques        []string       `json:"techniques"`
	MinimumNoteLength int            `json:"minimum_note_length"`
}

func NormalizeMaterial(value string) MaterialFamily {
	text := strings.ToLower(strings.TrimSpace(value))
	switch text {
	case "shale", "slate":
		return MaterialShale
	case "limestone", "chalk":
		return MaterialLimestone
	case "amber", "resin":
		return MaterialAmber
	case "bone", "osteological":
		return MaterialBone
	case "impression", "carbon film":
		return MaterialImpression
	default:
		return MaterialFamily(text)
	}
}

func ProfileForMaterial(value string) (MaterialProfile, error) {
	family := NormalizeMaterial(value)
	profiles := map[MaterialFamily]MaterialProfile{
		MaterialShale: {
			Family: MaterialShale, SensitiveToWater: true, RequiresStability: true,
			Techniques: []string{"micro-cleaning", "dry-brushing", "consolidation"}, MinimumNoteLength: 12,
		},
		MaterialLimestone: {
			Family: MaterialLimestone, SensitiveToWater: false, RequiresStability: true,
			Techniques: []string{"micro-cleaning", "matrix-lifting", "consolidation"}, MinimumNoteLength: 10,
		},
		MaterialAmber: {
			Family: MaterialAmber, SensitiveToWater: true, RequiresStability: true,
			Techniques: []string{"surface-stabilizing", "low-light-imaging", "micro-cleaning"}, MinimumNoteLength: 16,
		},
		MaterialBone: {
			Family: MaterialBone, SensitiveToWater: false, RequiresStability: true,
			Techniques: []string{"dry-brushing", "consolidation", "micro-cleaning"}, MinimumNoteLength: 10,
		},
		MaterialImpression: {
			Family: MaterialImpression, SensitiveToWater: true, RequiresStability: false,
			Techniques: []string{"low-light-imaging", "dry-brushing", "micro-cleaning"}, MinimumNoteLength: 14,
		},
	}
	profile, ok := profiles[family]
	if !ok {
		return MaterialProfile{}, fmt.Errorf("%w: material %q has no preparation profile", ErrInvalid, value)
	}
	return profile, nil
}

func (p MaterialProfile) SupportsTechnique(technique string) bool {
	candidate := strings.ToLower(strings.TrimSpace(technique))
	for _, allowed := range p.Techniques {
		if candidate == allowed {
			return true
		}
	}
	return false
}

func (p MaterialProfile) DescribeRestrictions() []string {
	restrictions := make([]string, 0, 3)
	if p.SensitiveToWater {
		restrictions = append(restrictions, "avoid-water")
	}
	if p.RequiresStability {
		restrictions = append(restrictions, "confirm-stability")
	}
	if p.MinimumNoteLength > 12 {
		restrictions = append(restrictions, "detailed-observation")
	}
	sort.Strings(restrictions)
	return restrictions
}

func ValidateTechniqueForMaterial(material, technique string) error {
	profile, err := ProfileForMaterial(material)
	if err != nil {
		return err
	}
	if !profile.SupportsTechnique(technique) {
		return NewValidationFault(fmt.Errorf("%w: technique %q is not accepted for %s", ErrInvalid, technique, profile.Family))
	}
	return nil
}
