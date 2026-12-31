package repositories

import (
	"fmt"
	"strings"

	"github.com/kauanpecanha/odsquiz-quiz/internal/models"
	"gorm.io/gorm"
)

type MetricsRepository interface {
	Overview(filter models.MetricsFilter) (*models.MetricsOverview, error)
	Series(filter models.MetricsFilter) ([]models.MetricsPoint, error)
	Goals(filter models.MetricsFilter) ([]models.MetricsGoal, error)
	QuestionOptions(filter models.MetricsFilter) ([]models.MetricsOption, error)
	CountResponses(filter models.MetricsFilter) (int64, error)
	ProfileValues(filter models.MetricsFilter) ([]models.MetricsProfileValue, error)
	Places(filter models.MetricsFilter) ([]models.MetricsPlace, error)
}

type metricsRepository struct {
	DB *gorm.DB
}

func NewMetricsRepo(db *gorm.DB) MetricsRepository {
	return &metricsRepository{DB: db}
}

// Queries are assembled only from the constant fragments below; filter values are always bound by
// name through metricsParams. Every @name is wrapped in parentheses so GORM ends the name there.
// quiz_responses is anonymous: it has no account, only the month, a place and the optional profile
// answers, so the metrics filter by those and cannot leave out suspended accounts. They count only
// the current edition of the questionnaire.

const metricsCurrentEdition = "(SELECT COALESCE(MAX(e.edition), 0) FROM quiz_questions e WHERE e.active)"

func metricsParams(filter models.MetricsFilter) map[string]any {
	params := map[string]any{
		"state": filter.State,
		"city":  filter.City,
		"ods":   filter.ODS,
	}
	if filter.From != nil {
		params["from"] = *filter.From
	}
	if filter.To != nil {
		params["to"] = filter.To.AddDate(0, 0, 1)
	}
	for _, profile := range filter.ProfileFilters() {
		params[profile.Key] = profile.Value
	}
	return params
}

// raw binds the params only when the query names one: GORM appends unused values as extra arguments.
func (r *metricsRepository) raw(query string, filter models.MetricsFilter) *gorm.DB {
	if strings.Contains(query, "@") {
		return r.DB.Raw(query, metricsParams(filter))
	}
	return r.DB.Raw(query)
}

func metricsResponsePlace(filter models.MetricsFilter) []string {
	var conditions []string
	if filter.State != "" {
		conditions = append(conditions, "(r.state = @state)")
	}
	if filter.City != "" {
		conditions = append(conditions, "(LOWER(r.city) = LOWER(@city))")
	}
	return conditions
}

// metricsResponseMonths keeps every month the period touches, since answers only carry their month.
func metricsResponseMonths(filter models.MetricsFilter) []string {
	var conditions []string
	if filter.From != nil {
		conditions = append(conditions,
			"(r.month >= CAST(date_trunc('month', CAST((@from) AS timestamptz) AT TIME ZONE 'America/Sao_Paulo') AS date))")
	}
	if filter.To != nil {
		conditions = append(conditions,
			"(r.month < CAST(CAST((@to) AS timestamptz) AT TIME ZONE 'America/Sao_Paulo' AS date))")
	}
	return conditions
}

func metricsResponseProfile(filter models.MetricsFilter) []string {
	var conditions []string
	for _, profile := range filter.ProfileFilters() {
		if profile.Value != "" {
			conditions = append(conditions, "(r."+profile.Key+" = @"+profile.Key+")")
		}
	}
	return conditions
}

// metricsResponseScope is the WHERE of every query on quiz_responses r.
func metricsResponseScope(filter models.MetricsFilter) string {
	return metricsAnd(
		[]string{"(r.edition = " + metricsCurrentEdition + ")"},
		metricsResponsePlace(filter),
		metricsResponseMonths(filter),
		metricsResponseProfile(filter),
	)
}

func metricsAnd(groups ...[]string) string {
	var conditions []string
	for _, group := range groups {
		conditions = append(conditions, group...)
	}
	if len(conditions) == 0 {
		return "TRUE"
	}
	return strings.Join(conditions, " AND ")
}

const metricsOverviewSQL = `
SELECT
	COUNT(*) AS submissions,
	CAST(COALESCE(ROUND(AVG(r.total_points), 2), 0) AS double precision) AS average_points
FROM quiz_responses r
WHERE %s`

func (r *metricsRepository) Overview(filter models.MetricsFilter) (*models.MetricsOverview, error) {
	var overview models.MetricsOverview
	err := r.raw(fmt.Sprintf(metricsOverviewSQL, metricsResponseScope(filter)), filter).Scan(&overview).Error
	if err != nil {
		return nil, err
	}
	return &overview, nil
}

const metricsSeriesSQL = `
SELECT to_char(r.month, 'YYYY-MM-DD') AS date, COUNT(*) AS value
FROM quiz_responses r
WHERE %s
GROUP BY 1
ORDER BY 1`

// Series returns only the months with submissions, ordered by date: answers have no other date.
func (r *metricsRepository) Series(filter models.MetricsFilter) ([]models.MetricsPoint, error) {
	points := []models.MetricsPoint{}
	err := r.raw(fmt.Sprintf(metricsSeriesSQL, metricsResponseScope(filter)), filter).Scan(&points).Error
	return points, err
}

// metricsGoalsSQL scores each goal of a response as the quiz result does: the average points of its
// answers that score, since goals have one to three questions, all optional, and "Não sei ou prefiro
// não responder" is worth 0. Ties go to the lowest goal number and a best goal with 0 points counts for
// no goal, like the frontend's topScore.
const metricsGoalsSQL = `
WITH scores AS (
	SELECT a.response_id, a.ods_number, AVG(a.points) AS points
	FROM quiz_response_answers a
	JOIN quiz_responses r ON r.id = a.response_id
	WHERE a.points > 0 AND (%s)
	GROUP BY a.response_id, a.ods_number
),
averages AS (
	SELECT ods_number, AVG(points) AS average_points
	FROM scores
	GROUP BY ods_number
),
tops AS (
	SELECT ods_number, COUNT(*) AS top_count
	FROM (
		SELECT DISTINCT ON (response_id) response_id, ods_number, points
		FROM scores
		ORDER BY response_id, points DESC, ods_number ASC
	) best
	GROUP BY ods_number
)
SELECT
	g.ods_number,
	CAST(COALESCE(ROUND(a.average_points, 2), 0) AS double precision) AS average_points,
	COALESCE(t.top_count, 0) AS top_count
FROM generate_series(1, 18) AS g(ods_number)
LEFT JOIN averages a ON a.ods_number = g.ods_number
LEFT JOIN tops t ON t.ods_number = g.ods_number
ORDER BY g.ods_number`

func (r *metricsRepository) Goals(filter models.MetricsFilter) ([]models.MetricsGoal, error) {
	goals := []models.MetricsGoal{}
	err := r.raw(fmt.Sprintf(metricsGoalsSQL, metricsResponseScope(filter)), filter).Scan(&goals).Error
	return goals, err
}

const metricsQuestionsSQL = `
WITH counts AS (
	SELECT a.answer_option_id, COUNT(*) AS option_count
	FROM quiz_response_answers a
	JOIN quiz_responses r ON r.id = a.response_id
	WHERE %s
	GROUP BY a.answer_option_id
)
SELECT
	q.number,
	q.text,
	q.ods_number,
	o.option_value,
	o.label,
	COALESCE(c.option_count, 0) AS option_count
FROM quiz_questions q
LEFT JOIN quiz_answer_options o ON o.question_id = q.id
LEFT JOIN counts c ON c.answer_option_id = o.id
WHERE %s
ORDER BY q.number, o.option_value`

func (r *metricsRepository) QuestionOptions(filter models.MetricsFilter) ([]models.MetricsOption, error) {
	questions := []string{"q.active = TRUE", "(q.edition = " + metricsCurrentEdition + ")"}
	if filter.ODS != 0 {
		questions = append(questions, "(q.ods_number = @ods)")
	}

	options := []models.MetricsOption{}
	query := fmt.Sprintf(metricsQuestionsSQL, metricsResponseScope(filter), metricsAnd(questions))
	err := r.raw(query, filter).Scan(&options).Error
	return options, err
}

func (r *metricsRepository) CountResponses(filter models.MetricsFilter) (int64, error) {
	var count int64
	err := r.raw("SELECT COUNT(*) FROM quiz_responses r WHERE "+metricsResponseScope(filter), filter).Scan(&count).Error
	return count, err
}

// metricsProfileSQL counts the answers per value of each profile question, leaving out the questions
// not answered. Neighbourhoods are free text, so they are grouped case-insensitively.
const metricsProfileSQL = `
SELECT p.code, p.value, COUNT(*) AS count
FROM quiz_responses r
CROSS JOIN LATERAL (VALUES
	('municipality', r.municipality),
	('neighborhood', LOWER(TRIM(r.neighborhood))),
	('area', r.area),
	('age_band', r.age_band),
	('education', r.education),
	('household_size', r.household_size),
	('gender', r.gender),
	('race', r.race)
) AS p(code, value)
WHERE p.value <> '' AND %s
GROUP BY p.code, p.value
ORDER BY p.code, COUNT(*) DESC, p.value`

func (r *metricsRepository) ProfileValues(filter models.MetricsFilter) ([]models.MetricsProfileValue, error) {
	values := []models.MetricsProfileValue{}
	err := r.raw(fmt.Sprintf(metricsProfileSQL, metricsResponseScope(filter)), filter).Scan(&values).Error
	return values, err
}

const metricsPlacesSQL = `
SELECT r.state, r.city, COUNT(*) AS count
FROM quiz_responses r
WHERE %s
GROUP BY 1, 2`

func (r *metricsRepository) Places(filter models.MetricsFilter) ([]models.MetricsPlace, error) {
	places := []models.MetricsPlace{}
	err := r.raw(fmt.Sprintf(metricsPlacesSQL, metricsResponseScope(filter)), filter).Scan(&places).Error
	return places, err
}
