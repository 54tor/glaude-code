package main

// Question AskUserQuestion en attente d'une session, lue dans son transcript : l'appel est écrit avant la réponse, ce qui
// donne son contenu sans le déchiffrer sur l'écran du terminal.

import (
	"encoding/json"
	"strings"
)

const (
	askTailBytes    = 1 << 20
	askMaxQuestions = 4
	askToolName     = "AskUserQuestion"
	// askAnswerSeparator : entre les cases cochées d'une même réponse, tel que Claude Code l'enregistre.
	askAnswerSeparator = ", "
)

type askOption struct {
	Label       string `json:"label"`
	Description string `json:"description,omitempty"`
}

type askQuestion struct {
	Question    string      `json:"question"`
	Header      string      `json:"header,omitempty"`
	MultiSelect bool        `json:"multiSelect"`
	Options     []askOption `json:"options"`
}

type pendingAsk struct {
	ToolUseID string        `json:"toolUseId"`
	Questions []askQuestion `json:"questions"`
}

type askTranscriptBlock struct {
	Type      string          `json:"type"`
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	ToolUseID string          `json:"tool_use_id"`
	Input     json.RawMessage `json:"input"`
	Content   json.RawMessage `json:"content"`
}

func askTranscriptBlocks(transcriptPath string) []askTranscriptBlock {
	var allBlocks []askTranscriptBlock
	for _, transcriptLine := range tailLines(transcriptPath, askTailBytes) {
		var event struct {
			Message struct {
				Content json.RawMessage `json:"content"`
			} `json:"message"`
		}
		var blocks []askTranscriptBlock
		if json.Unmarshal(transcriptLine, &event) != nil || json.Unmarshal(event.Message.Content, &blocks) != nil {
			continue
		}
		allBlocks = append(allBlocks, blocks...)
	}
	return allBlocks
}

// pendingQuestion : le dernier appel d'outil du transcript, s'il est un AskUserQuestion valide et le seul sans résultat ; nil sinon.
func pendingQuestion(transcriptPath string) *pendingAsk {
	var lastToolUse *askTranscriptBlock
	unansweredToolUses := map[string]bool{}
	blocks := askTranscriptBlocks(transcriptPath)
	for blockIndex := range blocks {
		switch blocks[blockIndex].Type {
		case "tool_use":
			lastToolUse = &blocks[blockIndex]
			unansweredToolUses[blocks[blockIndex].ID] = true
		case "tool_result":
			delete(unansweredToolUses, blocks[blockIndex].ToolUseID)
		}
	}
	if lastToolUse == nil || lastToolUse.Name != askToolName || lastToolUse.ID == "" {
		return nil
	}
	// Un autre outil encore sans résultat peut avoir son propre dialogue (autorisation) à l'écran.
	isOnlyUnansweredToolUse := len(unansweredToolUses) == 1 && unansweredToolUses[lastToolUse.ID]
	if !isOnlyUnansweredToolUse {
		return nil
	}
	var toolInput struct {
		Questions []askQuestion `json:"questions"`
	}
	if json.Unmarshal(lastToolUse.Input, &toolInput) != nil || !areAskQuestionsValid(toolInput.Questions) {
		return nil
	}
	return &pendingAsk{ToolUseID: lastToolUse.ID, Questions: toolInput.Questions}
}

func areAskQuestionsValid(questions []askQuestion) bool {
	if len(questions) == 0 || len(questions) > askMaxQuestions {
		return false
	}
	hasSubmitTab := len(questions) > 1
	for _, question := range questions {
		// L'onglet final ne se reconnaît qu'à ses en-têtes : sans eux, aucune touche ne peut y être envoyée sûrement.
		isHeaderMissing := hasSubmitTab && strings.TrimSpace(question.Header) == ""
		if len(question.Options) == 0 || len(question.Options) > askMaxDigitOptions || isHeaderMissing {
			return false
		}
	}
	return true
}
