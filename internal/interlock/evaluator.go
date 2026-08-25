package interlock

import (
	"errors"
	"math"

	"potline/internal/line"
	"potline/internal/model"
)

type RecoveryEvidence struct {
	Incident     model.Revision `json:"incident"`
	Intervention model.Revision `json:"intervention"`
	Samples      []line.Sample  `json:"samples"`
	MaxVoltage   float64        `json:"max_voltage"`
	Stable       bool           `json:"stable"`
}

func EvaluateRecovery(incident, intervention model.Revision, samples []line.Sample, voltageLimit float64) (RecoveryEvidence, error) {
	if err := incident.Validate(); err != nil {
		return RecoveryEvidence{}, err
	}
	if err := intervention.Validate(); err != nil {
		return RecoveryEvidence{}, err
	}
	if len(samples) < 3 {
		return RecoveryEvidence{Incident: incident, Intervention: intervention, Samples: append([]line.Sample(nil), samples...)}, errors.New("recovery requires three post-intervention samples")
	}
	maxVoltage := 0.0
	stable := true
	for _, sample := range samples {
		maxVoltage = math.Max(maxVoltage, sample.Voltage)
		if sample.Voltage > voltageLimit {
			stable = false
		}
	}
	return RecoveryEvidence{
		Incident: incident, Intervention: intervention,
		Samples: append([]line.Sample(nil), samples...), MaxVoltage: maxVoltage, Stable: stable,
	}, nil
}

func RecoveryAllowed(evidence RecoveryEvidence) bool {
	return evidence.Stable && len(evidence.Samples) >= 3 && evidence.Intervention.Generation >= evidence.Incident.Generation
}
