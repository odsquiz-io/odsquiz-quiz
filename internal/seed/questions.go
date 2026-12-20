package seed

import (
	"fmt"
	"time"

	"github.com/kauanpecanha/odsquiz-quiz/internal/models"
	"github.com/kauanpecanha/odsquiz-quiz/internal/questionnaire"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// questionSeed is a question of the current edition. Its options go from the worst situation (a) to
// the best (d), worth 100 to 400 points; the fifth one, such as "Não sei ou prefiro não responder",
// is worth nothing and stays out of the averages.
type questionSeed struct {
	Number    int
	Block     string
	ODSNumber int
	Text      string
	Options   [5]string
}

var optionScores = [5]int{100, 200, 300, 400, 0}

// The ids of a 2026 question and of its options embed the edition and the question number, so they
// never change between deploys and never collide with the ids of the 2022 questionnaire.
func questionID(number int) string {
	return fmt.Sprintf("00000000-0000-4000-8%03d-%012d", questionnaire.Edition%1000, number)
}

func optionID(number, value int) string {
	return fmt.Sprintf("10000000-0000-4000-8%03d-%012d", questionnaire.Edition%1000, number*10+value)
}

func Questions(db *gorm.DB) error {
	now := time.Now()

	return db.Transaction(func(tx *gorm.DB) error {
		err := tx.Model(&models.QuizQuestion{}).
			Where("edition <> ? AND active", questionnaire.Edition).
			Updates(map[string]any{"active": false, "updated_at": now}).Error
		if err != nil {
			return err
		}

		for _, item := range questions {
			question := models.QuizQuestion{
				ID:        questionID(item.Number),
				Edition:   questionnaire.Edition,
				Number:    item.Number,
				Block:     item.Block,
				Text:      item.Text,
				ODSNumber: item.ODSNumber,
				Active:    true,
				CreatedAt: now,
				UpdatedAt: now,
			}

			err := tx.Clauses(clause.OnConflict{
				Columns: []clause.Column{{Name: "id"}},
				DoUpdates: clause.AssignmentColumns([]string{
					"edition",
					"number",
					"block",
					"text",
					"ods_number",
					"active",
					"updated_at",
				}),
			}).Create(&question).Error
			if err != nil {
				return err
			}

			for index, label := range item.Options {
				option := models.QuizAnswerOption{
					ID:          optionID(item.Number, index+1),
					QuestionID:  question.ID,
					OptionValue: index + 1,
					Label:       label,
					Score:       optionScores[index],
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

var questions = []questionSeed{
	{
		Number:    1,
		Block:     "A",
		ODSNumber: 6,
		Text:      "A água que chega à sua casa e à sua rua é potável (própria para beber) e chega todos os dias?",
		Options: [5]string{
			"Não há água potável, nem da rede nem de poço.",
			"Poucas casas têm água potável, ou falta água com frequência.",
			"A maioria das casas tem água potável, com faltas de vez em quando.",
			"Todas as casas têm água potável todos os dias.",
			"Não sei ou prefiro não responder.",
		},
	},
	{
		Number:    2,
		Block:     "A",
		ODSNumber: 6,
		Text:      "Na sua rua, o esgoto é coletado e tratado?",
		Options: [5]string{
			"Não há rede de esgoto nem fossa adequada; o esgoto corre a céu aberto ou vai direto para o rio.",
			"Poucas casas têm rede de esgoto ou fossa adequada.",
			"A maioria das casas tem rede de esgoto ou fossa adequada.",
			"Todas as casas têm coleta de esgoto, e o esgoto é tratado antes de chegar ao rio.",
			"Não sei ou prefiro não responder.",
		},
	},
	{
		Number:    3,
		Block:     "A",
		ODSNumber: 7,
		Text:      "Como é a energia na sua casa e no seu bairro?",
		Options: [5]string{
			"A luz falta com frequência, ou é preciso cozinhar com lenha ou carvão por falta de gás.",
			"A energia chega bem, mas ainda não conseguimos adotar medidas de economia.",
			"Conseguimos economizar energia (lâmpadas LED, desligar o que não está em uso, aparelhos mais eficientes).",
			"Além de economizar, há fontes renováveis em casa, na escola ou no bairro (painel solar, aquecedor solar, biodigestor).",
			"Não sei ou prefiro não responder.",
		},
	},
	{
		Number:    4,
		Block:     "A",
		ODSNumber: 12,
		Text:      "Na sua casa, como é feita a separação do lixo?",
		Options: [5]string{
			"Não separamos; todo o lixo vai junto.",
			"Separamos alguns recicláveis, quando dá.",
			"Separamos os recicláveis com frequência e levamos pilhas, eletrônicos e óleo de cozinha a pontos de coleta.",
			"Separamos todos os dias recicláveis, orgânicos (restos de comida), itens de logística reversa e rejeitos, e cada um tem o destino certo.",
			"Não há coleta seletiva onde moro, não sei ou prefiro não responder.",
		},
	},
	{
		Number:    5,
		Block:     "A",
		ODSNumber: 12,
		Text:      "Antes de comprar alguma coisa, e depois de usá-la, como você costuma agir?",
		Options: [5]string{
			"Compro sem pensar muito em durabilidade, desperdício ou impacto.",
			"Às vezes penso se preciso mesmo ou se o produto dura.",
			"Costumo comprar só o necessário e reaproveitar, consertar ou doar o que não uso.",
			"Sempre compro só o necessário, reaproveito, conserto ou doo, e evito desperdiçar comida.",
			"Não sei ou prefiro não responder.",
		},
	},
	{
		Number:    6,
		Block:     "A",
		ODSNumber: 2,
		Text:      "De onde vem a maior parte das verduras, frutas e ovos consumidos na sua casa?",
		Options: [5]string{
			"É difícil encontrar esses alimentos perto de casa, ou o preço não permite comprar com frequência.",
			"Do mercado, sem saber de onde vêm.",
			"Às vezes da feira ou de quem produz na região.",
			"Na maior parte, de agricultores familiares da região, de produção orgânica ou agroecológica, ou de horta (própria, comunitária ou da escola).",
			"Não sei ou prefiro não responder.",
		},
	},
	{
		Number:    7,
		Block:     "A",
		ODSNumber: 5,
		Text:      "Na sua casa, como são divididas as tarefas domésticas e de cuidado (limpar, cozinhar, cuidar de crianças, de pessoas idosas ou doentes)?",
		Options: [5]string{
			"Ficam quase todas com uma única pessoa, geralmente uma mulher.",
			"Ficam principalmente com as mulheres da casa, com ajuda de vez em quando.",
			"São divididas, mas não de forma igual.",
			"São divididas de forma igual entre quem mora na casa, sem diferença por gênero.",
			"Moro só, não sei ou prefiro não responder.",
		},
	},
	{
		Number:    8,
		Block:     "B",
		ODSNumber: 3,
		Text:      "Na sua rua aparecem água parada, focos de mosquito, ratos ou animais abandonados e doentes?",
		Options: [5]string{
			"Sim, com frequência, e já houve casos de dengue, leptospirose ou outra doença.",
			"Sim, com frequência, mas não sei de casos de doença.",
			"Às vezes, e há ações de prevenção (agentes de endemias, castração, limpeza).",
			"Raramente, porque a prevenção é regular.",
			"Não sei ou prefiro não responder.",
		},
	},
	{
		Number:    9,
		Block:     "B",
		ODSNumber: 11,
		Text:      "Como funciona a coleta de lixo no seu bairro?",
		Options: [5]string{
			"Não há coleta regular; o lixo acaba queimado, em terrenos ou no rio.",
			"Há coleta comum, mas não há coleta seletiva, ecoponto ou compostagem.",
			"Há coleta seletiva, ecoponto ou cooperativa de reciclagem, mas pouca gente participa.",
			"Há coleta seletiva, ecoponto ou compostagem, e a maior parte da vizinhança participa.",
			"Não sei ou prefiro não responder.",
		},
	},
	{
		Number:    10,
		Block:     "B",
		ODSNumber: 9,
		Text:      "Como são a internet e a estrutura de ruas, pontes e estradas no seu bairro?",
		Options: [5]string{
			"Não há internet, e as vias são ruins ou ficam bloqueadas com frequência.",
			"A internet é instável, e as vias têm problemas frequentes.",
			"A internet funciona bem na maior parte do bairro, e as vias estão razoáveis.",
			"Há internet de qualidade, também em escolas e espaços públicos, e vias bem cuidadas e preparadas para chuvas fortes.",
			"Não sei ou prefiro não responder.",
		},
	},
	{
		Number:    11,
		Block:     "B",
		ODSNumber: 11,
		Text:      "Como você se desloca no dia a dia para trabalhar, estudar ou ir ao posto de saúde?",
		Options: [5]string{
			"Não há transporte público; é preciso pedir carona ou caminhar longas distâncias sem segurança.",
			"Há ônibus, mas a passagem pesa no orçamento, ou o ônibus demora ou vem lotado.",
			"O transporte público é razoável, ou dá para ir a pé ou de bicicleta com alguma segurança.",
			"Há transporte público frequente e com preço acessível, e calçadas e ciclovias seguras.",
			"Não sei ou prefiro não responder.",
		},
	},
	{
		Number:    12,
		Block:     "B",
		ODSNumber: 10,
		Text:      "Uma pessoa idosa, uma pessoa cadeirante ou uma pessoa com deficiência visual consegue circular sem ajuda no seu bairro e usar os serviços (calçadas, rampas, ônibus, escola, posto de saúde)?",
		Options: [5]string{
			"Não consegue; faltam calçadas e acessos.",
			"Consegue com muita dificuldade.",
			"Consegue em parte do bairro.",
			"Consegue, com segurança e autonomia.",
			"Não sei ou prefiro não responder.",
		},
	},
	{
		Number:    13,
		Block:     "B",
		ODSNumber: 11,
		Text:      "Na sua comunidade, incluindo a sua casa, há moradias com algum destes problemas: mais de 3 pessoas por quarto; falta de água encanada; falta de esgoto ou fossa; falta de coleta de lixo; construção em área de risco de deslizamento ou enchente?",
		Options: [5]string{
			"Quase todas as moradias têm algum desses problemas.",
			"Muitas moradias.",
			"Algumas moradias.",
			"Nenhuma, que eu saiba.",
			"Não sei ou prefiro não responder.",
		},
	},
	{
		Number:    14,
		Block:     "C",
		ODSNumber: 13,
		Text:      "Nos últimos cinco anos, sua rua ou seu bairro passou por chuvas muito fortes, deslizamentos, enchentes, secas ou ondas de calor?",
		Options: [5]string{
			"Sim, mais de uma vez por ano.",
			"Sim, quase todo ano.",
			"Uma ou duas vezes nesse período.",
			"Não houve nenhum desses eventos.",
			"Não sei ou prefiro não responder.",
		},
	},
	{
		Number:    15,
		Block:     "C",
		ODSNumber: 13,
		Text:      "Se vier uma chuva forte, as pessoas da sua casa sabem o que fazer?",
		Options: [5]string{
			"Não sabemos se moramos em área de risco nem para onde ir.",
			"Sabemos que há risco, mas não recebemos alertas.",
			"Recebemos alertas da Defesa Civil (SMS 40199, sirene ou aplicativo).",
			"Recebemos alertas, conhecemos o ponto de apoio e a rota de saída, e já participamos de simulado.",
			"Não sei ou prefiro não responder.",
		},
	},
	{
		Number:    16,
		Block:     "C",
		ODSNumber: 13,
		Text:      "Andar de carro ou moto, desmatar e deixar lixo em lixões liberam gases que aquecem o planeta. No seu dia a dia, você consegue fazer escolhas que reduzem esses gases (por exemplo: andar a pé, de bicicleta ou de ônibus; reciclar; evitar desperdício)?",
		Options: [5]string{
			"Ainda não penso nisso no dia a dia.",
			"Raramente.",
			"Às vezes.",
			"Sempre que posso.",
			"Não sei ou prefiro não responder.",
		},
	},
	{
		Number:    17,
		Block:     "C",
		ODSNumber: 14,
		Text:      "Como estão os rios, lagoas, praias ou mangues mais próximos de onde você mora? (O lixo e o esgoto levados pelos rios chegam ao mar.)",
		Options: [5]string{
			"Sempre sujos e poluídos.",
			"Muitas vezes sujos ou com lixo.",
			"Às vezes limpos, às vezes sujos.",
			"Sempre limpos.",
			"Não há rios, lagoas ou praias perto de mim, não sei ou prefiro não responder.",
		},
	},
	{
		Number:    18,
		Block:     "C",
		ODSNumber: 14,
		Text:      "Com que frequência você usa descartáveis de plástico (sacolas, copos, canudos, embalagens de isopor)?",
		Options: [5]string{
			"Todos os dias, e eles vão para o lixo comum.",
			"Com frequência, mas separo para reciclagem.",
			"Raramente; quando posso, uso itens reutilizáveis.",
			"Quase nunca; uso sacola, garrafa e pote reutilizáveis.",
			"Não sei ou prefiro não responder.",
		},
	},
	{
		Number:    19,
		Block:     "C",
		ODSNumber: 15,
		Text:      "Você conhece áreas protegidas na sua região (parques, reservas, RPPNs, unidades de conservação)?",
		Options: [5]string{
			"Não conheço nenhuma.",
			"Conheço 1 ou 2.",
			"Conheço de 3 a 5.",
			"Conheço mais de 5.",
			"Não sei ou prefiro não responder.",
		},
	},
	{
		Number:    20,
		Block:     "C",
		ODSNumber: 15,
		Text:      "Você conhece projetos de reflorestamento, de recuperação de nascentes ou de matas na beira dos rios onde você mora?",
		Options: [5]string{
			"Não conheço nenhum.",
			"Conheço um ou dois.",
			"Conheço vários.",
			"Conheço e já participei (plantio, mutirão, viveiro de mudas).",
			"Não sei ou prefiro não responder.",
		},
	},
	{
		Number:    21,
		Block:     "D",
		ODSNumber: 3,
		Text:      "Perto de onde você mora, é possível conseguir atendimento público de saúde quando precisa?",
		Options: [5]string{
			"Não há serviço público de saúde perto de casa.",
			"Há posto de saúde, mas com estrutura ruim ou espera muito longa.",
			"Há atendimento básico, mas para exames e especialistas é preciso ir a outro bairro ou cidade.",
			"Há Unidade de Saúde da Família, com agente comunitário de saúde que visita a rua, e encaminhamento para exames e hospital quando preciso.",
			"Uso apenas plano de saúde, não sei ou prefiro não responder.",
		},
	},
	{
		Number:    22,
		Block:     "D",
		ODSNumber: 4,
		Text:      "Como são as escolas e creches públicas perto de onde você mora?",
		Options: [5]string{
			"Não há escola ou creche perto; as crianças precisam se deslocar muito.",
			"Há escola, mas com estrutura ruim (sem biblioteca, internet ou acessibilidade) ou com falta de docentes.",
			"Há escola com estrutura razoável, mas faltam vagas em creche ou em tempo integral.",
			"Há creche e escola com boa estrutura, docentes e vagas para todas as crianças.",
			"Não sei ou prefiro não responder.",
		},
	},
	{
		Number:    23,
		Block:     "D",
		ODSNumber: 4,
		Text:      "A escola do seu bairro, ou onde você estuda ou estudou, trabalha temas como meio ambiente, direitos humanos, igualdade e os ODS?",
		Options: [5]string{
			"Não trabalha esses temas.",
			"Só em datas comemorativas.",
			"Em alguns projetos ao longo do ano.",
			"Durante todo o ano, com projetos que envolvem a comunidade (horta, coleta seletiva, gincanas).",
			"Não sei ou prefiro não responder.",
		},
	},
	{
		Number:    24,
		Block:     "D",
		ODSNumber: 8,
		Text:      "Na região onde você mora, como são as oportunidades de trabalho?",
		Options: [5]string{
			"Quase não há trabalho perto; é preciso ir para outros bairros ou cidades.",
			"A maior parte do trabalho é informal, sem carteira assinada ou direitos.",
			"Há empregos formais e pequenos negócios, mas é difícil para jovens conseguir o primeiro emprego.",
			"Há trabalho formal, negócios locais fortes (comércio, indústria, agricultura, turismo) e apoio a jovens e a quem quer empreender.",
			"Não sei ou prefiro não responder.",
		},
	},
	{
		Number:    25,
		Block:     "D",
		ODSNumber: 5,
		Text:      "No seu bairro e na sua cidade, mulheres ocupam posições de liderança (associação de moradores, direção de escola, Câmara de Vereadores, comando de empresas)?",
		Options: [5]string{
			"Praticamente nenhuma.",
			"Poucas.",
			"Várias, mas ainda são minoria.",
			"Tantas posições quanto os homens.",
			"Não sei ou prefiro não responder.",
		},
	},
	{
		Number:    26,
		Block:     "D",
		ODSNumber: 16,
		Text:      "Você ou alguém da sua casa participa de decisões sobre o bairro ou a cidade (associação de moradores, conselho escolar, conselhos municipais, audiências públicas)?",
		Options: [5]string{
			"Não conheço esses espaços.",
			"Conheço, mas nunca participei.",
			"Já participei algumas vezes.",
			"Participo com regularidade.",
			"Não sei ou prefiro não responder.",
		},
	},
	{
		Number:    27,
		Block:     "D",
		ODSNumber: 17,
		Text:      "No seu bairro ou na sua cidade, escolas, universidades, prefeitura, empresas e organizações sociais trabalham juntas em projetos para a comunidade?",
		Options: [5]string{
			"Não conheço nenhuma parceria desse tipo.",
			"Conheço algumas, mas são pontuais e pouco divulgadas.",
			"Há parcerias contínuas, com resultados que a comunidade percebe.",
			"Há parcerias contínuas, com resultados divulgados e espaço para a comunidade participar.",
			"Não sei ou prefiro não responder.",
		},
	},
	{
		Number:    28,
		Block:     "E",
		ODSNumber: 1,
		Text:      "Somando o dinheiro que entra na sua casa por mês (salários, bicos, aposentadoria, pensão e benefícios como Bolsa Família ou BPC), quanto a casa recebe ao todo?",
		Options: [5]string{
			"Sem renda no momento, ou até 1 salário mínimo.",
			"Mais de 1 até 2 salários mínimos.",
			"Mais de 2 até 5 salários mínimos.",
			"Mais de 5 salários mínimos.",
			"Não sei ou prefiro não responder.",
		},
	},
	{
		Number:    29,
		Block:     "E",
		ODSNumber: 1,
		Text:      "Quando uma família da sua rua perde a renda ou tem a casa atingida por enchente ou deslizamento, há apoio público (CRAS, Cadastro Único, Defesa Civil, aluguel social)?",
		Options: [5]string{
			"Não há apoio.",
			"Às vezes, mas o apoio demora ou não é suficiente.",
			"Geralmente há algum apoio.",
			"Sim, o apoio chega rápido e acompanha a família até a recuperação.",
			"Não sei ou prefiro não responder.",
		},
	},
	{
		Number:    30,
		Block:     "E",
		ODSNumber: 2,
		Text:      "Nos últimos três meses, faltou dinheiro para comprar comida na sua casa ou em casas da sua rua?",
		Options: [5]string{
			"Sim, com frequência, e não há ajuda no bairro.",
			"Sim, algumas vezes; há alguma ajuda (cozinha solidária, cesta básica, banco de alimentos).",
			"Raramente.",
			"Não; a comida tem sido suficiente e variada.",
			"Não sei ou prefiro não responder.",
		},
	},
	{
		Number:    31,
		Block:     "E",
		ODSNumber: 16,
		Text:      "Você se sente em segurança ao andar na sua rua e no seu bairro?",
		Options: [5]string{
			"Não, nem durante o dia.",
			"Só durante o dia e em alguns lugares.",
			"Quase sempre, de dia e à noite, com alguns cuidados.",
			"Sim, a qualquer hora.",
			"Não sei ou prefiro não responder.",
		},
	},
	{
		Number:    32,
		Block:     "E",
		ODSNumber: 10,
		Text:      "Você ou alguém próximo já sofreu discriminação por causa de gênero, idade, deficiência, orientação sexual, religião, condição econômica ou lugar de origem?",
		Options: [5]string{
			"Sim, com frequência.",
			"Sim, algumas vezes.",
			"Raramente.",
			"Nunca, que eu saiba.",
			"Não sei ou prefiro não responder.",
		},
	},
	{
		Number:    33,
		Block:     "E",
		ODSNumber: 18,
		Text:      "Você ou alguém próximo já sofreu tratamento diferente por causa da cor da pele, raça ou etnia (no trabalho, no comércio, na escola, no atendimento de saúde ou numa abordagem policial)?",
		Options: [5]string{
			"Sim, com frequência.",
			"Sim, algumas vezes.",
			"Raramente.",
			"Nunca, que eu saiba.",
			"Não sei ou prefiro não responder.",
		},
	},
	{
		Number:    34,
		Block:     "E",
		ODSNumber: 18,
		Text:      "No seu bairro, na sua escola e na sua cidade, pessoas negras e indígenas ocupam posições de liderança, e a história e a cultura afro-brasileira e indígena são valorizadas (na escola, em quilombos, terreiros, festas e espaços culturais)?",
		Options: [5]string{
			"Quase não aparecem.",
			"Aparecem só em datas comemorativas.",
			"Aparecem em alguns espaços e projetos.",
			"Sim, em lideranças, na escola e na vida cultural da cidade.",
			"Não sei ou prefiro não responder.",
		},
	},
}
