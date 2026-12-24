package main

import (
	"reflect"
	"strings"
	"testing"
)

func keySteps(keys ...string) []answerStep {
	steps := make([]answerStep, 0, len(keys))
	for _, key := range keys {
		steps = append(steps, answerStep{Key: key})
	}
	return steps
}

func optionsNamed(labels ...string) []askOption {
	options := make([]askOption, 0, len(labels))
	for _, label := range labels {
		options = append(options, askOption{Label: label})
	}
	return options
}

var (
	colourQuestion = askQuestion{Question: "Quelle couleur ?", Options: optionsNamed("Rouge", "Vert", "Bleu")}
	fruitQuestion  = askQuestion{Question: "Quels fruits ?", MultiSelect: true, Options: optionsNamed("Pomme", "Poire", "Kiwi")}
	sportQuestion  = askQuestion{Question: "Quels sports ?", MultiSelect: true, Options: optionsNamed("Judo", "Golf")}
	sizeQuestion   = askQuestion{Question: "Quelle taille ?", Options: optionsNamed("Petit", "Grand")}
	dayQuestion    = askQuestion{Question: "Quels jours ?", MultiSelect: true, Options: optionsNamed("Lundi", "Mardi", "Jeudi")}
	animalQuestion = askQuestion{Question: "Quel animal ?", Options: optionsNamed("Chat", "Chien")}
)

// Suites relevées sur la CLI : testdata/ask/README.md.
var answerKeysCases = []struct {
	name           string
	questions      []askQuestion
	replies        []askReply
	valeurAttendue []answerStep
}{
	{"une question à choix unique", []askQuestion{colourQuestion}, []askReply{{Selected: []int{1}}}, keySteps("2")},
	{"une question à cases", []askQuestion{fruitQuestion}, []askReply{{Selected: []int{0, 2}}}, keySteps("1", "3", "Down", "Down", "Down", "Down", "Enter")},
	{"cases données dans le désordre", []askQuestion{fruitQuestion}, []askReply{{Selected: []int{2, 0}}}, keySteps("1", "3", "Down", "Down", "Down", "Down", "Enter")},
	{"réponse libre sur un choix unique", []askQuestion{colourQuestion}, []askReply{{Other: "Mauve"}},
		append(keySteps("Down", "Down", "Down"), answerStep{Text: "Mauve"}, answerStep{Key: "Enter"})},
	{"réponse libre avec des cases", []askQuestion{sportQuestion}, []askReply{{Selected: []int{1}, Other: "Escrime"}},
		append(keySteps("2", "Down", "Down"), answerStep{Text: "Escrime"}, answerStep{Key: "Down"}, answerStep{Key: "Enter"})},
	{"une question à cases sans rien de coché", []askQuestion{sportQuestion}, []askReply{{}}, keySteps("Down", "Down", "Down", "Enter", "1")},
	{"deux questions, les cases laissées vides", []askQuestion{sportQuestion, animalQuestion}, []askReply{{}, {Selected: []int{0}}},
		keySteps("Down", "Down", "Down", "Enter", "1", "1")},
	{"trois questions", []askQuestion{sizeQuestion, dayQuestion, animalQuestion},
		[]askReply{{Selected: []int{1}}, {Selected: []int{0, 2}}, {Other: "Un lama, pas un chat"}},
		append(keySteps("2", "1", "3", "Down", "Down", "Down", "Down", "Enter", "Down", "Down"),
			answerStep{Text: "Un lama, pas un chat"}, answerStep{Key: "Enter"}, answerStep{Key: "1"})},
}

func TestAnswerKeysFollowsRecordedGrammar(t *testing.T) {
	for _, testCase := range answerKeysCases {
		valeurObtenue, err := answerKeys(testCase.questions, testCase.replies)
		if err != nil {
			t.Errorf("%s : erreur inattendue %v", testCase.name, err)
			continue
		}
		if !reflect.DeepEqual(valeurObtenue, testCase.valeurAttendue) {
			t.Errorf("%s : obtenu %v, attendu %v", testCase.name, valeurObtenue, testCase.valeurAttendue)
		}
	}
}

func TestAnswerKeysOnlyAllowedKeys(t *testing.T) {
	for _, testCase := range answerKeysCases {
		steps, _ := answerKeys(testCase.questions, testCase.replies)
		for _, step := range steps {
			if _, isAllowed := allowedKeys[step.Key]; step.Text == "" && !isAllowed {
				t.Errorf("%s : touche %q absente de allowedKeys", testCase.name, step.Key)
			}
		}
	}
}

func TestAnswerKeysRejectsInvalidReplies(t *testing.T) {
	casRefuses := []struct {
		name      string
		questions []askQuestion
		replies   []askReply
	}{
		{"moins de réponses que de questions", []askQuestion{sizeQuestion, animalQuestion}, []askReply{{Selected: []int{0}}}},
		{"indice hors bornes", []askQuestion{colourQuestion}, []askReply{{Selected: []int{3}}}},
		{"indice négatif", []askQuestion{colourQuestion}, []askReply{{Selected: []int{-1}}}},
		{"indice en double", []askQuestion{fruitQuestion}, []askReply{{Selected: []int{1, 1}}}},
		{"deux indices sur un choix unique", []askQuestion{colourQuestion}, []askReply{{Selected: []int{0, 1}}}},
		{"indice et réponse libre sur un choix unique", []askQuestion{colourQuestion}, []askReply{{Selected: []int{0}, Other: "Mauve"}}},
		{"réponse vide", []askQuestion{colourQuestion}, []askReply{{}}},
		{"réponse libre faite d'espaces", []askQuestion{colourQuestion}, []askReply{{Other: "   "}}},
		{"réponse libre trop longue", []askQuestion{colourQuestion}, []askReply{{Other: strings.Repeat("a", sendMax+1)}}},
		{"réponse libre sur plusieurs lignes", []askQuestion{colourQuestion}, []askReply{{Other: "ligne\nautre"}}},
		{"réponse libre avec tabulation", []askQuestion{colourQuestion}, []askReply{{Other: "a\tb"}}},
		{"réponse libre fermant le collage protégé", []askQuestion{colourQuestion}, []askReply{{Other: "a\x1b[201~1"}}},
		{"réponse libre avec Ctrl+C", []askQuestion{colourQuestion}, []askReply{{Other: "a\x03"}}},
		{"réponse libre avec DEL", []askQuestion{colourQuestion}, []askReply{{Other: "a\x7f"}}},
		{"réponse libre avec contrôle C1", []askQuestion{colourQuestion}, []askReply{{Other: "a\u009b31m"}}},
		{"réponse libre en UTF-8 invalide", []askQuestion{colourQuestion}, []askReply{{Other: "a\xff"}}},
	}
	for _, testCase := range casRefuses {
		if steps, err := answerKeys(testCase.questions, testCase.replies); err == nil {
			t.Errorf("%s : accepté, suite %v", testCase.name, steps)
		}
	}
}
