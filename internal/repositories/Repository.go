package repositories

import (
	"errors"

	"github.com/google/uuid"
	"github.com/kauanpecanha/odsquiz-quiz/internal/models"
	"gorm.io/gorm"
)

var ErrRespondentNotFound = errors.New("respondent not found")

type Repository interface {
	ListQuestions() ([]models.QuizQuestion, error)
	CountActiveQuestions() (int64, error)
	FindOptionsByQuestionNumbers(values map[int]int) (map[int]models.QuizAnswerOption, map[int]models.QuizQuestion, error)
	FindOptionsByIDs(values map[string]string) (map[string]models.QuizAnswerOption, map[string]models.QuizQuestion, error)
	FindRespondent(userID string) (models.Respondent, error)
	CountActiveUsers(state, city string) (int64, error)
	SaveResponse(response models.QuizResponse) error
}

type repository struct {
	DB *gorm.DB
}

func NewRepo(db *gorm.DB) Repository {
	return &repository{DB: db}
}

func (r *repository) ListQuestions() ([]models.QuizQuestion, error) {
	var questions []models.QuizQuestion
	err := r.DB.
		Preload("Options", func(db *gorm.DB) *gorm.DB {
			return db.Order("option_value ASC")
		}).
		Where("active = ?", true).
		Order("number ASC").
		Find(&questions).Error
	return questions, err
}

func (r *repository) CountActiveQuestions() (int64, error) {
	var count int64
	err := r.DB.Model(&models.QuizQuestion{}).Where("active = ?", true).Count(&count).Error
	return count, err
}

func (r *repository) FindOptionsByQuestionNumbers(values map[int]int) (map[int]models.QuizAnswerOption, map[int]models.QuizQuestion, error) {
	var questions []models.QuizQuestion
	err := r.DB.Preload("Options").Where("active = ?", true).Find(&questions).Error
	if err != nil {
		return nil, nil, err
	}

	optionsByQuestion := make(map[int]models.QuizAnswerOption, len(values))
	questionsByNumber := make(map[int]models.QuizQuestion, len(questions))
	for _, question := range questions {
		questionsByNumber[question.Number] = question
		expectedOptionValue, ok := values[question.Number]
		if !ok {
			continue
		}

		for _, option := range question.Options {
			if option.OptionValue == expectedOptionValue {
				optionsByQuestion[question.Number] = option
				break
			}
		}
	}

	return optionsByQuestion, questionsByNumber, nil
}

func (r *repository) FindOptionsByIDs(values map[string]string) (map[string]models.QuizAnswerOption, map[string]models.QuizQuestion, error) {
	questionIDs := make([]string, 0, len(values))
	for questionID := range values {
		questionIDs = append(questionIDs, questionID)
	}

	var questions []models.QuizQuestion
	err := r.DB.Preload("Options").Where("id IN ? AND active = ?", questionIDs, true).Find(&questions).Error
	if err != nil {
		return nil, nil, err
	}

	optionsByQuestion := make(map[string]models.QuizAnswerOption, len(values))
	questionsByID := make(map[string]models.QuizQuestion, len(questions))
	for _, question := range questions {
		questionsByID[question.ID] = question
		expectedOptionID, ok := values[question.ID]
		if !ok {
			continue
		}

		for _, option := range question.Options {
			if option.ID == expectedOptionID {
				optionsByQuestion[question.ID] = option
				break
			}
		}
	}

	return optionsByQuestion, questionsByID, nil
}

func (r *repository) FindRespondent(userID string) (models.Respondent, error) {
	var rows []models.Respondent
	err := r.DB.Raw(`
		SELECT COALESCE(UPPER(TRIM(state)), '') AS state, COALESCE(TRIM(city), '') AS city,
			suspended_at IS NOT NULL AS suspended
		FROM users
		WHERE id = ?`, userID).Scan(&rows).Error
	if err != nil {
		return models.Respondent{}, err
	}
	if len(rows) == 0 {
		return models.Respondent{}, ErrRespondentNotFound
	}
	return rows[0], nil
}

// CountActiveUsers counts the accounts that are not suspended in a state, or in a city of it when city is set.
func (r *repository) CountActiveUsers(state, city string) (int64, error) {
	query := r.DB.Table("users").Where("suspended_at IS NULL AND UPPER(TRIM(state)) = ?", state)
	if city != "" {
		query = query.Where("LOWER(TRIM(city)) = LOWER(?)", city)
	}

	var count int64
	err := query.Count(&count).Error
	return count, err
}

// SaveResponse stores the response and its answers with new ids, in one transaction.
func (r *repository) SaveResponse(response models.QuizResponse) error {
	response.ID = uuid.NewString()
	answers := response.Answers
	for index := range answers {
		answers[index].ID = uuid.NewString()
		answers[index].ResponseID = response.ID
	}

	return r.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Omit("Answers").Create(&response).Error; err != nil {
			return err
		}
		return tx.Create(&answers).Error
	})
}
