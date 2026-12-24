package main

// Suite de touches qui répond à un dialogue AskUserQuestion depuis son état d'ouverture (curseur sur la ligne 1 de chaque
// onglet). Grammaire relevée sur la CLI : testdata/ask/README.md.

import (
	"errors"
	"slices"
	"strconv"
	"strings"
)

type askReply struct {
	Selected []int  `json:"selected"`
	Other    string `json:"other,omitempty"`
}

// answerStep : une touche de allowedKeys, ou un texte à coller (réponse libre).
type answerStep struct {
	Key  string
	Text string
}

const (
	askSubmitAnswersKey = "1"
	askMaxDigitOptions  = 9
)

var errAskReply = errors.New("invalid answer")

func answerKeys(questions []askQuestion, replies []askReply) ([]answerStep, error) {
	stepGroups, err := answerStepGroups(questions, replies)
	return slices.Concat(stepGroups...), err
}

// answerStepGroups : un groupe d'étapes par question, plus un dernier pour l'onglet de validation s'il existe ; l'indice
// du groupe dit quel onglet doit être à l'écran pendant ses étapes.
func answerStepGroups(questions []askQuestion, replies []askReply) ([][]answerStep, error) {
	if len(replies) != len(questions) {
		return nil, errAskReply
	}
	var stepGroups [][]answerStep
	for questionIndex, question := range questions {
		reply := replies[questionIndex]
		if !isAskReplyValid(question, reply) {
			return nil, errAskReply
		}
		if question.MultiSelect {
			stepGroups = append(stepGroups, multiSelectSteps(question, reply))
		} else {
			stepGroups = append(stepGroups, singleSelectSteps(question, reply))
		}
	}
	// La CLI ajoute aussi l'onglet final à une question seule laissée vide.
	hasSubmitTab := len(questions) > 1 || isEmptyReply(replies[0])
	if hasSubmitTab {
		stepGroups = append(stepGroups, []answerStep{{Key: askSubmitAnswersKey}})
	}
	return stepGroups, nil
}

func isEmptyReply(reply askReply) bool { return len(reply.Selected) == 0 && reply.Other == "" }

func isAskReplyValid(question askQuestion, reply askReply) bool {
	hasOther := reply.Other != ""
	isOtherUsable := checkSendText(reply.Other) == nil && !strings.ContainsAny(reply.Other, "\r\n\t")
	if hasOther && !isOtherUsable {
		return false
	}
	if len(question.Options) > askMaxDigitOptions {
		return false
	}
	seenOptions := map[int]bool{}
	for _, optionIndex := range reply.Selected {
		isInRange := optionIndex >= 0 && optionIndex < len(question.Options)
		if !isInRange || seenOptions[optionIndex] {
			return false
		}
		seenOptions[optionIndex] = true
	}
	answerCount := len(reply.Selected)
	if hasOther {
		answerCount++
	}
	return question.MultiSelect || answerCount == 1
}

func singleSelectSteps(question askQuestion, reply askReply) []answerStep {
	if reply.Other == "" {
		return []answerStep{{Key: digitKey(reply.Selected[0])}}
	}
	steps := downSteps(len(question.Options))
	return append(steps, answerStep{Text: reply.Other}, answerStep{Key: "Enter"})
}

func multiSelectSteps(question askQuestion, reply askReply) []answerStep {
	var steps []answerStep
	for _, optionIndex := range slices.Sorted(slices.Values(reply.Selected)) {
		steps = append(steps, answerStep{Key: digitKey(optionIndex)})
	}
	steps = append(steps, downSteps(len(question.Options))...)
	if reply.Other != "" {
		steps = append(steps, answerStep{Text: reply.Other})
	}
	return append(steps, answerStep{Key: "Down"}, answerStep{Key: "Enter"})
}

func digitKey(optionIndex int) string { return strconv.Itoa(optionIndex + 1) }

func downSteps(count int) []answerStep {
	steps := make([]answerStep, 0, count)
	for range count {
		steps = append(steps, answerStep{Key: "Down"})
	}
	return steps
}
