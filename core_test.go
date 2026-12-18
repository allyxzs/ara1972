package main

import "testing"

func hasWarning(ws []string, want string) bool {
	for _, w := range ws {
		if w == want {
			return true
		}
	}
	return false
}

func TestDemo(t *testing.T) {
	res, err := planVinegar(demoInput())
	if err != nil {
		t.Fatal(err)
	}
	if res.PotentialAcidityPct != 5.1 || res.MotherML != 400 || res.DilutionWaterML != 0 {
		t.Errorf("demo acidity/mother: %+v", res)
	}
	if res.ReadyWeeks != 6 || res.ProgressPct != 100 || res.Status != "ready" {
		t.Errorf("demo timing: %+v", res)
	}
	if res.FlavorDoseG != 20 {
		t.Errorf("tarragon dose = %v, want 20", res.FlavorDoseG)
	}
}

func TestWineDilutionAndCold(t *testing.T) {
	res, _ := planVinegar(VinegarInput{Base: "red_wine", VolumeL: 2, AlcoholPct: 12, TempC: 14, Weeks: 4, Flavor: "none"})
	if res.PotentialAcidityPct != 12.2 {
		t.Errorf("acidity = %v, want 12.2", res.PotentialAcidityPct)
	}
	if res.DilutionWaterML <= 0 || !hasWarning(res.Warnings, "dilute") {
		t.Errorf("dilution: %+v", res)
	}
	if res.ReadyWeeks != 16 { // 8 weeks doubled at 14 C
		t.Errorf("ready = %v, want 16", res.ReadyWeeks)
	}
	if !hasWarning(res.Warnings, "temp_range") {
		t.Errorf("warnings: %v", res.Warnings)
	}
}

func TestLowAcidityAndFlavorLate(t *testing.T) {
	res, _ := planVinegar(VinegarInput{Base: "rice", VolumeL: 1, AlcoholPct: 3, TempC: 24, Weeks: 1, Flavor: "chili"})
	if !hasWarning(res.Warnings, "low_acidity") || !hasWarning(res.Warnings, "flavor_late") {
		t.Errorf("warnings: %v", res.Warnings)
	}
	if res.Status != "young" || res.FlavorDoseG != 3 {
		t.Errorf("result: %+v", res)
	}
}

func TestValidation(t *testing.T) {
	for _, in := range []VinegarInput{
		{Base: "beer", VolumeL: 1, AlcoholPct: 5, TempC: 24, Flavor: "none"},
		{Base: "malt", VolumeL: 0, AlcoholPct: 5, TempC: 24, Flavor: "none"},
		{Base: "malt", VolumeL: 1, AlcoholPct: 20, TempC: 24, Flavor: "none"},
		{Base: "malt", VolumeL: 1, AlcoholPct: 5, TempC: 24, Flavor: "mint"},
	} {
		if _, err := planVinegar(in); err == nil {
			t.Errorf("expected error for %+v", in)
		}
	}
}

func TestGraficoDeterministic(t *testing.T) {
	if graficoSVG() != graficoSVG() {
		t.Fatal("grafico not deterministic")
	}
}
