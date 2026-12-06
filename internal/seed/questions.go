package seed

import (
	"time"

	"github.com/kauanpecanha/odsquiz-quiz/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type questionSeed struct {
	ID        string
	Number    int
	Text      string
	ODSNumber int
	Options   []optionSeed
}

type optionSeed struct {
	ID          string
	OptionValue int
	Label       string
	Score       int
}

func Questions(db *gorm.DB) error {
	now := time.Now()

	return db.Transaction(func(tx *gorm.DB) error {
		for _, item := range individualQuizQuestions {
			question := models.QuizQuestion{
				ID:        item.ID,
				Number:    item.Number,
				Text:      item.Text,
				ODSNumber: item.ODSNumber,
				Active:    true,
				CreatedAt: now,
				UpdatedAt: now,
			}

			err := tx.Clauses(clause.OnConflict{
				Columns: []clause.Column{{Name: "id"}},
				DoUpdates: clause.AssignmentColumns([]string{
					"number",
					"text",
					"ods_number",
					"active",
					"updated_at",
				}),
			}).Create(&question).Error
			if err != nil {
				return err
			}

			for _, optionItem := range item.Options {
				option := models.QuizAnswerOption{
					ID:          optionItem.ID,
					QuestionID:  item.ID,
					OptionValue: optionItem.OptionValue,
					Label:       optionItem.Label,
					Score:       optionItem.Score,
					CreatedAt:   now,
					UpdatedAt:   now,
				}

				err := tx.Clauses(clause.OnConflict{
					Columns: []clause.Column{{Name: "id"}},
					DoUpdates: clause.AssignmentColumns([]string{
						"question_id",
						"option_value",
						"label",
						"score",
						"updated_at",
					}),
				}).Create(&option).Error
				if err != nil {
					return err
				}
			}
		}

		return nil
	})
}

var individualQuizQuestions = []questionSeed{
	{
		ID:        "00000000-0000-4000-8000-000000000001",
		Number:    1,
		ODSNumber: 1,
		Text:      "Quantos salários mínimos compõem sua renda familiar bruta, contando com seus benefícios (exemplo: auxílios recebidos do governo)?",
		Options: []optionSeed{
			{ID: "10000000-0000-4000-8000-000000000001", OptionValue: 1, Label: "Até 1 salário mínimo.", Score: 100},
			{ID: "10000000-0000-4000-8000-000000000002", OptionValue: 2, Label: "Entre 1 e 2 salários mínimos.", Score: 200},
			{ID: "10000000-0000-4000-8000-000000000003", OptionValue: 3, Label: "Entre 3 e 5 salários mínimos.", Score: 300},
			{ID: "10000000-0000-4000-8000-000000000004", OptionValue: 4, Label: "Superior a 5 salários mínimos.", Score: 400},
			{ID: "10000000-0000-4000-8000-000000000005", OptionValue: 5, Label: "Não gostaria de responder.", Score: 0},
		},
	},
	{
		ID:        "00000000-0000-4000-8000-000000000002",
		Number:    2,
		ODSNumber: 3,
		Text:      "Atualmente, você considera ter acesso a serviços públicos de saúde de qualidade?",
		Options: []optionSeed{
			{ID: "10000000-0000-4000-8000-000000000006", OptionValue: 1, Label: "Não há serviço público de saúde perto de minha residência.", Score: 100},
			{ID: "10000000-0000-4000-8000-000000000007", OptionValue: 2, Label: "Há serviços públicos de saúde básicos, mas em condições extremamente precárias de preservação e atendimento.", Score: 200},
			{ID: "10000000-0000-4000-8000-000000000008", OptionValue: 3, Label: "Há serviços públicos de saúde básicos, mas ainda há a necessidade de me deslocar para outra região para melhores condições deste serviço.", Score: 300},
			{ID: "10000000-0000-4000-8000-000000000009", OptionValue: 4, Label: "Conto com todos os tipos de serviço público de saúde, de postos de saúde a hospitais, em condições adequadas.", Score: 400},
			{ID: "10000000-0000-4000-8000-000000000010", OptionValue: 5, Label: "Não sei responder.", Score: 0},
		},
	},
	{
		ID:        "00000000-0000-4000-8000-000000000003",
		Number:    3,
		ODSNumber: 4,
		Text:      "Defina a qualidade das instituições educacionais na comunidade na qual você mora.",
		Options: []optionSeed{
			{ID: "10000000-0000-4000-8000-000000000011", OptionValue: 1, Label: "Péssimo.", Score: 100},
			{ID: "10000000-0000-4000-8000-000000000012", OptionValue: 2, Label: "Regular.", Score: 200},
			{ID: "10000000-0000-4000-8000-000000000013", OptionValue: 3, Label: "Bom.", Score: 300},
			{ID: "10000000-0000-4000-8000-000000000014", OptionValue: 4, Label: "Muito bom.", Score: 400},
			{ID: "10000000-0000-4000-8000-000000000015", OptionValue: 5, Label: "Não sei responder.", Score: 0},
		},
	},
	{
		ID:        "00000000-0000-4000-8000-000000000004",
		Number:    4,
		ODSNumber: 12,
		Text:      "Você pratica a coleta seletiva dos resíduos gerados no seu domicílio. Qual o grau de reciclagem que você realiza?",
		Options: []optionSeed{
			{ID: "10000000-0000-4000-8000-000000000016", OptionValue: 1, Label: "Não faço coleta seletiva, tenho lixo comum em casa.", Score: 100},
			{ID: "10000000-0000-4000-8000-000000000017", OptionValue: 2, Label: "Separo apenas alguns itens de reciclagem, quando dá tempo.", Score: 200},
			{ID: "10000000-0000-4000-8000-000000000018", OptionValue: 3, Label: "Separo e encaminho para reciclagem e logística reversa rotineiramente.", Score: 300},
			{ID: "10000000-0000-4000-8000-000000000019", OptionValue: 4, Label: "Pratico diariamente a separação de resíduos e encaminho adequadamente cada um deles.", Score: 400},
			{ID: "10000000-0000-4000-8000-000000000020", OptionValue: 5, Label: "Não sei responder.", Score: 0},
		},
	},
	{
		ID:        "00000000-0000-4000-8000-000000000005",
		Number:    5,
		ODSNumber: 7,
		Text:      "Com que frequência você vê painéis solares ou carros elétricos na comunidade em que vive?",
		Options: []optionSeed{
			{ID: "10000000-0000-4000-8000-000000000021", OptionValue: 1, Label: "Nunca os vejo.", Score: 100},
			{ID: "10000000-0000-4000-8000-000000000022", OptionValue: 2, Label: "Pouquíssimos.", Score: 200},
			{ID: "10000000-0000-4000-8000-000000000023", OptionValue: 3, Label: "Frequentemente os vejo.", Score: 300},
			{ID: "10000000-0000-4000-8000-000000000024", OptionValue: 4, Label: "Toda a comunidade em que vivo é energizada por energia solar e movida a carros elétricos.", Score: 400},
			{ID: "10000000-0000-4000-8000-000000000025", OptionValue: 5, Label: "Não sei responder.", Score: 0},
		},
	},
	{
		ID:        "00000000-0000-4000-8000-000000000006",
		Number:    6,
		ODSNumber: 12,
		Text:      "Você se considera uma pessoa mais consumista ou consciente?",
		Options: []optionSeed{
			{ID: "10000000-0000-4000-8000-000000000026", OptionValue: 1, Label: "Totalmente consumista, costumo comprar com frequência sem pensar no impacto.", Score: 100},
			{ID: "10000000-0000-4000-8000-000000000027", OptionValue: 2, Label: "Parcialmente consumista, faço compras quase sempre que almejo algo.", Score: 200},
			{ID: "10000000-0000-4000-8000-000000000028", OptionValue: 3, Label: "Parcialmente consciente, sem deixar totalmente de comprar quando tenho vontade.", Score: 300},
			{ID: "10000000-0000-4000-8000-000000000029", OptionValue: 4, Label: "Totalmente consciente, compro somente quando há necessidade e avalio o impacto ambiental.", Score: 400},
			{ID: "10000000-0000-4000-8000-000000000030", OptionValue: 5, Label: "Não sei responder.", Score: 0},
		},
	},
	{
		ID:        "00000000-0000-4000-8000-000000000007",
		Number:    7,
		ODSNumber: 8,
		Text:      "Na região onde você mora, como é caracterizado o comércio local?",
		Options: []optionSeed{
			{ID: "10000000-0000-4000-8000-000000000031", OptionValue: 1, Label: "Comumente devemos nos deslocar para outros locais ou bairros para encontrar oportunidades.", Score: 100},
			{ID: "10000000-0000-4000-8000-000000000032", OptionValue: 2, Label: "Há comércio local composto por trabalho informal e comércios de pequeno porte.", Score: 200},
			{ID: "10000000-0000-4000-8000-000000000033", OptionValue: 3, Label: "Há startups, microempresas, transnacionais e franquias famosas.", Score: 300},
			{ID: "10000000-0000-4000-8000-000000000034", OptionValue: 4, Label: "Comércio forte, com empresas relevantes, iniciativas empreendedoras e empregos formais.", Score: 400},
			{ID: "10000000-0000-4000-8000-000000000110", OptionValue: 5, Label: "Não sei responder.", Score: 0},
		},
	},
	{
		ID:        "00000000-0000-4000-8000-000000000008",
		Number:    8,
		ODSNumber: 5,
		Text:      "Quantas iniciativas de incentivo à igualdade de gênero e inserção da mulher no mercado de trabalho você conhece?",
		Options: []optionSeed{
			{ID: "10000000-0000-4000-8000-000000000035", OptionValue: 1, Label: "Não conheço nenhuma iniciativa deste gênero.", Score: 100},
			{ID: "10000000-0000-4000-8000-000000000036", OptionValue: 2, Label: "Entre uma e três.", Score: 200},
			{ID: "10000000-0000-4000-8000-000000000037", OptionValue: 3, Label: "Entre três e dez.", Score: 300},
			{ID: "10000000-0000-4000-8000-000000000038", OptionValue: 4, Label: "De dez para mais.", Score: 400},
			{ID: "10000000-0000-4000-8000-000000000039", OptionValue: 5, Label: "Não sei responder.", Score: 0},
		},
	},
	{
		ID:        "00000000-0000-4000-8000-000000000009",
		Number:    9,
		ODSNumber: 6,
		Text:      "A comunidade em que vive possui acesso à água potável?",
		Options: []optionSeed{
			{ID: "10000000-0000-4000-8000-000000000040", OptionValue: 1, Label: "Não há acesso à água potável, seja por abastecimento municipal ou poço.", Score: 100},
			{ID: "10000000-0000-4000-8000-000000000041", OptionValue: 2, Label: "Poucos têm este acesso.", Score: 200},
			{ID: "10000000-0000-4000-8000-000000000042", OptionValue: 3, Label: "Uma parte significativa tem este acesso.", Score: 300},
			{ID: "10000000-0000-4000-8000-000000000043", OptionValue: 4, Label: "Toda a minha comunidade tem acesso à água potável.", Score: 400},
			{ID: "10000000-0000-4000-8000-000000000044", OptionValue: 5, Label: "Não sei responder.", Score: 0},
		},
	},
	{
		ID:        "00000000-0000-4000-8000-000000000010",
		Number:    10,
		ODSNumber: 6,
		Text:      "A comunidade em que vive possui acesso a saneamento básico?",
		Options: []optionSeed{
			{ID: "10000000-0000-4000-8000-000000000045", OptionValue: 1, Label: "Não há rede de esgoto ou soluções individuais adequadas.", Score: 100},
			{ID: "10000000-0000-4000-8000-000000000046", OptionValue: 2, Label: "Poucos têm acesso a saneamento básico.", Score: 200},
			{ID: "10000000-0000-4000-8000-000000000047", OptionValue: 3, Label: "Uma parte significativa tem acesso ao saneamento básico.", Score: 300},
			{ID: "10000000-0000-4000-8000-000000000048", OptionValue: 4, Label: "Toda a minha comunidade tem acesso a saneamento básico de qualidade.", Score: 400},
			{ID: "10000000-0000-4000-8000-000000000049", OptionValue: 5, Label: "Não sei responder.", Score: 0},
		},
	},
	{
		ID:        "00000000-0000-4000-8000-000000000011",
		Number:    11,
		ODSNumber: 2,
		Text:      "Na comunidade em que você vive, você conhece pessoas que passam fome? É do seu conhecimento projetos locais voltados a ajudá-las?",
		Options: []optionSeed{
			{ID: "10000000-0000-4000-8000-000000000050", OptionValue: 1, Label: "Conheço pessoas em situação de fome, e não há projetos voltados a ajudá-las.", Score: 100},
			{ID: "10000000-0000-4000-8000-000000000051", OptionValue: 2, Label: "Conheço pessoas em situação de fome, entretanto há um ou mais projetos voltados para sua ajuda.", Score: 200},
			{ID: "10000000-0000-4000-8000-000000000052", OptionValue: 3, Label: "Não conheço pessoas em situação de fome, e não há projetos voltados para elas onde moro.", Score: 300},
			{ID: "10000000-0000-4000-8000-000000000053", OptionValue: 4, Label: "Não conheço pessoas em situação de fome, e conheço projetos voltados para ajuda destas pessoas.", Score: 400},
			{ID: "10000000-0000-4000-8000-000000000054", OptionValue: 5, Label: "Não sei responder.", Score: 0},
		},
	},
	{
		ID:        "00000000-0000-4000-8000-000000000012",
		Number:    12,
		ODSNumber: 14,
		Text:      "Como você considera o nível de qualidade dos ambientes aquáticos (mares e lagoas) próximos à sua comunidade?",
		Options: []optionSeed{
			{ID: "10000000-0000-4000-8000-000000000055", OptionValue: 1, Label: "Estão sempre sujos e poluídos.", Score: 100},
			{ID: "10000000-0000-4000-8000-000000000056", OptionValue: 2, Label: "Constantemente estão sujos e com lixo.", Score: 200},
			{ID: "10000000-0000-4000-8000-000000000057", OptionValue: 3, Label: "Às vezes estão limpos.", Score: 300},
			{ID: "10000000-0000-4000-8000-000000000058", OptionValue: 4, Label: "Estão sempre limpos e despoluídos.", Score: 400},
			{ID: "10000000-0000-4000-8000-000000000059", OptionValue: 5, Label: "Não tenho ambientes aquáticos próximos.", Score: 0},
		},
	},
	{
		ID:        "00000000-0000-4000-8000-000000000013",
		Number:    13,
		ODSNumber: 14,
		Text:      "Você conhece áreas de preservação marinha na sua região?",
		Options: []optionSeed{
			{ID: "10000000-0000-4000-8000-000000000060", OptionValue: 1, Label: "Não conheço.", Score: 100},
			{ID: "10000000-0000-4000-8000-000000000061", OptionValue: 2, Label: "Conheço ao menos 1.", Score: 200},
			{ID: "10000000-0000-4000-8000-000000000062", OptionValue: 3, Label: "Conheço ao menos 3.", Score: 300},
			{ID: "10000000-0000-4000-8000-000000000063", OptionValue: 4, Label: "Conheço mais de 5.", Score: 400},
			{ID: "10000000-0000-4000-8000-000000000064", OptionValue: 5, Label: "Não sei responder.", Score: 0},
		},
	},
	{
		ID:        "00000000-0000-4000-8000-000000000014",
		Number:    14,
		ODSNumber: 13,
		Text:      "Você conhece áreas de preservação terrestre na sua região?",
		Options: []optionSeed{
			{ID: "10000000-0000-4000-8000-000000000065", OptionValue: 1, Label: "Não conheço.", Score: 100},
			{ID: "10000000-0000-4000-8000-000000000066", OptionValue: 2, Label: "Conheço ao menos 1.", Score: 200},
			{ID: "10000000-0000-4000-8000-000000000067", OptionValue: 3, Label: "Conheço ao menos 3.", Score: 300},
			{ID: "10000000-0000-4000-8000-000000000068", OptionValue: 4, Label: "Conheço mais de 5.", Score: 400},
			{ID: "10000000-0000-4000-8000-000000000069", OptionValue: 5, Label: "Não sei responder.", Score: 0},
		},
	},
	{
		ID:        "00000000-0000-4000-8000-000000000015",
		Number:    15,
		ODSNumber: 15,
		Text:      "As áreas de reflorestamento são essenciais para a preservação da fauna e flora e recuperar áreas degradadas. Você conhece projetos de reflorestamento na sua comunidade?",
		Options: []optionSeed{
			{ID: "10000000-0000-4000-8000-000000000070", OptionValue: 1, Label: "Não conheço nenhuma iniciativa deste gênero.", Score: 100},
			{ID: "10000000-0000-4000-8000-000000000071", OptionValue: 2, Label: "Entre uma e três.", Score: 200},
			{ID: "10000000-0000-4000-8000-000000000072", OptionValue: 3, Label: "Entre três e cinco.", Score: 300},
			{ID: "10000000-0000-4000-8000-000000000073", OptionValue: 4, Label: "De cinco para mais.", Score: 400},
			{ID: "10000000-0000-4000-8000-000000000074", OptionValue: 5, Label: "Não sei responder.", Score: 0},
		},
	},
	{
		ID:        "00000000-0000-4000-8000-000000000016",
		Number:    16,
		ODSNumber: 13,
		Text:      "Em relação às catástrofes naturais, a sua comunidade passou por algum desses problemas nos últimos meses?",
		Options: []optionSeed{
			{ID: "10000000-0000-4000-8000-000000000075", OptionValue: 1, Label: "Não temos nenhuma catástrofe natural nos últimos 3 anos.", Score: 400},
			{ID: "10000000-0000-4000-8000-000000000076", OptionValue: 2, Label: "Tivemos alguns momentos de catástrofe nos últimos 2 anos.", Score: 300},
			{ID: "10000000-0000-4000-8000-000000000077", OptionValue: 3, Label: "Temos frequentemente sofrido com catástrofes anualmente.", Score: 200},
			{ID: "10000000-0000-4000-8000-000000000078", OptionValue: 4, Label: "Temos sofrido com algum tipo de catástrofe natural mais de uma vez no ano.", Score: 100},
			{ID: "10000000-0000-4000-8000-000000000079", OptionValue: 5, Label: "Não sei responder.", Score: 0},
		},
	},
	{
		ID:        "00000000-0000-4000-8000-000000000017",
		Number:    17,
		ODSNumber: 13,
		Text:      "Algumas atividades humanas contribuem para a emissão de gases de efeito estufa. Assinale a opção com que você melhor se identifica.",
		Options: []optionSeed{
			{ID: "10000000-0000-4000-8000-000000000080", OptionValue: 1, Label: "Não mudo minhas atividades em função da emissão de gases de efeito estufa.", Score: 100},
			{ID: "10000000-0000-4000-8000-000000000081", OptionValue: 2, Label: "Raramente faço alguma mudança de hábito em função de GEE.", Score: 200},
			{ID: "10000000-0000-4000-8000-000000000082", OptionValue: 3, Label: "Às vezes faço algumas alterações de hábito para reduzir as emissões de GEE.", Score: 300},
			{ID: "10000000-0000-4000-8000-000000000083", OptionValue: 4, Label: "Sempre busco opções na minha rotina para reduzir as emissões de GEE.", Score: 400},
			{ID: "10000000-0000-4000-8000-000000000084", OptionValue: 5, Label: "Não sei responder.", Score: 0},
		},
	},
	{
		ID:        "00000000-0000-4000-8000-000000000018",
		Number:    18,
		ODSNumber: 11,
		Text:      "Na sua comunidade existem pessoas vivendo em assentamentos ou habitações precários, inadequados ou informais?",
		Options: []optionSeed{
			{ID: "10000000-0000-4000-8000-000000000085", OptionValue: 1, Label: "Não conheço pessoas em situação de habitação precária.", Score: 400},
			{ID: "10000000-0000-4000-8000-000000000086", OptionValue: 2, Label: "Conheço algumas pessoas em situação de habitação precária.", Score: 300},
			{ID: "10000000-0000-4000-8000-000000000087", OptionValue: 3, Label: "Conheço muitas pessoas em situação de habitação precária.", Score: 200},
			{ID: "10000000-0000-4000-8000-000000000088", OptionValue: 4, Label: "Todas as pessoas na minha comunidade vivem em situação de habitação precária.", Score: 100},
			{ID: "10000000-0000-4000-8000-000000000089", OptionValue: 5, Label: "Não sei responder.", Score: 0},
		},
	},
	{
		ID:        "00000000-0000-4000-8000-000000000019",
		Number:    19,
		ODSNumber: 11,
		Text:      "Existem na sua comunidade iniciativas de reciclagem e/ou compostagem?",
		Options: []optionSeed{
			{ID: "10000000-0000-4000-8000-000000000090", OptionValue: 1, Label: "Não existem iniciativas ou não conheço.", Score: 100},
			{ID: "10000000-0000-4000-8000-000000000091", OptionValue: 2, Label: "Existem algumas poucas iniciativas, mas não participo.", Score: 200},
			{ID: "10000000-0000-4000-8000-000000000092", OptionValue: 3, Label: "Existem algumas iniciativas, e às vezes participo.", Score: 300},
			{ID: "10000000-0000-4000-8000-000000000093", OptionValue: 4, Label: "Existem várias iniciativas e participo com frequência.", Score: 400},
			{ID: "10000000-0000-4000-8000-000000000094", OptionValue: 5, Label: "Não sei responder.", Score: 0},
		},
	},
	{
		ID:        "00000000-0000-4000-8000-000000000020",
		Number:    20,
		ODSNumber: 10,
		Text:      "Você conhece iniciativas que promovam aumento de renda para pessoas vivendo abaixo de 50% da mediana da renda na sua comunidade?",
		Options: []optionSeed{
			{ID: "10000000-0000-4000-8000-000000000095", OptionValue: 1, Label: "Não conheço.", Score: 100},
			{ID: "10000000-0000-4000-8000-000000000096", OptionValue: 2, Label: "Conheço apenas uma.", Score: 200},
			{ID: "10000000-0000-4000-8000-000000000097", OptionValue: 3, Label: "Conheço entre uma e três.", Score: 300},
			{ID: "10000000-0000-4000-8000-000000000098", OptionValue: 4, Label: "Conheço mais de três.", Score: 400},
			{ID: "10000000-0000-4000-8000-000000000099", OptionValue: 5, Label: "Não sei responder.", Score: 0},
		},
	},
	{
		ID:        "00000000-0000-4000-8000-000000000021",
		Number:    21,
		ODSNumber: 10,
		Text:      "Você ou alguém que você conhece já foi discriminado em função de gênero, idade, condição física, etnia ou cidade/país de origem?",
		Options: []optionSeed{
			{ID: "10000000-0000-4000-8000-000000000100", OptionValue: 1, Label: "Nunca sofri discriminação de qualquer tipo.", Score: 400},
			{ID: "10000000-0000-4000-8000-000000000101", OptionValue: 2, Label: "Raramente sofro algum tipo de discriminação.", Score: 300},
			{ID: "10000000-0000-4000-8000-000000000102", OptionValue: 3, Label: "Às vezes sofro algum tipo de discriminação.", Score: 200},
			{ID: "10000000-0000-4000-8000-000000000103", OptionValue: 4, Label: "Todos os dias sofro algum tipo de discriminação.", Score: 100},
			{ID: "10000000-0000-4000-8000-000000000104", OptionValue: 5, Label: "Não sei responder.", Score: 0},
		},
	},
	{
		ID:        "00000000-0000-4000-8000-000000000022",
		Number:    22,
		ODSNumber: 16,
		Text:      "Você ou alguém que você conhece já foi vítima de violência física, psicológica ou sexual?",
		Options: []optionSeed{
			{ID: "10000000-0000-4000-8000-000000000105", OptionValue: 1, Label: "Nunca.", Score: 400},
			{ID: "10000000-0000-4000-8000-000000000106", OptionValue: 2, Label: "Raramente.", Score: 300},
			{ID: "10000000-0000-4000-8000-000000000107", OptionValue: 3, Label: "Às vezes.", Score: 200},
			{ID: "10000000-0000-4000-8000-000000000108", OptionValue: 4, Label: "Todos os dias.", Score: 100},
			{ID: "10000000-0000-4000-8000-000000000109", OptionValue: 5, Label: "Não sei responder.", Score: 0},
		},
	},
}
