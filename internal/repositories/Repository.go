package repositories

import (
	"errors"
	"net/url"

	"github.com/google/uuid"
	"github.com/kauanpecanha/odsquiz-quiz/internal/models"
	"github.com/kauanpecanha/odsquiz-quiz/pkg/serviceclient"
	"gorm.io/gorm"
)

var ErrRespondentNotFound = errors.New("respondent not found")

type Repository interface {
	ListQuestions() ([]models.QuizQuestion, error)
	FindOptionsByQuestionNumbers(values map[int]int) (map[int]models.QuizAnswerOption, map[int]models.QuizQuestion, error)
	FindOptionsByIDs(values map[string]string) (map[string]models.QuizAnswerOption, map[string]models.QuizQuestion, error)
	FindRespondent(userID string) (models.Respondent, error)
	SaveResponse(response models.QuizResponse) error
}

type repository struct {
	DB   *gorm.DB
	Auth *serviceclient.Client
}

func NewRepo(db *gorm.DB, auth *serviceclient.Client) Repository {
	return &repository{DB: db, Auth: auth}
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

// FindRespondent asks the auth service, which answers only the place and the suspension.
func (r *repository) FindRespondent(userID string) (models.Respondent, error) {
	var respondent models.Respondent
	err := r.Auth.Get("/internal/users/"+url.PathEscape(userID)+"/place", &respondent)
	if serviceclient.HasCode(err, "user_not_found") {
		return models.Respondent{}, ErrRespondentNotFound
	}
	return respondent, err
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
