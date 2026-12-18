package main

import (
	"fmt"
	"math"
)

// Vinegar notebook: mother, potential acidity, flavored vinegars.
type baseSpec struct {
	readyWeeks float64 // at 24 C
}

var bases = map[string]baseSpec{
	"apple_cider": {6}, "red_wine": {8}, "white_wine": {8}, "rice": {4}, "malt": {6},
}

var flavorDosePerL = map[string]float64{
	"none": 0, "tarragon": 5, "raspberry": 80, "garlic": 10, "chili": 3,
}

type VinegarInput struct {
	Base       string  `json:"base"`
	VolumeL    float64 `json:"volume_l"`
	AlcoholPct float64 `json:"alcohol_pct"`
	TempC      float64 `json:"temp_c"`
	Weeks      float64 `json:"weeks"`
	Flavor     string  `json:"flavor"`
}

type VinegarResult struct {
	Base                string   `json:"base"`
	VolumeL             float64  `json:"volume_l"`
	PotentialAcidityPct float64  `json:"potential_acidity_pct"`
	MotherML            float64  `json:"mother_ml"`
	DilutionWaterML     float64  `json:"dilution_water_ml"`
	ReadyWeeks          float64  `json:"ready_weeks"`
	ProgressPct         float64  `json:"progress_pct"`
	FlavorDoseG         float64  `json:"flavor_dose_g"`
	Status              string   `json:"status"`
	Warnings            []string `json:"warnings"`
}

func demoInput() VinegarInput {
	return VinegarInput{Base: "apple_cider", VolumeL: 4, AlcoholPct: 5, TempC: 24, Weeks: 6, Flavor: "tarragon"}
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }

func planVinegar(in VinegarInput) (VinegarResult, error) {
	spec, ok := bases[in.Base]
	if !ok {
		return VinegarResult{}, fmt.Errorf("unknown base: %s", in.Base)
	}
	dosePerL, ok := flavorDosePerL[in.Flavor]
	if !ok {
		return VinegarResult{}, fmt.Errorf("unknown flavor: %s", in.Flavor)
	}
	if in.VolumeL <= 0 || in.VolumeL > 200 {
		return VinegarResult{}, fmt.Errorf("volume_l must be in (0, 200]")
	}
	if in.AlcoholPct <= 0 || in.AlcoholPct > 15 {
		return VinegarResult{}, fmt.Errorf("alcohol_pct must be in (0, 15]")
	}
	if in.TempC < 0 || in.TempC > 40 {
		return VinegarResult{}, fmt.Errorf("temp_c must be in [0, 40]")
	}
	if in.Weeks < 0 || in.Weeks > 104 {
		return VinegarResult{}, fmt.Errorf("weeks must be in [0, 104]")
	}
	// Rough conversion: ~1.02% acetic acid per 1% alcohol by volume.
	acidity := round1(in.AlcoholPct * 1.02)
	dilution := 0.0
	if acidity > 5.5 { // dilute only notably strong vinegar toward 5%
		dilution = round1(in.VolumeL * 1000 * (acidity/5 - 1))
	}
	ready := round1(spec.readyWeeks * math.Pow(2, (24-in.TempC)/10))
	progress := math.Min(100, round1(in.Weeks/ready*100))
	status := "young"
	if progress >= 100 {
		status = "ready"
	} else if progress >= 50 {
		status = "maturing"
	}
	warnings := []string{}
	if acidity < 4 {
		warnings = append(warnings, "low_acidity")
	}
	if dilution > 0 {
		warnings = append(warnings, "dilute")
	}
	if in.TempC < 20 || in.TempC > 30 {
		warnings = append(warnings, "temp_range")
	}
	warnings = append(warnings, "cloth_cover", "no_metal")
	if in.Flavor != "none" && progress < 100 {
		warnings = append(warnings, "flavor_late")
	}
	return VinegarResult{
		Base: in.Base, VolumeL: in.VolumeL, PotentialAcidityPct: acidity,
		MotherML: round1(in.VolumeL * 100), DilutionWaterML: dilution,
		ReadyWeeks: ready, ProgressPct: progress,
		FlavorDoseG: round1(dosePerL * in.VolumeL), Status: status,
		Warnings: warnings,
	}, nil
}
