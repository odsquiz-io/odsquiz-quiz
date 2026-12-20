package migrations

import (
	"context"
	"fmt"

	"github.com/kauanpecanha/odsquiz-quiz/internal/models"
	"github.com/kauanpecanha/odsquiz-quiz/internal/seed"
	"github.com/kauanpecanha/odsquiz-quiz/pkg/config"
	"github.com/kauanpecanha/odsquiz-quiz/pkg/database"
)

func RunMigrations(ctx context.Context, cfg *config.Config) error {
	db, err := database.NewPostgresConnection(ctx, cfg)
	if err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}

	// AutoMigrate never drops a constraint or an index: the unique question number became unique per
	// edition and goal 18 joined the range, so the old ones go first. Both the names GORM gave them
	// and the ones the SQL migrations gave them are covered.
	for _, statement := range legacyQuestionConstraints {
		if err := db.Exec(statement).Error; err != nil {
			return fmt.Errorf("drop legacy quiz constraint: %w", err)
		}
	}

	err = db.AutoMigrate(
		&models.QuizQuestion{},
		&models.QuizAnswerOption{},
		&models.QuizResponse{},
		&models.QuizResponseAnswer{},
	)
	if err != nil {
		return fmt.Errorf("migrate quiz tables: %w", err)
	}

	if err := seed.Questions(db); err != nil {
		return fmt.Errorf("seed quiz questions: %w", err)
	}

	return nil
}

var legacyQuestionConstraints = []string{
	`DROP INDEX IF EXISTS idx_quiz_questions_number`,
	`ALTER TABLE IF EXISTS quiz_questions DROP CONSTRAINT IF EXISTS quiz_questions_number_key`,
	`ALTER TABLE IF EXISTS quiz_questions DROP CONSTRAINT IF EXISTS chk_quiz_questions_ods_number`,
	`ALTER TABLE IF EXISTS quiz_questions DROP CONSTRAINT IF EXISTS quiz_questions_ods_number_check`,
	`ALTER TABLE IF EXISTS quiz_response_answers DROP CONSTRAINT IF EXISTS quiz_response_answers_ods_number_check`,
}
