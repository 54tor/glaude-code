package main

import (
	"slices"
	"testing"
)

// freeTextHarness : un dialogue tiré de l'écran (sans question donnée par le hook) ; landedScreen remplace l'écran une
// fois le texte collé.
func freeTextHarness(t *testing.T, openScreen, landedScreen string) *[]answerStep {
	t.Helper()
	previousScreen, previousKey, previousPaste, previousGuardWait := screenFn, askSendKey, askPasteText, askGuardWait
	t.Cleanup(func() {
		screenFn, askSendKey, askPasteText, askGuardWait = previousScreen, previousKey, previousPaste, previousGuardWait
	})
	sentSteps := &[]answerStep{}
	shownScreen := openScreen
	screenFn = func(string) (string, error) { return shownScreen, nil }
	askSendKey = func(_, key string) error { *sentSteps = append(*sentSteps, answerStep{Key: key}); return nil }
	askPasteText = func(_, text string) error {
		*sentSteps = append(*sentSteps, answerStep{Text: text})
		shownScreen = landedScreen
		return nil
	}
	askGuardWait = 0
	return sentSteps
}

func TestFreeTextIsPastedThenValidatedInTheOpenDialog(t *testing.T) {
	sentSteps := freeTextHarness(t, askRealScreen(t, "single-fresh"), askRealScreen(t, "single-free-typed"))
	if err := answerDialogWithText(id1, "Mauve"); err != nil {
		t.Fatal(err)
	}
	valeurAttendue := []answerStep{{Text: "Mauve"}, {Key: "Enter"}}
	if valeurObtenue := *sentSteps; !slices.Equal(valeurObtenue, valeurAttendue) {
		t.Fatalf("valeurObtenue=%v, valeurAttendue=%v", valeurObtenue, valeurAttendue)
	}
}

// Sans cette garde, Entrée validerait l'option sous le curseur d'un dialogue qui n'a pas reçu le texte.
func TestFreeTextIsNotValidatedWhenItDidNotLand(t *testing.T) {
	unchangedScreen := askRealScreen(t, "single-fresh")
	sentSteps := freeTextHarness(t, unchangedScreen, unchangedScreen)
	if answerDialogWithText(id1, "Mauve") == nil {
		t.Fatal("réponse acceptée alors que le texte n'est pas à l'écran")
	}
	if slices.Contains(*sentSteps, answerStep{Key: "Enter"}) {
		t.Fatalf("Entrée envoyée : %v", *sentSteps)
	}
}

// Un texte égal à une option déjà affichée ne prouve rien : il doit apparaître une fois de plus.
func TestFreeTextEqualToAnOptionMustAppearOnceMore(t *testing.T) {
	unchangedScreen := askRealScreen(t, "single-fresh")
	sentSteps := freeTextHarness(t, unchangedScreen, unchangedScreen)
	if answerDialogWithText(id1, "Rouge") == nil {
		t.Fatal("réponse acceptée sur la seule présence d'une option de même texte")
	}
	if slices.Contains(*sentSteps, answerStep{Key: "Enter"}) {
		t.Fatalf("Entrée envoyée : %v", *sentSteps)
	}
}

func TestFreeTextSendsNothingWithoutDialog(t *testing.T) {
	sentSteps := freeTextHarness(t, askIdleScreen, askIdleScreen)
	if answerDialogWithText(id1, "Mauve") == nil {
		t.Fatal("réponse acceptée sans dialogue ouvert")
	}
	if len(*sentSteps) != 0 {
		t.Fatalf("envoi sans dialogue : %v", *sentSteps)
	}
}

func TestMessagesRouteAnswersTheOpenDialog(t *testing.T) {
	handler, _, _ := web(t)
	sentSteps := freeTextHarness(t, askRealScreen(t, "single-fresh"), askRealScreen(t, "single-free-typed"))
	status(t, handler, "POST", "/v1/sessions/"+id1+"/messages", `{"text":"Mauve","answer":true}`, 201)
	if !slices.Contains(*sentSteps, answerStep{Key: "Enter"}) {
		t.Fatalf("réponse non validée : %v", *sentSteps)
	}
}
