package main

import (
	"encoding/json"
	"net/http"
	"net/url"
	"time"

	"golang.org/x/sync/errgroup"

	webpush "github.com/SherClockHolmes/webpush-go"
)

const (
	pushSubscriber = "https://github.com/54tor/glaude-code"
	pushTTLSeconds = 3600

	pushSendTimeout = 15 * time.Second
)

var pushHTTPClient = &http.Client{
	Timeout:       pushSendTimeout,
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

type pushEvent struct {
	HomeID    string
	SessionID string
	Title     string
	Kind      string // "asking" ou "waiting"
}

type pushAction struct {
	Action string `json:"action"`
	Title  string `json:"title"`
}

type pushPayload struct {
	Title   string       `json:"title"`
	Body    string       `json:"body"`
	Tag     string       `json:"tag"`
	URL     string       `json:"url"`
	Actions []pushAction `json:"actions"`
}

const (
	pushParallelSends = 8
	// Lus par sw.js : « dismiss » ferme la notification sans ouvrir la session.
	pushActionOpen    = "open"
	pushActionDismiss = "dismiss"
)

var (
	pushTransport   = webpushSend
	pushMayRead     = pushUserMayRead
	pushSessionLive = pushCreatorSessionLive
)

// pushCreatorSessionLive : sans comptes, aucune session ; avec comptes, la session qui a créé l'abonnement doit être encore ouverte
// (révoquée, déconnectée, expirée ou fermée par un changement de mot de passe : l'appareil ne reçoit plus rien).
func pushCreatorSessionLive(sessionID string) bool {
	accountStore, accountsOn, stateErr := authStateFn()
	if stateErr != nil {
		return false
	}
	if !accountsOn {
		return true
	}
	return sessionID != "" && accountStore.SessionLive(sessionID)
}

func webpushSend(subscription pushSubscription, payload []byte) (int, error) {
	publicKey, privateKey, keysErr := pushVapidKeys()
	if keysErr != nil {
		return 0, keysErr
	}
	response, sendErr := webpush.SendNotification(payload, &webpush.Subscription{
		Endpoint: subscription.Endpoint,
		Keys:     webpush.Keys{Auth: subscription.Auth, P256dh: subscription.P256dh},
	}, &webpush.Options{
		Subscriber:      pushSubscriber,
		VAPIDPublicKey:  publicKey,
		VAPIDPrivateKey: privateKey,
		TTL:             pushTTLSeconds,
		Urgency:         webpush.UrgencyHigh,
		HTTPClient:      pushHTTPClient,
	})
	if sendErr != nil {
		return 0, sendErr
	}
	defer response.Body.Close()
	return response.StatusCode, nil
}

// pushUserMayRead : sans comptes tout home est permis ; avec comptes, le compte (actif, intact) et le droit sont relus à chaque envoi.
func pushUserMayRead(userID int64, homeID string) bool {
	accountStore, accountsOn, stateErr := authStateFn()
	if stateErr != nil {
		return false
	}
	if !accountsOn {
		return true
	}
	user, userErr := accountStore.userByID(accountStore.db, userID)
	if userErr != nil || user.Disabled {
		return false
	}
	grantedRights, rightsErr := accountStore.Rights(userID, homeID)
	return rightsErr == nil && grantedRights[RightSessionsRead]
}

func pushWantsEvent(subscription pushSubscription, kind string) bool {
	if kind == "asking" {
		return subscription.Asking
	}
	return subscription.Waiting
}

func pushPayloadFor(subscription pushSubscription, event pushEvent) []byte {
	body := event.Title
	if body == "" {
		body = event.SessionID
	}
	lang := resolveLang(subscription.Lang, "en")
	titleKey := "srv.push." + event.Kind
	encoded, _ := json.Marshal(pushPayload{
		Title: tr(lang, titleKey, nil),
		Body:  body,
		Tag:   event.SessionID,
		URL:   "/?s=" + url.PathEscape(event.SessionID),
		Actions: []pushAction{
			{pushActionOpen, tr(lang, "srv.push.open", nil)},
			{pushActionDismiss, tr(lang, "srv.push.dismiss", nil)},
		},
	})
	return encoded
}

const (
	statusGone     = 410
	statusNotFound = 404
)

func pushStatusFailed(statusCode int) bool {
	isSuccess := statusCode >= 200 && statusCode < 300
	isExpired := statusCode == statusGone || statusCode == statusNotFound
	return !isSuccess && !isExpired
}

func pushDispatch(event pushEvent) {
	subscriptions, loadErr := pushSubscriptionsLoad()
	if loadErr != nil {
		journal("push: abonnements illisibles : %v", loadErr)
		return
	}
	// Envois en parallèle, bornés : un service push lent (15 s au plus par envoi) ne fige plus la boucle de veille N fois.
	var sendGroup errgroup.Group
	sendGroup.SetLimit(pushParallelSends)
	for _, subscription := range subscriptions {
		if !pushWantsEvent(subscription, event.Kind) || !pushMayRead(subscription.UserID, event.HomeID) || !pushSessionLive(subscription.SessionID) {
			continue
		}
		sendGroup.Go(func() error {
			pushSendOne(subscription, event)
			return nil
		})
	}
	sendGroup.Wait()
}

func pushSendOne(subscription pushSubscription, event pushEvent) {
	statusCode, sendErr := pushTransport(subscription, pushPayloadFor(subscription, event))
	if sendErr != nil {
		journal("push: envoi échoué : %v", sendErr)
		return
	}
	if statusCode == statusGone || statusCode == statusNotFound {
		if deleteErr := pushSubscriptionDelete(subscription.Endpoint); deleteErr != nil {
			journal("push: suppression d'un abonnement expiré impossible : %v", deleteErr)
		}
		return
	}
	if pushStatusFailed(statusCode) {
		journal("push: le service push a répondu %d", statusCode)
	}
}
