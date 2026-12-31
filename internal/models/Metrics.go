package models

import "time"

// MetricsFilter narrows the quiz metrics; From and To are midnights in America/Sao_Paulo, To inclusive.
// The profile answers are matched exactly against the stored value.
type MetricsFilter struct {
	From  *time.Time `json:"from"`
	To    *time.Time `json:"to"`
	State string     `json:"state"`
	City  string     `json:"city"`
	ODS   int        `json:"ods"`

	Municipality  string `json:"municipality"`
	Area          string `json:"area"`
	AgeBand       string `json:"age_band"`
	Education     string `json:"education"`
	HouseholdSize string `json:"household_size"`
	Gender        string `json:"gender"`
	Race          string `json:"race"`
}

// MetricsProfileFilter is one profile filter: Key is its quiz_responses column.
type MetricsProfileFilter struct {
	Key   string
	Value string
}

func (f MetricsFilter) ProfileFilters() []MetricsProfileFilter {
	return []MetricsProfileFilter{
		{Key: "municipality", Value: f.Municipality},
		{Key: "area", Value: f.Area},
		{Key: "age_band", Value: f.AgeBand},
		{Key: "education", Value: f.Education},
		{Key: "household_size", Value: f.HouseholdSize},
		{Key: "gender", Value: f.Gender},
		{Key: "race", Value: f.Race},
	}
}

type MetricsOverview struct {
	Submissions   int64   `json:"submissions"`
	AveragePoints float64 `json:"average_points"`
}

type MetricsPoint struct {
	Date  string `json:"date"`
	Value int64  `json:"value"`
}

type MetricsGoal struct {
	ODSNumber     int     `json:"ods_number"`
	AveragePoints float64 `json:"average_points"`
	TopCount      int64   `json:"top_count"`
}

// MetricsOption is one option of an active question with its answer count.
type MetricsOption struct {
	Number      int     `json:"number"`
	Text        string  `json:"text"`
	ODSNumber   int     `json:"ods_number"`
	OptionValue *int    `json:"option_value"`
	Label       *string `json:"label"`
	OptionCount int64   `json:"option_count"`
}

// MetricsProfileValue is the number of answers that gave one value to one profile question.
type MetricsProfileValue struct {
	Code  string `json:"code"`
	Value string `json:"value"`
	Count int64  `json:"count"`
}

type MetricsPlace struct {
	State string `json:"state"`
	City  string `json:"city"`
	Count int64  `json:"count"`
}
