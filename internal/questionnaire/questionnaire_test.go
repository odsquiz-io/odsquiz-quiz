package questionnaire

import (
	"errors"
	"strings"
	"testing"
)

func text(value string) *string { return &value }

func TestNormalizeKeepsOfferedAnswers(t *testing.T) {
	profile, err := Normalize(Profile{
		Municipality:  text("Niterói"),
		Neighborhood:  text("  Morro\tdo   Estado\n"),
		Area:          text(" urban "),
		AgeBand:       text("60_plus"),
		Education:     text("undisclosed"),
		HouseholdSize: text("5_plus"),
		Gender:        text(""),
		Race:          nil,
	})
	if err != nil {
		t.Fatal(err)
	}

	if *profile.Municipality != "Niterói" || *profile.Neighborhood != "Morro do Estado" || *profile.Area != "urban" {
		t.Errorf("profile = %+v", profile)
	}
	if profile.Gender != nil || profile.Race != nil {
		t.Errorf("empty answers were kept: %+v", profile)
	}
}

func TestNormalizeAcceptsOtherState(t *testing.T) {
	profile, err := Normalize(Profile{Municipality: text(OtherState)})
	if err != nil || *profile.Municipality != OtherState {
		t.Fatalf("profile = %+v, err = %v", profile, err)
	}
}

func TestNormalizeRejectsValuesTheQuestionnaireDoesNotOffer(t *testing.T) {
	tests := map[string]Profile{
		"municipality of another state": {Municipality: text("São Paulo")},
		"unknown area":                  {Area: text("suburban")},
		"label instead of value":        {Race: text("Parda")},
		"age band":                      {AgeBand: text("16_to_17")},
		"long neighbourhood":            {Neighborhood: text(strings.Repeat("a", NeighborhoodMaxLength+1))},
		"control character":             {Neighborhood: text("Centro\x00")},
	}

	for name, profile := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := Normalize(profile); !errors.Is(err, ErrInvalidProfile) {
				t.Errorf("err = %v, want ErrInvalidProfile", err)
			}
		})
	}
}

func TestNeighborhoodLimitCountsCharacters(t *testing.T) {
	if _, err := Normalize(Profile{Neighborhood: text(strings.Repeat("ã", NeighborhoodMaxLength))}); err != nil {
		t.Errorf("err = %v for %d accented characters", err, NeighborhoodMaxLength)
	}
}

func TestProfileFieldsFollowTheDocument(t *testing.T) {
	codes := []string{"municipality", "neighborhood", "area", "age_band", "education", "household_size", "gender", "race"}
	if len(ProfileFields) != len(codes) {
		t.Fatalf("%d profile fields, want %d", len(ProfileFields), len(codes))
	}
	for index, field := range ProfileFields {
		if field.Code != codes[index] {
			t.Errorf("field %d is %q, want %q", index, field.Code, codes[index])
		}
		if field.Kind != KindText && len(field.Options) == 0 {
			t.Errorf("field %q has no options", field.Code)
		}
	}
	if options := ProfileFields[0].Options; len(options) != 93 || options[92].Value != OtherState {
		t.Errorf("P1 has %d options, want the 92 municipalities and %q last", len(options), OtherState)
	}
}
