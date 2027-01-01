# Changelog

Format : [Keep a Changelog](https://keepachangelog.com/fr/1.1.0/), versions : [SemVer](https://semver.org/lang/fr/).

## [Non publié]

### Ajouté
- Écran tactile, vue terminal d'une session : une barre de touches sous le terminal (Échap, Tab, Ctrl+C, les quatre flèches, Entrée) quand la saisie est active. Elles partent telles quelles dans le terminal et ne ferment pas le clavier.

### Modifié
- Téléphone : la vue terminal d'une session occupe toute la page ; la conversation et la rangée dossier, modèle, branche s'effacent tant qu'elle est affichée.
- Vue terminal : « Mode visuel » rejoint la barre « Saisie active », une seule barre au-dessus du terminal.
- Nouvelle session : le message en cours de saisie est gardé dans le navigateur ; fermer la fenêtre ou recharger la page ne le perd plus, et il est effacé une fois la session lancée. Les images jointes et les textes préremplis ne sont pas gardés.
- Téléphone : l'historique des notifications s'ouvre depuis l'en-tête de page et de session (horloge à pastille) ; la bulle flottante, qui couvrait les boutons des listes, ne reste que sur les écrans sans en-tête.
- Téléphone, session ouverte : « Mode terminal » rejoint la rangée d'envoi, en icône ; sa rangée au-dessus de la saisie disparaît.
- Téléphone, clavier ouvert dans une session fermée : le bandeau de cache expiré et la liste du mode de permission se replient le temps de la frappe ; la conversation garde 266 px au lieu de 112 sur un écran de 956 px.
- L'écran « Nouvelle version disponible » peut être remis à plus tard : le bouton « Plus tard » le ferme jusqu'au prochain rechargement de la page.
- Les scripts et feuilles de style de l'interface sont servis compressés (gzip) aux navigateurs qui l'acceptent : environ 600 ko transférés au lieu de 1 750 ko à la première ouverture d'une session. Les variantes sont produites au build (`npm run build`) et embarquées dans le binaire, qui grossit d'environ 4 Mo.
- Configuration › Interface : sur grand écran, raccourcis et apparence s'affichent côte à côte et les palettes occupent la largeur ; à 1920 px la page ne défile plus.
- Couleurs d'état (attente, réussite, information, favori, surlignage de recherche) : elles utilisent les couleurs d'état du thème au lieu de teintes fixes ; « cache froid » gagne en contraste en thème clair.

### Corrigé
- iPhone en paysage, clavier ouvert dans une session : l'en-tête et la conversation se replient et le bouton Envoyer reste visible ; il sortait de l'écran (148 px visibles).
- iPhone en paysage : la vue session, le tiroir de navigation et le bouton Fermer s'écartent de la Dynamic Island et des coins arrondis ; ils passaient dessous.
- iPhone en paysage : l'écran n'est plus pris pour un clavier ouvert. La barre d'état de bureau ne s'affiche plus sous la vue session et l'indicateur d'accueil garde sa marge ; dossier, modèle, bandeau de cache et mode de permission restent repliés faute de hauteur.
- Écran tactile : les lignes des menus, des listes déroulantes et de la barre latérale passent de 28 ou 32 px à 44 px de haut ; « Supprimer » et « Fermer la session » ne se touchent plus par erreur.
- iPhone : un menu long s'arrête au-dessus de l'indicateur d'accueil et défile à l'intérieur ; sa dernière ligne passait dessous.
- Téléphone, en-tête de session : le dossier, le modèle et la branche occupent toute la largeur sous le titre ; la rangée était coupée à mi-écran.
- Téléphone, session fermée : le bouton « Écran brut » désactivé n'occupe plus une rangée au-dessus de la saisie.
- Question à cases : une réponse contenant une virgule ou un guillemet n'est plus signalée à tort comme différente de celle choisie.
- Ménage des dossiers de projets vides : un transcript écrit pendant le ménage n'est plus supprimé.
- Notification : un clic n'ouvre plus jamais une adresse hors de gld, même si l'adresse reçue est malformée.
- Notification : le clic ouvre la session dans une nouvelle fenêtre quand la fenêtre déjà ouverte ne peut pas y être amenée (après un rechargement forcé).
- Teams : la page défile dans sa propre zone ; la barre latérale et l'en-tête ne sortent plus de l'écran.
- En-tête de page : sur une fenêtre de 768 à 1 000 px de large, le titre n'est plus réduit à deux lettres ; le champ de recherche passe à la ligne.
- Conversation : le bouton « Outils » inactif reste lisible ; il était plus pâle qu'un bouton désactivé.
- Conversation : « Nouvelle session » n'apparaît plus deux fois quand le bandeau de cache expiré le propose déjà ; le bouton de l'en-tête s'efface tant que ce bandeau est affiché.
- Mobile : la bulle des notifications ne couvre plus « Joindre une image » à sa place par défaut, et les listes sous la zone de saisie coupent leur texte par « … ».
- Extensions : les plugins disponibles s'affichent par 100 par marketplace, la suite à la demande ; avec un catalogue de plusieurs milliers de plugins, la page se figeait plusieurs secondes et chaque frappe dans la recherche mettait près d'une seconde à s'afficher.
- Listes de sessions : pour les lecteurs d'écran, « Sélectionner », « Reprendre dans un terminal » et « Plus d'actions » nomment la session concernée.
- Souris : zone de clic portée à 24 px pour les en-têtes de Mémoire, les groupes d'outils d'une conversation et le lien de dossier des sessions récentes.

## [0.27.0] - 2026-12-26

### Ajouté
- Application installée : bouton « Installer l'application » dans la fenêtre des notifications (Chrome, Edge), marche à suivre sur iPhone et iPad ; raccourcis « Sessions en cours » et « Toutes les sessions » sur l'icône ; icône adaptée aux formes d'Android.
- Application installée : l'icône porte le nombre de sessions qui posent une question ou attendent un message.
- Sans réseau, l'interface s'ouvre quand même et affiche « Hors ligne ».
- Notifications push : icône de gld, boutons « Ouvrir » et « Ignorer » (hors iOS).
- Notifications push : quand le navigateur renouvelle l'abonnement, le nouveau reprend les réglages de l'ancien. API : champ `replaces` de `PUT /v1/push/subscriptions`.

### Modifié
- Notifications push : aucune notification quand l'application est visible à l'écran, sauf sur les appareils Apple. À l'ouverture de l'application, les notifications des sessions qui n'attendent plus sont retirées.

### Corrigé
- Question de Claude (AskUserQuestion) : la carte à onglets s'affiche aussi quand le texte de la question tient sur plusieurs lignes du terminal ; l'ancienne carte tirée de l'écran prenait sa place.
- Carte tirée de l'écran (demande d'autorisation, question sans hook) : la réponse libre repart dans le dialogue ; elle était refusée par « un dialogue attend une réponse dans le terminal ». Entrée n'est envoyée que si le texte est apparu dans le dialogue. API : champ `answer` de `POST /v1/sessions/{id}/messages`.
- Lecteur : à l'ouverture, le focus quitte la ligne cliquée même quand la zone de saisie n'est pas disponible (écran tactile, question en cours) ; le navigateur signalait un focus masqué par `aria-hidden`.

## [0.26.0] - 2026-12-24

### Ajouté
- Lecteur : bouton « Changements », la revue d'une session. Diff git de son dépôt (non commité, depuis le remote ou depuis un commit choisi), filtre « Touchés par cette session » coché par défaut (fichiers édités par la session ou ses sous-agents ; les modifications faites par Bash ne sont pas attribuées), commentaires par ligne gardés sur le serveur puis déposés en une revue dans le champ de message. Fermé aux invités ; sans le droit `exec`, le diff se lit sans commentaires. Pendant la lecture, gld n'exécute aucune commande de la configuration git du dépôt, ignore les sous-modules et ne lit qu'un dépôt autonome : `<dépôt>/.git`, ou un worktree lié dont le dépôt principal est lui-même autorisé. Un dossier de travail ou un dossier git déporté, des objets empruntés (`alternates`, lien symbolique) ou un dépôt du home ou de la configuration Claude sont refusés. API : `GET /v1/sessions/{id}/review` (droit `sessions_read`), `GET /v1/sessions/{id}/review/diff` (droit `fs_read`), `GET`/`PUT`/`DELETE /v1/sessions/{id}/review/comments` (droit `exec`).
- Lecteur : « Bifurquer d'ici » dans le menu d'un message crée une copie de la session arrêtée à ce message et l'ouvre, fermée, sous le titre de l'originale suivi de « (bifurcation) ». L'originale n'est pas modifiée et peut être ouverte. L'en-tête de la copie renvoie à la session d'origine. Refusé tant que le message attend le résultat d'un outil. API : `POST /v1/sessions/{id}/forks` (droit `exec`), et `forks` dans `GET /v1/state`.
- Poussée git : la fenêtre d'une poussée en cours porte un bouton « Interrompre », qui arrête git et ses hooks ; la poussée s'affiche alors « interrompue à votre demande ». API : `DELETE /v1/git/push-runs/{id}/process` (droit `exec`).
- Docker : `compose.yaml` lance gld, Claude Code et tmux sur Debian ou Alpine, avec vos sessions et projets montés ; des paquets et un script ajoutés dans `docker/deps/` sont installés au démarrage, en root ; le conteneur refuse de démarrer si un autre compte que root peut les modifier.
- Session dont le tour est fini mais qui garde un shell de fond actif : elle s'affiche « shell de fond » (icône de terminal, en bleu) dans la barre latérale, les listes, l'accueil et le lecteur (« au repos, shell de fond actif »), au lieu de « attend votre message ». Elle reste comptée en attente pour la file d'envoi et les notifications. `GET /v1/state` renvoie la liste `shell`, l'état d'une session le champ `shell`.
- Question de Claude (AskUserQuestion) : la carte reprend les questions telles que Claude Code les transmet à gld, une par onglet (coche sur les onglets répondus, « Suivant » puis « Valider »), et envoie toutes les réponses à la validation au lieu de piloter le dialogue touche par touche. Après l'envoi, gld compare la réponse enregistrée par Claude à celle choisie et signale tout écart. Avant chaque touche, gld vérifie que le dialogue affiché dans le terminal est bien cette question et dans l'état attendu (place du curseur, cases cochées, texte libre arrivé sur sa ligne) ; sinon l'envoi s'arrête. Un dialogue déjà modifié au terminal garde l'ancienne carte. Une question à cases peut être validée sans rien cocher. Les réponses saisies et l'onglet affiché sont gardés si la fenêtre est fermée ou la page rechargée.
- Réglages > Claude : les « Hooks de suivi des sessions » (ancien nom : hooks de suivi des sous-agents) posent aussi `PreToolUse` et `PostToolUse`, limités à `AskUserQuestion`. Le texte des questions et des réponses est écrit dans `gld-web-events.jsonl`. Sans ces hooks (interrupteur coupé, session ouverte avant leur installation, question d'un sous-agent), l'ancienne carte lue à l'écran reste utilisée.
- API : `GET /v1/sessions/{id}/question` et `POST /v1/sessions/{id}/answers` (droit `exec`, fermées aux invités).
- Debian 13 : paquet `gld-wrapper` joint à la release, qui télécharge `gld` et le met à jour au démarrage.

### Modifié
- Règles intégrées de gld : la règle sur les questions demande à Claude un en-tête court et distinct par question (le titre de son onglet), un libellé bref et une description en une ligne par option, plusieurs décisions dans un seul appel, et aucune option « Autre » (la carte a son champ libre).
- Dépendances de l’interface : dompurify 3.5.2, radix-ui 1.9.1, lucide-react 1.96.0, i18next 27.2.16, react-i18next 18.0.4, vite 8.4.5, @vitejs/plugin-react 6.4.0, diff 10.0.1, strip-ansi 8.0.0.
- Dépendances Go : coder/websocket 1.8.17 (correctifs de la fermeture des connexions temps réel), gofakeit 7.20.1.

### Corrigé
- Sécurité : afficher l'état git d'un dossier n'exécute plus les filtres définis par la configuration du dépôt ou de ses sous-modules. Un fichier git-lfs intact dont la date a changé peut apparaître « modifié », et les modifications à l'intérieur d'un sous-module ne sont plus comptées.
- Sécurité : lister les commits non poussés ne lance plus le programme de signature (`gpg.program`) désigné par la configuration du dépôt.
- Pièces jointes : un fichier envoyé à une session est gardé tant que la session existe, corbeille comprise, au lieu d'être effacé après 14 jours.
- Poussée git : deux demandes envoyées au même instant pour un dépôt n'en lancent plus qu'une ; l'autre reçoit « Une poussée de ce dépôt est déjà en cours ».
- Hooks de suivi des sessions : un `settings.json` qui est un lien symbolique (dépôt de dotfiles) n'est plus remplacé par un fichier ordinaire ; gld n'y pose pas ses hooks et le signale.
- Sécurité : « Maintenir au chaud », le rapport d'un push en échec et l'envoi d'un message ne peuvent plus répondre à un dialogue ouvert dans le terminal. Leur touche Entrée pouvait accepter une demande d'autorisation à votre place ; l'envoi est maintenant refusé, et le rapport de push attend dans la file de messages.
- Configuration › Exporter : « Dossiers temporaires orphelins » ne compte plus et n'efface plus ceux des sessions d'un autre dossier Claude (compte pro, perso…) ni ceux des sessions en corbeille.
- `projects/` remplacé par un lien symbolique : les pièces jointes, collages et instantanés de shell encore cités par une conversation ne sont plus pris pour des restes.
- Pièces jointes : quand l'index `owners.json` est illisible, la purge des 14 jours ne retire plus rien, au lieu d'effacer aussi les fichiers restaurés à la main.
- gld ouvert depuis plus de dix jours : titres automatiques, relevé d'usage et état MCP fonctionnent encore après le nettoyage de `/tmp` par le système.
- Session ouverte renommée deux fois de suite : le dernier titre demandé l'emporte toujours.
- Sécurité, image Docker Debian : la construction échoue si le fichier de clé du dépôt de Claude Code contient une autre clé que celle attendue.
- Session ouverte : une touche, un message et la réponse à une question envoyés en même temps à la même session ne se mélangent plus dans le terminal ; chacun attend la fin du précédent.
- Vue invité : la conversation reste collée à la fin quand la barre d’état change de hauteur.
- Dossier neuf : la question de confiance de Claude Code 2.1.357 (« Trust this folder? ») reçoit de nouveau la réponse donnée dans l’interface.
- Conversation : après « Aller à la fin », la vue suit de nouveau les nouveaux messages et le bouton disparaît.
- Longue conversation sur iPhone : les hauteurs des messages ne sont plus estimées, pour que « Aller à la fin » vise la vraie fin.
- Push d'un dépôt associé à la session (liste des dépôts) : en cas d'échec, le rapport est envoyé à la session qui a lancé le push, comme pour le dépôt principal.
- Suivi d'un push quand gld reste injoignable : les tentatives s'espacent, de 1,5 s jusqu'à une toutes les 30 s, au lieu d'une requête toutes les 1,5 s sans fin.
- Sécurité : le lien « mise à jour disponible » ne peut plus pointer que vers les releases du dépôt ; tout autre lien reçu de GitHub est remplacé par la page des releases.
- Sécurité : l'ajout d'une marketplace par URL https est refusé quand le nom d'hôte résout vers la machine, un réseau privé, le lien local ou une plage réservée (CGNAT, test, 6to4), ou ne se résout pas, et plus seulement quand l'adresse interne est écrite en clair.
- Mémoire : l'état de file d'attente gardé par transcript est plafonné à 4096 entrées, au lieu de croître tant que gld tourne.

## [0.25.2] - 2026-12-19

### Corrigé
- Question à choix unique sans en-tête : le message de Claude écrit juste avant (texte, tableau) s'affiche au-dessus de la carte de choix, au lieu de rester visible seulement dans le terminal.

## [0.25.1] - 2026-12-18

### Corrigé
- Question à cases à cocher avec l'en-tête « Ask · … » et le pied « enter to confirm » ou « space to toggle » : le bouton Valider s'affiche de nouveau, et les cases sont de vraies cases au lieu de texte « [ ] ».

## [0.25.0] - 2026-12-17

### Corrigé
- Sécurité : la chaîne Go passe à 1.26.12, qui corrige cinq vulnérabilités de la bibliothèque standard (net/http, httputil, mime/multipart) signalées par govulncheck.
- Question à cases à cocher : quand le curseur est dans la saisie libre, les autres options et « Chat about this » sortent du champ par les flèches au lieu d'y taper leur chiffre, et la question ne reste plus bloquée.
- Question à choix unique : après un clic sur « Type something else », le champ de réponse garde son bouton Envoyer au lieu de disparaître quand le terminal vide la ligne de l'option.
- Fenêtre de prompt sur mobile : le pied (modèle, effort, Annuler, Envoyer) ne déborde plus à droite de l'écran, et elle occupe tout l'écran au lieu d'une feuille partielle.
- Messages affichés « en attente » (pointillés) alors que Claude les avait déjà pris : une notification de tâche sans fin de file masquée en tête de file absorbait la prise du vrai message, qui restait affiché indéfiniment.
- Écrire dans une session tiède (fermée) ne donne plus d'erreur réseau : la session est d'abord rouverte et jointe dans tmux, puis le message y est envoyé comme dans une session ouverte, au lieu d'un `claude -p` en flux rouvert après coup.
- Interface : le bouton « Arrêter » et le flux de réponse d'une session fermée disparaissent, puisque le message passe désormais par la session rouverte dans tmux.

### Supprimé
- API : `POST` et `DELETE /v1/sessions/{id}/chat` (tour `claude -p` en flux) disparaissent, avec la coupure du tour à la révocation d'une session. Écrire dans une session fermée la rouvre dans tmux et passe par `POST /v1/sessions/{id}/messages`.
- Coût cumulé des tours joués depuis le navigateur : l'affichage dans la saisie et dans la fenêtre « Voir le coût », ainsi que le champ `cost` de `GET /v1/sessions/{id}/slash/{name}` et son paramètre `report=0`, disparaissent. Le fichier `session-costs.json` n'est plus lu ; il peut être supprimé.

## [0.24.2] - 2026-12-09

### Corrigé
- Sécurité : la chaîne Go passe à 1.26.12, qui corrige cinq vulnérabilités de la bibliothèque standard (net/http, httputil, mime/multipart) signalées par govulncheck.
- Messages en attente : un message d'agent absorbé en cours de tour (Claude Code 2.1.339) ne laisse plus une entrée fantôme en file ; le message de l'utilisateur livré juste après disparaît de la bande pointillée au lieu d'y rester.

## [0.24.1] - 2026-12-08

### Corrigé
- Sécurité : la chaîne Go passe à 1.26.12, qui corrige cinq vulnérabilités de la bibliothèque standard (net/http, httputil, mime/multipart) signalées par govulncheck.
- Carte de question : le texte de la question n'est plus remplacé par une ligne sans rapport (ligne plus ancienne de l'écran) quand la question ne finit pas par « ? » ou « : », ni tronqué quand une ligne contient une flèche ou une coche.
- Carte de question à onglets : l'en-tête sans flèches ni cases (« Ask  Q1 ✔  Q2  Submit »), affiché par les versions récentes de Claude Code, est reconnu ; les onglets et les boutons de navigation reviennent.

## [0.24.0] - 2026-12-07

### Ajouté
- `/cost`, `/usage` et `/context` ouvrent une fenêtre avec la sortie de la commande (chargée sans bloquer l'interface) ; `/cost` y ajoute le coût cumulé de la session, `/context` décrit le contexte de la session. Deux boutons (coût, contexte) ouvrent les mêmes fenêtres depuis la barre de la conversation.

### Supprimé
- Commande `gld matin` et son alias `gld-matin` : la réouverture des sessions en onglets de terminal passe par l'interface web (« Rouvrir dans un terminal », « Reprendre les récentes », « Tout rouvrir »).

### Corrigé
- Sécurité : la chaîne Go passe à 1.26.12, qui corrige cinq vulnérabilités de la bibliothèque standard (net/http, httputil, mime/multipart) signalées par govulncheck.
- Onglet resté en arrière-plan : la conversation est relue dès le retour sur l'onglet, au lieu de rester sur « Claude travaille » jusqu'au prochain rafraîchissement.
- Le coût affiché sous le champ de saisie est celui de toute la session (cumul des tours joués depuis gld, conservé au rechargement), et non plus celui du dernier tour.

## [0.23.0] - 2026-12-07

### Ajouté
- Remerciements : adresse Bitcoin dans le menu de soutien (QR code, copie, lien portefeuille).

### Modifié
- Remerciements : liste des dépendances mise à jour (webpush-go, cn, strip-ansi ajoutés ; zxcvbn-ts retiré, plus utilisé).

## [0.22.0] - 2026-12-07

### Ajouté
- 1000 nouvelles phrases de réflexion en français et en anglais (développement, infrastructure, vie de bureau, métaphores), soit 2624 par langue.

### Modifié
- Nouvelle session : le champ « Agent » (non fonctionnel) est retiré.

### Corrigé
- Sécurité : la chaîne Go passe à 1.26.12, qui corrige cinq vulnérabilités de la bibliothèque standard (net/http, httputil, mime/multipart) signalées par govulncheck.
- Nouvelle session sur mobile : le sélecteur de dossier (et les autres listes) utilise la liste native du système, la liste personnalisée ne permettait pas de choisir.
- Question à choix multiples : le bouton « Valider » reste affiché quand l'en-tête de la question a défilé hors de l'écran du terminal (« ↑ N more lines »).

## [0.21.0] - 2026-12-05

### Ajouté
- Réglages > Claude : deux champs guidés pour les options de lancement en terminal, « Claude in Chrome » (`--chrome` / `--no-chrome`) et « Dossier de plugin » (`--plugin-dir`). Ils lisent et écrivent le champ d'options existant, sans le remplacer.
- Nouvelle session : la fenêtre de saisie propose un agent optionnel (`--agent`), propre à cette session, à côté du choix du modèle.
- Images de la conversation : la vue agrandie propose « Copier l'image » (presse-papiers) et « Ouvrir dans un onglet ».

### Modifié
- Sessions lancées par gld : les sous-agents tournent dans la session (`--teammate-mode=in-process`) au lieu d'ouvrir un volet tmux chacun, pour tous les comptes, quel que soit leur `settings.json`. La page Équipes garde les volets tmux, et l'option est omise si la version de `claude` ne la connaît pas.

### Corrigé
- Sécurité : la chaîne Go passe à 1.26.12, qui corrige cinq vulnérabilités de la bibliothèque standard (net/http, httputil, mime/multipart) signalées par govulncheck.
- Retour du terminal au mode visuel : si le terminal de la session est resté remonté et affiche « Waiting for your answer (ctrl+End) », gld envoie Ctrl+Fin pour le ramener en bas, afin qu'une question en attente ne reste plus cachée.
- Sessions lancées sans terminal attaché : le panneau tmux passe à 100 lignes (48 avant) et retrouve cette taille à la fermeture du terminal web, au lieu de garder celle d'un téléphone. Une question à choix multiples ne perd plus son en-tête, donc la carte garde son bouton « Valider ».

## [0.20.0] - 2026-12-04

### Sécurité
- Éditeur de code : DOMPurify passe en 3.5.1, ce qui corrige deux contournements de `SAFE_FOR_TEMPLATES` (GHSA-qm7q-q8h9-jg8q, GHSA-hrxw-jjj6-2g2j).

### Modifié
- « Insérer un snippet » (compositeur, éditeurs de mémoire et de skill) insère la commande `/nom` suivie d'un espace, comme on l'appelle dans Claude Code, au lieu du texte du snippet.
- Interface : les pages occupent toute la largeur de l'écran au lieu d'être plafonnées à 1920 px ; les chevrons de dépliage des arbres de dossiers et de projets ont une zone de clic de 24×28 px à la souris.
- Mobile : les notifications deviennent une bulle flottante avec compteur de non lues, déplaçable et aimantée au bord de l'écran (position mémorisée) ; un toucher ouvre l'historique. La barre d'état du bas disparaît sur mobile : l'application, les fenêtres de session et les feuilles descendent jusqu'au bord de l'écran, le contenu restant au-dessus de l'indicateur d'accueil iPhone ; le bouton des notifications push passe dans l'historique et la version reste sur l'accueil. La carte de question garde ses onglets sur une ligne, le compositeur ne déborde plus sous la barre d'état et les boutons de l'en-tête ne chevauchent plus le bouton de fermeture.

## [0.19.0] - 2026-12-03

### Ajouté
- Échec d'une poussée : le rapport (remote, code de retour, sortie de git et du hook) est écrit automatiquement dans la session qui l'a lancée, ouverte, fermée ou déjà à la corbeille (restaurée puis reprise). Le bouton « Envoyer à Claude » du toast reste disponible pour une autre session.
- Pièces jointes sans session : gld retrouve en tâche de fond la session qui les cite, les efface avec elle, met les autres à la corbeille (30 jours) et les liste dans un écran dédié (Configuration, onglet Export) avec restauration et vidage.

### Modifié
- Rapport d'échec de poussée : la sortie de git et du hook est jointe à la session sous forme de fichier texte (référencé par « @ ») au lieu d'un bloc dans le message.
- La corbeille des sessions se trouve dans l'en-tête de chaque dossier (et de chaque projet) et ne liste que les sessions supprimées de ce dossier ; l'entrée globale de la barre latérale disparaît.

### Corrigé
- Sécurité : la chaîne Go passe à 1.26.12, qui corrige cinq vulnérabilités de la bibliothèque standard (net/http, httputil, mime/multipart) signalées par govulncheck.
- Rapport d'échec de poussée : le fichier joint contient le journal complet (hooks compris, jusqu'à 1 Mio) au lieu des 16 derniers Kio, et n'est plus coupé après 256 Kio.
- Réponse d'un agent qui restait collée en bas de la conversation après un arrêt ou une coupure de connexion : elle disparaît dès que le transcript la contient.
- Pièces jointes envoyées depuis le champ de message d'une session : elles sont rattachées à cette session et effacées avec elle, au lieu de rester sur disque jusqu'à la purge de 14 jours.
- Session tmux remontée dans l'historique (mode copie) : gld la ramène en bas avant de lire l'écran ou d'envoyer des touches, donc une question en attente est détectée et la réponse arrive dans la session.

## [0.18.1] - 2026-11-26

### Corrigé
- Sécurité : la chaîne Go passe à 1.26.12, qui corrige cinq vulnérabilités de la bibliothèque standard (net/http, httputil, mime/multipart) signalées par govulncheck.
- Arrêt de gld : le dossier de travail temporaire des appels à Claude n'est plus lu pendant qu'il est créé (course de données détectée par `-race`).

## [0.18.0] - 2026-11-26

### Ajouté
- Configuration › Exporter : un bloc « Dossiers temporaires orphelins » compte les scratchpads et sorties de tâches de sessions dont le transcript n'existe plus, puis les efface après confirmation. Sans effet sous `GLD_RUN_AS`.
- Une barre d'état fixe en bas de page remplace les notifications flottantes : chaque notification et chaque tâche de fond en cours y devient une pastille, les pastilles s'additionnent, un clic ouvre le détail dans une modale, et l'historique des notifications reste consultable (icône cloche). La version courante et le lien « Mettre à jour » s'y affichent, à la place du pied du menu latéral, avec la cloche des notifications push ; l'historique des notifications prend l'icône d'horloge.
- L'avertissement « sessions bientôt effacées par Claude Code » devient une alerte de la barre d'état, avec la liste des sessions dans le détail ; fermée, elle ne revient que si la liste des sessions menacées change.
- Un dossier glissé depuis la barre latérale sur le bloc des dossiers d'un projet l'y ajoute, comme le bouton « Ajouter un dossier ».
- Une page de présentation en français et en anglais (captures, comparatif, installation) est publiée sur GitHub Pages à chaque modification du site.

### Corrigé
- Sécurité : la chaîne Go passe à 1.26.12, qui corrige cinq vulnérabilités de la bibliothèque standard (net/http, httputil, mime/multipart) signalées par govulncheck.
- Supprimer une session efface aussi son dossier temporaire (scratchpad et sorties de tâches de fond, `<tmp>/claude-<uid>/…` ou `%TEMP%\claude\…` sous Windows), qui s'accumulait jusqu'à plusieurs dizaines de Gio.
- Les pushs en cours s'affichent dans la barre d'état (un clic rouvre leur terminal) au lieu de pastilles flottantes empilées au-dessus.
- Un remote dont la poussée est désactivée (`no_push`, amont d'un subtree) n'alimente plus l'indicateur de synchronisation de la branche : plus de faux « ↑20 ↓1058 » ni de bouton Pousser affiché à tort.
- Un push en échec propose le bouton « Envoyer à Claude » dans son terminal, en plus de la notification.
- Sur mobile, les bandeaux « Compacter » et « Cache expiré » au-dessus de la saisie tiennent sur deux lignes au lieu de quatre ; le texte complet reste en infobulle.
- Le fond sombre des fenêtres (conversation, boîtes de dialogue) ne recouvre plus la barre d'état : elle reste visible et sans voile en bas de l'écran.
- La liste des dépôts d'une session (bouton « N à pousser ») affiche de nouveau le nom de chaque dépôt : chaque ligne passe à la ligne au lieu de dépasser du menu.
- Tout dossier ajouté à un projet (menu, glisser-déposer, bouton « Ajouter un dossier ») s'ajoute aux dossiers supplémentaires de chaque dossier du projet, et reçoit les leurs en retour. Avant, seul le dossier ajouté était autorisé chez les autres. Au démarrage, gld complète aussi les projets existants.
- Les listes déroulantes ne remontent plus en haut quand la liste des dossiers se rafraîchit pendant qu'on fait défiler (Nouvelle session › Dossier).
- Vue invité : le rafraîchissement ne remet plus le défilement en place ; les messages gardent une clé stable quand la fenêtre d'historique s'élargit.
- Le cookie de sélection du dossier (`home`) porte désormais l'attribut `Secure` en HTTPS, comme les autres cookies.
- Équipes d'agents : le `leadSessionId` d'un `config.json` n'est retenu que s'il correspond au nom de l'équipe, pour qu'un fichier forgé ne désigne pas le panneau d'une autre session.
- Sous `GLD_RUN_AS` (expérimental), les documents cités par une conversation ne sont listés et servis que s'ils appartiennent au compte cible : un transcript forgé ne fait plus lire un fichier de root.
- Au changement de compte dans un même navigateur, les partages, les poussées git et les réglages d'affichage qui nomment des dossiers (projets repliés, notes) du compte précédent sont effacés.
- Le bouton « Actualiser » du compte ne reste plus bloqué quand une requête échoue.

## [0.17.0] - 2026-11-23

### Ajouté
- Un bouton « Nouvelle session » ouvre la saisie d'un prompt en tête du menu latéral, avec le choix du dossier.
- Configuration › Santé : un bouton « Retirer » supprime un dossier supplémentaire introuvable de `permissions.additionalDirectories` (aperçu et sauvegarde habituels).
- Le dialogue « Pousser » propose les 30 tags locaux les plus récents (`GET /v1/git/tags`) : ceux qui sont cochés partent vers chaque remote choisi, après la branche (`tags` dans `POST /v1/git/push-runs`) ; une case « Forcer » écrase un tag déjà présent sur le remote (`forceTags`), jamais la branche.
- Un texte collé de plus de 1000 lignes ou 32000 caractères est joint comme fichier `paste.txt` au lieu d'être tronqué dans la zone de saisie.
- Un invité en écriture ne peut plus lancer le mode bash : un message commençant par `!` est refusé (403).

### Modifié
- Le dialogue « Pousser » ne coche par défaut que le remote suivi par la branche (`tracked` dans `GET /v1/git/unpushed`) ; les autres restent listés mais décochés. Sans amont (première poussée), tous les remotes en retard restent cochés.
- La liste des dépôts d'une session aligne le nom (en entier) et l'état de chaque dépôt en colonnes, sans répéter « propre ».

### Corrigé
- Sécurité : la chaîne Go passe à 1.26.12, qui corrige cinq vulnérabilités de la bibliothèque standard (net/http, httputil, mime/multipart) signalées par govulncheck.
- Un remote dont la poussée est désactivée (`git remote set-url --push <remote> no_push`, typique de l'amont d'un subtree) n'est plus proposé dans le dialogue « Pousser » ni accepté par l'API.
- Le suivi d'une poussée retente jusqu'à 10 fois sur un 404 passager au lieu d'abandonner : le rapport joint n'est plus coupé en plein milieu alors que la poussée réussit.
- Une session ouverte dans tmux depuis gld démarre dans le dossier de son projet : un nouvel onglet tmux ouvert à la main s'y place, au lieu du dossier de gld.
- Une session dont un coéquipier d'agent-teams travaille encore reste « occupée » (au lieu de passer « attend votre message » quand l'écran semble au repos), et la file d'attente n'y envoie plus de message.

## [0.16.0] - 2026-11-19

### Ajouté
- Envoyer à Claude l'échec d'une poussée joint désormais la sortie complète (hook compris) en fichier `.txt`, au lieu des 120 dernières lignes dans le message ; la consigne demande de corriger, commiter, puis repousser la même branche vers le même remote.
- Dans la conversation, un fichier joint qui n'est pas une image (`@~/.claude/gld-web-images/….md`) s'affiche en pastille « Pièce jointe (MD) » au lieu du chemin brut ; pour un `.md` ou `.txt` dont le contenu est vraiment du texte UTF-8 (1 Mio max), la pastille ouvre le fichier dans une modale (`GET /v1/sessions/{id}/conversation/uploads/{up}/text`).
- L'écran de connexion de Claude (`/login`, « Paste code here ») s'affiche en carte : lien OAuth à ouvrir ou copier, champ pour coller le code, bouton Échap. Le lien, replié sur plusieurs lignes par le terminal, est reconstitué.
- Le bouton « Pousser » ouvre un dialogue qui liste, par remote, les commits qu'il n'a pas encore (`GET /v1/git/unpushed`), et pousse la branche vers tous les remotes cochés, l'un après l'autre ; un échec n'arrête pas les suivants.
- Chaque poussée tourne dans sa propre session tmux (`gld _push`, `GET/POST/DELETE /v1/git/push-runs`) avec un vrai terminal pour git et ses hooks : un redémarrage de gld ou un rechargement de la page ne l'interrompt pas, son état et sa sortie sont relus sur disque, et une session tmux disparue avant la fin est signalée « interrompue ». Requiert tmux.
- `GLD_PPROF_ADDR=127.0.0.1:6060` ouvre le profilage Go (`/debug/pprof/`) sur une adresse de boucle locale, hors du serveur public ; sans la variable, rien n'est ouvert.
- Réglages > Claude : un interrupteur « Hooks de suivi des sous-agents » installe au démarrage les hooks `gld-web _event` dans le `settings.json` de Claude, et les retire quand on le coupe, sans toucher aux hooks de l'utilisateur.
- Une session titrée automatiquement est re-titrée par `/rename` tous les 5 messages. Un titre posé à la main, depuis gld ou avec `/rename` dans Claude, la retire du suivi : il n'est plus jamais remplacé.

### Modifié
- Renommer une session ouverte depuis gld n'exige plus de la fermer : `/rename <titre>` lui est envoyé dès qu'elle est au repos.

### Corrigé
- Sécurité : la chaîne Go passe à 1.26.12, qui corrige cinq vulnérabilités de la bibliothèque standard (net/http, httputil, mime/multipart) signalées par govulncheck.
- Dans l'écran brut du terminal, un Ctrl+clic ou Cmd+clic n'est plus transmis à Claude : il ouvrait le lien ou le fichier cliqué sur l'hôte, hors de la page.  Le serveur retire aussi les rapports souris avec Ctrl envoyés par un autre client.
- Sur mobile, le menu burger contient une entrée « Soutenir Glaude-Code » (cœur) qui ouvre la fenêtre des crédits, jusque-là visible seulement sur grand écran.
- La corbeille des sessions revient dans la barre latérale (elle n'était plus que sur la page « Toutes les sessions ») ; la confirmation de mise à la corbeille n'affiche plus les rappels « sessions ouvertes fermées » et « restaurables 30 jours ».
- Sur écran tactile, tous les boutons et sélecteurs font au moins 44 px de haut (standard mobile), contre 24 à 36 px auparavant.
- Sur mobile, la zone de saisie d'une session suit la disposition de Claude sur iPhone : le champ, puis une rangée avec un bouton rond « Joindre », une pastille du modèle courant qui déplie Mode, Modèle, Effort et Commandes, et un envoi arrondi.
- Sur écran tactile, les champs de recherche (barre latérale et vues de sessions) passent à 44 px de haut avec des boutons « Contenu » et effacer plus grands, et le repère clavier « / » disparaît.
- Sur mobile, un appui long dans la conversation lance la sélection native du texte (poignées et copie du système) ; le menu contextuel (copier la sélection, le bloc, le lien, le message, revenir en arrière) s'ouvre au double tap.
- Sur mobile, le bouton « Aller au début » se réduit à une icône discrète dans le coin et ne recouvre plus le texte de la conversation.
- Un fichier joint `.md` ou `.txt` envoyé pendant le tour en cours s'affiche en pastille cliquable, et non plus en chemin brut `@~/…`.
- Éditeur : le focus d'un onglet ne reste plus sur l'ancien onglet après une flèche, Début ou Fin quand l'affichage se met à jour entre-temps (test `IdeView` instable).
- Ouvrir une session depuis gld ne bascule plus sur l'agent view de Claude Code : les onglets lancent `claude` avec `CLAUDE_CODE_DISABLE_AGENT_VIEW=1`.
- La barre latérale, les snippets, les commandes slash et la configuration ne se figent plus : les milliers de dossiers `-tmp-…` laissés sous `projects/` par des outils éphémères coûtaient un parcours du disque chacun. gld retire désormais ceux qui n'ont aucun fichier, toutes les 6 h, et garde plus longtemps en mémoire les noms introuvables.
- Une session qui attend la fin d'un sous-agent garde le ventilateur au lieu de la tasse de café. Les hooks de suivi rendent le signal fiable ; sans eux, gld lit les fichiers du sous-agent.
- Une session « en attente » ne garde plus le ventilateur qui tourne dans la barre latérale quand claude la déclare occupée alors que son écran est au repos.
- La fenêtre de nouvelle session se ferme au lancement sans attendre le rechargement de la liste ; une session mise à la corbeille disparaît de la liste immédiatement.

## [0.15.1] - 2026-11-16

### Modifié
- Dépendances Go (x/crypto, x/sys, x/text, sqlite…) et npm (vite, prettier, lucide-react, typescript-eslint) mises à jour vers leurs dernières versions mineures et correctifs.

## [0.15.0] - 2026-11-16

### Modifié
- Bouton « Pousser » : plusieurs pushes tournent en parallèle (autres remotes ou autres projets) au lieu d'un seul à la fois ; chacun a sa pastille, son toast et son terminal. Seul un second push du même dépôt attend la fin du premier.
- Texte collé dans un message : affiché en clair sous 80 lignes, replié à partir de 80.
- Question à choix : le message de Claude qui la précède (tableaux compris) s'affiche comme un message normal à la fin de la conversation (défilement et relecture habituels), et la carte ne contient plus que la question et les boutons de choix.

### Corrigé
- Sécurité : la chaîne Go passe à 1.26.12, qui corrige cinq vulnérabilités de la bibliothèque standard (net/http, httputil, mime/multipart) signalées par govulncheck.
- Ouverture de la page juste après le démarrage de gld : les sessions sont préchargées et les relectures simultanées des transcripts sont partagées, au lieu d'attendre plusieurs secondes.
- Toast d'un push git en échec : une croix permet de le fermer.
- Pages Accueil et Extensions : l'état des serveurs MCP est gardé une minute, préchargé au démarrage et rendu aussitôt (rafraîchi en arrière-plan quand il est périmé), au lieu de relancer `claude mcp list` (5 s et plus, tous les serveurs démarrés) à chaque ouverture.
- Questions de Claude : les tableaux dessinés en caractères de cadre (┌─┬┐) dans le contexte s'affichent en vrais tableaux dont les cellules se replient, au lieu d'un bloc ASCII à défilement horizontal.
- Fenêtre de poussée git : le terminal s'adapte à la hauteur de la fenêtre, la dernière ligne de la sortie n'est plus coupée.
- Session dont claude reste « occupé » alors que l'écran est au repos : le compteur « en cours » disparaît (prompt suivi d'une espace insécable, et longue liste de coéquipiers sous le prompt).
- Recherche de la barre latérale : liste à plat qui trouve aussi les dossiers situés dans les projets.
- Session dont le tour est fini mais qui garde un shell de fond actif (statut `shell` de claude) : elle passe en attente au lieu de tourner indéfiniment « en cours ».

## [0.14.0] - 2026-11-12

### Ajouté
- Lecteur de session : un bouton « Documents » ouvre la liste des fichiers (Markdown, HTML, PDF, images) que Claude a écrits ou cités dans la session, à afficher ou à télécharger.

### Modifié
- Images de la conversation (images collées, images écrites par Claude) : un clic les ouvre en grand dans une modale au lieu d'un nouvel onglet.
- Bouton « Pousser » : la sortie de git (hook local pre-push compris) s'affiche en direct dans un terminal en lecture seule, suivie du code de retour de git ; un hook qui refuse montre son message et le code au lieu d'une simple notification. Le push peut être réduit : il continue en arrière-plan sous forme de toast (dernières lignes, résultat), qu'on rouvre en terminal ; un hook long (jusqu'à 15 minutes) n'est plus interrompu ; en cas d'échec, « Envoyer à Claude » transmet le code de retour et la sortie à une session du même dossier ou à une nouvelle session.
- Notifications de tâche : carte teintée selon le statut (vert et coche si terminée, rouge et alerte si échouée, ambre pour les autres cas).
- Bouton des outils : libellé fixe « Outils », en couleur primaire quand ils sont affichés et grisé quand ils sont masqués, au lieu de changer de texte.
- Choix du modèle : en plus des familles (Opus, Sonnet, Haiku), des versions précises sont proposées (Opus 4, 4.1, 4.5, Sonnet 4, 4.5, Haiku 4.5) pour les prompts, le modèle de session et les agents.
- Réponses aux questions de Claude : affichées dans une carte dédiée (question, réponse choisie) au lieu d'une ligne grise « ↳ • … → … ».

### Corrigé
- Sécurité : la chaîne Go passe à 1.26.12, qui corrige cinq vulnérabilités de la bibliothèque standard (net/http, httputil, mime/multipart) signalées par govulncheck.
- Notifications de tâche et messages de service (équipiers, autres sessions) : alignés à gauche, comme ce que Claude produit, au lieu de la droite réservée à ce que tu tapes ; vaut aussi pour la file d'attente.
- Questions de Claude à onglets et choix multiples : la carte de réponse s'affiche aussi sur les onglets intermédiaires (ligne « Next »), sans devoir passer par le terminal.
- Ajout d'un dossier à un projet : les dossiers déjà connus reçoivent l'autorisation sans l'erreur « projet invalide ».
- Ajout d'un dossier sans session : il est enregistré et apparaît dans la liste (« Sessions locales » ou son projet).
- iPhone en paysage : l'interface passe en mise en page mobile (tiroir, en-tête compact, clavier) au lieu de la disposition bureau, trop haute pour 390 px.

## [0.13.0] - 2026-11-10

### Ajouté
- Recherche de la barre latérale : les résultats de contenu sont regroupés par projet et une section « Sessions locales » liste toutes les sessions locales.
- Recherche de la barre latérale : une entrée « Effacer la recherche » s'affiche après les éléments restants tant qu'une recherche est active.
- Lecteur de session : les réponses aux questions de Claude (AskUserQuestion) s'affichent en lignes question et réponse.
- Dépôt : guide de contribution, politique de sécurité, modèles de PR et d'issues, CODEOWNERS et Dependabot.

### Corrigé
- Sécurité : la chaîne Go passe à 1.26.12, qui corrige cinq vulnérabilités de la bibliothèque standard (net/http, httputil, mime/multipart) signalées par govulncheck.
- Lecteur de session : les réponses aux questions de Claude restent visibles avec le nouveau libellé de résultat de Claude Code.
- Tâches de fond : la sortie des tâches est lue sous `CLAUDE_CODE_TMPDIR` au lieu du dossier temporaire par défaut.

### Modifié
- Dépendances : actions GitHub (checkout 7, upload-artifact 7, attest-build-provenance 4), jsdom 31 et `@types/node` 26 pour l'interface.

## [0.12.0] - 2026-11-08

### Ajouté
- Configuration > Réglages : une vingtaine de réglages en plus (réflexion permanente, mode rapide, mémoire automatique, instructions git, `.gitignore`, dossier des plans, shell par défaut, canal de mises à jour, résumés de réflexion, durée des tours, astuces, barre de progression, animations réduites, défilement automatique, mode d'affichage, connexion IDE, outil de diff, délai des questions) et le choix du style de sortie, parmi les styles intégrés, les vôtres et ceux des projets.
- README : captures d'écran du bureau et du mobile, réalisées sur une instance de démonstration jetable.
- Tests : couverture des fuites vers un invité par les commandes d'outils développées et par le relais du dossier personnel enfant.

### Corrigé
- Sécurité : la chaîne Go passe à 1.26.12, qui corrige cinq vulnérabilités de la bibliothèque standard (net/http, httputil, mime/multipart) signalées par govulncheck.
- Lecteur de session : les réponses aux questions de Claude (AskUserQuestion) restent visibles quand les outils sont masqués.
- Saisie d'une question : la réponse libre se referme quand une autre option est choisie ou que la question change.
- Écran « Nouvelle version disponible » : le bouton Recharger est cliquable même au-dessus d'une fenêtre modale.
- PWA sur iPhone : la navigation remplace les entrées d'historique au lieu d'en ajouter, le balayage arrière ne ramène plus à une page précédente.
- Mémoire : le renommage d'une règle n'est plus prérempli avec le préfixe d'affichage `rules/`.

## [0.11.0] - 2026-11-06

### Ajouté
- Configuration > Réglages > Attribution : une valeur vide peut être enregistrée explicitement (aucune ligne ajoutée), distincte du réglage par défaut.
- Configuration > Réglages : un groupe « Attribution » pour choisir le texte ajouté par Claude aux commits et aux pull requests (vide : aucune ligne ajoutée).
- Configuration > Projets : les règles d'un dossier sont regroupées par fichier (global en lecture seule, partagé, perso) et chaque règle indique les hooks et skills du projet qui touchent le même outil ; les dossiers supplémentaires du global s'affichent aussi.
- Configuration > Projets : ajouter une règle de permission directement dans un dossier (type de règle, fichier partagé ou perso) et voir les plugins installés pour ce dossier.
- Notifications push : le bouton 🔔 en bas de la barre latérale envoie à l'appareil une notification, application fermée (iPhone compris en HTTPS), quand une session pose une question ou attend votre message, réglable par type ; en mode multi-utilisateur, seules les sessions que l'abonné a le droit de lire sont notifiées.

- Écran « Nouvelle version disponible » : quand gld a été mis à jour pendant que la page restait ouverte (PWA comprise), un écran propose de recharger.
- HTTPS : avec `--public-url https://<nom>` (ni IP, ni `localhost`), les réponses HTTPS à ce nom portent `Strict-Transport-Security` (un an, sans sous-domaines).
- Barre latérale : un clic milieu sur une session ouverte la ferme, sans ouvrir de menu.
- Listes de sessions : chaque ligne est un vrai lien ; Ctrl+clic ou clic milieu ouvre la session dans un nouvel onglet, et le lien se copie.

### Corrigé
- Sécurité : la chaîne Go passe à 1.26.12, qui corrige cinq vulnérabilités de la bibliothèque standard (net/http, httputil, mime/multipart) signalées par govulncheck.
- Barre de navigation : recliquer sur la vue déjà active efface la recherche au lieu de la reporter.
- Accueil : les cartes ne débordent plus sur téléphone et le titre des sessions reste visible sur tablette ; elles passent sur deux colonnes seulement quand la place réelle le permet. Le sous-titre « 0 session » laisse la place au nombre de sessions ouvertes et au cache chaud.
- Workspaces sauvegardés et Teams : plus de texte écrasé ni de carte coupée sur petit écran ; « Fermer toutes les sessions » est marqué comme action destructive. Teams n'affiche plus « 0 session » sous son titre.
- Configuration et Skills, Extensions et Plugins : les barres d'onglets défilent sur petit écran au lieu d'être coupées ; les derniers onglets étaient hors d'atteinte.
- Liste des sessions : les titres restent alignés, le bouton des sous-sessions passe en fin de ligne.
- Lecteur de session sur téléphone : le bouton Envoyer ne sort plus de l'écran pendant que Claude travaille ; Interrompre et Arrière-plan passent en icônes et le bouton affiche « Envoyer ».
- iPhone : la barre de sélection des sessions et la barre d'état de l'espace de travail ne passent plus sous l'indicateur d'accueil.
- Téléphone : listes de sessions et lecteur allégés. Le bouton « Reprendre dans un terminal » de chaque ligne et de chaque projet et le nombre de tokens ne s'affichent plus sur écran tactile étroit (Reprendre reste dans le menu « … », les tokens dans Infos) ; « Écran brut » est masqué et « Attendre le repos » passe dans le menu ▾ d'Envoyer.
- Lecteur de session sur téléphone : chemin, modèle, état git, Pousser et fichiers modifiés tiennent sur une seule ligne qui défile, au lieu de trois ou quatre lignes.
- Écran tactile : les boutons icône passent à 40 px, les petits boutons et les petites listes déroulantes à 36 px de haut, le bouton des sous-sessions s'agrandit aussi ; le rendu à la souris ne change pas.
- Espace de travail sur téléphone : un seul volet à la fois, l'arbre puis l'éditeur dès qu'un fichier est ouvert ; le bouton « Fichiers » ramène à l'arbre.
- Mémoire : les budgets de tokens suivent le format de la langue (« 11,4 k ») ; le sous-titre de Snippets abrège le dossier personnel en `~` ; « au cache chauds » devient « au cache chaud ».
- Accessibilité : contour de focus clavier plein de 2 px, titre de page en `h1`, nom du bouton de compte incluant le pourcentage affiché, titres des cartes de l'Accueil séparés de leurs boutons.
- Page de connexion et de jumelage : elle reprend l'accent cyan de l'application au lieu du vert.
- Teams : les compteurs s'accordent (« 1 agent », « 2 teams · 1 coéquipier ») au lieu de « 1 agents » et « team(s) ».
- Écran tactile : les lignes de l'arbre des projets, les dossiers des sessions ouvertes et les titres de section du tiroir font 44 px de haut. Sur petit écran, les toasts ne dépassent plus du bord droit, l'en-tête des sauvegardes de Workspaces passe à la ligne au lieu de se réduire à « Sauv… », et la liste des agents de Teams tronque la description au lieu de déborder.
- Connexion par jeton généré (hors localhost, sans `GLD_WEB_TOKEN`) : le jeton est conservé dans le dossier d'authentification, donc la PWA et les appareils jumelés ne demandent plus de se reconnecter après chaque mise à jour.
- PWA iPhone : l'écran du jeton ne réapparaît plus au lancement alors que l'appareil est jumelé ; les cookies d'appareil et de jeton passent de `SameSite=Strict` à `Lax`, car WebKit n'envoie pas un cookie Strict à la première navigation d'une PWA. Les appareils déjà jumelés doivent être rejumelés une fois pour recevoir le nouvel attribut.
- PWA iPhone : le manifeste déclare `start_url: "/"`. Sans lui, l'icône de l'écran d'accueil relançait l'adresse où elle avait été ajoutée (la page de jumelage `/pair`), ce qui montrait l'écran du code à 8 chiffres à chaque lancement à froid. Les PWA déjà installées doivent être supprimées de l'écran d'accueil puis rajoutées depuis la page d'accueil de gld.
- Page de jumelage (`/pair`) : le code est envoyé dès le 8ᵉ chiffre saisi, sans toucher au bouton ; un code faux recharge la page avec un champ vide et le message d'erreur.
- Notes, réglages (`settings.json`), skills et synchronisation entre homes : un fichier existant mais illisible (droits, erreur disque) n'est plus pris pour un fichier absent ; l'enregistrement échoue au lieu de le remplacer (toutes les notes perdues, réglages repartis de `{}`, SKILL.md de plus de 256 Kio écrasé sans corbeille).
- Chat : une session dont la transcription disparaît pendant l'envoi répond 404 au lieu d'interrompre la requête.
- Renommage d'une session : le titre est ajouté en fin de transcription, sans risque d'écraser une ligne que Claude Code écrit au même moment.
- Notifications push : un compte désactivé ou altéré ne reçoit plus de notification, même si ses abonnements et ses droits restent en place.
- Jumelage : une session ouverte par un code se ferme dès que la session émettrice a expiré, comme le promet la documentation, au lieu d'attendre la purge quotidienne.
- Sécurité : `GLD_AUTH_KEY` n'est plus transmise aux émulateurs de terminal, au serveur tmux ni à git, qui pouvaient l'exposer aux sessions (environnement global de tmux, `/proc/<pid>/environ`).
- Sécurité (`GLD_RUN_AS`) : les dossiers de skills, de règles, de mémoire, de snippets et d'images s'ouvrent depuis le dossier de configuration de confiance ; un lien posé par le compte cible ne fait plus lire, copier ni supprimer un fichier de root.
- Partage invité : les chemins absolus de l'hôte sont aussi masqués après une balise, un numéro de ligne de l'outil Read, du Markdown (`**`, `[`) ou un retour chariot, et le nom du compte dans un chemin encodé pour une URL (`%2Fhome%2F…`).
- Plugins et marketplaces : un nom qui commence par « - » est refusé, il ne peut plus passer pour une option de `claude plugin`.
- Notifications push : l'abonnement d'un appareil suit la session qui l'a créé (déconnexion, révocation, expiration, changement de mot de passe : plus rien n'est envoyé), et un compte a au plus 10 appareils abonnés ; un compte ne peut plus remplir à lui seul les 200 places.
- Notifications push et notifications de bureau : un échec passager de `claude agents` ou de tmux ne renvoie plus une notification pour chaque session déjà en attente.
- Équipes d'agents : seuls les panneaux tmux de la même session que le chef sont lus ou reçoivent un message ; un `config.json` d'équipe ne peut plus désigner un panneau quelconque du serveur tmux.
- Dossiers de configuration : un fichier des homes illisible n'est plus réécrit, ce qui régénérait tous les identifiants et faisait perdre les droits attachés.
- Mémoire et skills : l'écriture passe par un fichier temporaire au nom aléatoire, créé en exclusivité ; un lien posé sous l'ancien nom fixe ne détourne plus l'écriture. Les fichiers trop gros sont refusés sans être lus en entier.
- Espace de travail : un fichier envoyé est écrit sur le disque au fil de l'eau (plus de tampon de 64 Mio par envoi) et n'écrase jamais un fichier apparu entre-temps ; la copie d'un skill ne fusionne plus dans un dossier existant.
- Fichiers servis (images envoyées, espace de travail) : un FIFO ne bloque plus la requête.
- Partage invité : un lien `/invite/<home>/…` au jeton inconnu est refusé sans démarrer le processus de ce home.
- Notifications push : les envois partent en parallèle (8 au plus), un service push lent ne bloque plus la veille ; notification de bureau bornée à 10 s, titre traduit.
- Commandes `claude`, `git` et `claude plugin` : un processus petit-enfant qui garde la sortie ouverte ne retient plus la requête au-delà de son délai.
- Chat : un tour arrêté (délai de 30 min, « Arrêter », session révoquée, droit retiré) arrête aussi les commandes et serveurs MCP que claude a lancés, y compris en tâche de fond (Unix).
- Onglets Konsole : le titre de session est assaini, il ne peut plus ajouter de propriété de profil.
- Skills npx en portée projet : ni scripts d'installation, ni shell choisi par le `.npmrc` du dépôt ; le paquet est d'abord mis en cache depuis un dossier neutre.
- Sécurité : la CSP de l'interface interdit `object` et n'envoie de formulaire qu'à gld ; les réponses JSON portent `nosniff` et `no-store` par défaut (un proxy ou un tunnel ne les garde pas).
- PWA : un clic sur une notification n'ouvre qu'une adresse de gld, jamais une autre origine.
- Partage invité : un fichier cité dont le nom porte l'identité de l'hôte n'apparaît plus dans l'arbre, le dossier renvoyé à l'invité est opaque, et les chemins cités ne sont relus que si la transcription change.
- Brouillons de lint de la mémoire : `mem_read` est exigé, comme pour les autres brouillons.
- Chat : une option permise sans valeur (`--effort` seul) est ignorée au lieu de faire échouer le tour ; `gld-matin` ne prend plus la valeur de `--prompt` pour `--resume` ou `--env`.
- État git : plusieurs requêtes simultanées sur un même dossier ne lancent plus qu'un `git status`.
- Connexion : seule une clé de sécurité retient la réauthentification 5 minutes, comme le dit la documentation ; après un code TOTP ou de secours, l'action sensible suivante redemande un code.
- Connexion derrière un proxy non déclaré : son adresse ne devient plus « connue », les verrous de compte s'appliquent de nouveau à ses clients.
- Fichiers remplacés (espace de travail, réglages, mémoire) : le mode conservé ne donne plus l'écriture au groupe ni aux autres (un 0664 devient 0644 dans l'espace de travail ; réglages et mémoire en 0600 au plus).
- Journal `gld-web.log` : au-delà de 10 Mio, seul le dernier Mio est gardé.
- Dépendances : `modernc.org/sqlite` 1.61.1 avec `modernc.org/libc` 1.79.0 (la version qu'il exige) ; interface : vite 8.3.6, vitest 5.1.0, @vitejs/plugin-react 6.2.1, tailwindcss 4.3.4, i18next 26.7.2, react-i18next 17.1.13, lucide-react 1.69, cn 0.5.2.

## [0.10.2] - 2026-11-03

### Corrigé
- Sécurité : la chaîne Go passe à 1.26.12, qui corrige cinq vulnérabilités de la bibliothèque standard (net/http, httputil, mime/multipart) signalées par govulncheck.
- Publication : un test d'interface des onglets de l'IDE échouait par intermittence en CI et bloquait la release de la 0.10.1.

## [0.10.1] - 2026-11-03

### Corrigé
- Sécurité : la chaîne Go passe à 1.26.12, qui corrige cinq vulnérabilités de la bibliothèque standard (net/http, httputil, mime/multipart) signalées par govulncheck.
- Publication : l'analyse de sécurité gosec (G703) de la CI échouait sur `mergeMove` et bloquait la release de la 0.10.0.

## [0.10.0] - 2026-11-03

### Ajouté
- Barre latérale : le bouton « Rechercher dans le contenu » du champ de recherche cherche dans les sessions, la mémoire et les snippets ; route `GET /v1/snippets/search`.
- Extensions : les onglets ont une adresse (`/extensions/skills`, `/extensions/editor`…) et la recherche de skills npx s'affiche dans une carte dédiée dès 2 caractères.
- Plugins : cases à cocher pour installer plusieurs plugins d'un coup.
- Skills : bouton « Tout mettre à jour » (`npx skills update`) et pastille « npx » sur les skills installés par npx.
- Snippets : « Dupliquer » dans le menu contextuel ; Ctrl+clic démarre une sélection multiple.
- Messages : les fichiers `.md` écrits par Claude se téléchargent depuis leur lien.
- Vues dossier et projet : bouton « Ajouter un dossier » (add-dir des réglages locaux et ajout aux projets concernés).
- Partage : le bouton des invitations indique le nombre de sessions partagées ouvertes.
- Session ouverte : après le premier message, gld envoie `/rename` au repos pour donner un titre automatique à la session.

### Modifié
- Plugins : la liste des disponibles n'est plus plafonnée à 40, tous les plugins des marketplaces s'affichent.
- Configuration > Projets : les règles de permission globales (`~/.claude/settings.json`) s'affichent, en lecture seule et étiquetées « global », avec celles du projet et du local.
- Configuration > Projets : une règle autorisée est marquée « neutralisée » quand la même règle est refusée ou à confirmer, et un dossier indique les projets qui l'ajoutent comme dossier supplémentaire.

### Corrigé
- Sécurité : la chaîne Go passe à 1.26.12, qui corrige cinq vulnérabilités de la bibliothèque standard (net/http, httputil, mime/multipart) signalées par govulncheck.
- Tableau de bord : les sessions n'affichent plus une date de 1970, et leur icône d'état est la même que dans la barre latérale.

## [0.9.2] - 2026-11-02

### Ajouté
- IDE : télécharger un fichier depuis l'arbre (menu contextuel) et en envoyer dans un dossier (menu « Envoyer un fichier ici » ou glisser-déposer, jusqu'à 64 Mio, sans jamais écraser une entrée existante) ; routes `GET /v1/fs/entries/raw` et `POST /v1/fs/entries/upload`.
- Sessions : le total d'une session inclut les jetons de ses sous-agents.

### Modifié
- Déplacer une session ouverte la ferme, la déplace puis la rouvre dans un onglet au nouveau dossier (rouverte à son ancien dossier si le déplacement échoue), au lieu d'être refusé.
- Connexion : sur téléphone ou application installée (PWA), le bouton « Connecter cet appareil avec un code » (code à 8 chiffres) passe en tête et en bouton principal, au-dessus du mot de passe.

### Corrigé
- Sécurité : la chaîne Go passe à 1.26.12, qui corrige cinq vulnérabilités de la bibliothèque standard (net/http, httputil, mime/multipart) signalées par govulncheck.
- Le texte tapé par l'utilisateur s'affiche tel quel au lieu d'être interprété comme du Markdown (mise en forme parasite, images distantes chargées depuis un message).
- Barre latérale : les sessions enfants n'apparaissent plus dans la section des sessions au chaud.
- Question en attente : la carte des choix défile quand elle dépasse la hauteur de l'écran (petits portables).

## [0.9.1] - 2026-10-31

### Ajouté
- Règle livrée « Host privacy » : les sessions lancées par gld évitent d'écrire le nom du compte et les chemins absolus de l'hôte dans leurs réponses ; la règle des fichiers longs demande désormais un chemin relatif au projet.
- Sessions invité : l'hôte n'apparaît plus dans les réponses du serveur à un invité (chemins du projet rendus relatifs, autres chemins absolus réduits à `…/nom`, nom du compte remplacé par un alias propre à l'invitation, sauf dans les messages écrits par l'invité), et la ligne d'activité n'indique plus que le nom de l'outil en cours (« exécute Bash »), sans sa ligne de commande.
- Session ouverte : bouton « Arrière-plan » (touche Ctrl+B envoyée à tmux) qui passe la tâche en cours en arrière-plan pendant que Claude travaille.

### Modifié
- Partage : une invitation naît en lecture seule (le mode écriture se donne ensuite) ; un invité ne lit plus les fichiers de configuration (`.json`, `.yaml`, `.toml`, `.ini`, `.xml`…) et le masquage couvre l'identité git, le compte Claude, le nom de la machine et tous les chemins absolus.
- Session ouverte : un message part tout de suite, même pendant que Claude travaille ; le menu du bouton Envoyer propose « Envoyer en interrompant » et la case « Attendre le repos » (mémorisée par session) rétablit l'envoi dès que Claude attend. Une question en attente met toujours le message en file.

### Corrigé
- Sécurité : la chaîne Go passe à 1.26.12, qui corrige cinq vulnérabilités de la bibliothèque standard (net/http, httputil, mime/multipart) signalées par govulncheck.
- Notification de tâche : le résultat s'affiche en Markdown (au lieu d'une ligne tronquée), les entités XML sont décodées (`&amp;&amp;` → `&&`) et l'usage devient des pastilles (jetons, appels d'outils, durée) au lieu de balises brutes.
- Conversation : la vue reste collée à la fin quand la file d'attente du compositeur s'agrandit.
- Mise à jour : un build de développement en avance sur son dernier tag (`v0.9.0-4-g7cbff74`) ne propose plus ce tag comme nouvelle version.
- Session fermée : le lecteur ouvert sur elle se ferme avec elle, au lieu de rester affiché sur une session disparue.

## [0.9.0] - 2026-10-31

### Ajouté
- IDE : aperçu Markdown à côté de l'éditeur, avec défilement synchronisé ; le terminal intégré est retiré.
- Mémoire : export des fichiers cochés en zip (règles et `CLAUDE.md` inclus) ; les règles livrées par gld sont regroupées à part des règles globales ; signalement des liens wiki cassés dans la santé de la mémoire.
- Barre git de la session : résumé des dépôts des dossiers additionnels (`additionalDirectories`) et de leurs pushs dans une pastille.
- Accueil : version de Claude Code et alerte quand l'installé a au moins 3 correctifs ou une mineure de retard sur npm.
- Notes : le bouton « ajouter une note » est dans le bloc, l'état de la session s'affiche à l'envoi, et les éléments envoyés sont précédés d'une phrase d'introduction en liste.
- Conversation : les questions et options d'`AskUserQuestion` s'affichent lisiblement ; bannière visible quand l'utilisateur interrompt un tour ; question de confiance du dossier dans une modale plein écran.
- Corbeille des sessions triée par date de suppression, avec recherche.
- Menus contextuels sur les sessions de l'accueil, les serveurs MCP et la carte de mise à jour ; snippets insérables dans les dialogues d'amélioration de mémoire et de skill.
- Bouton d'envoi de fichier placé dans le champ de message.
- Barre git : la branche est comparée à tous les remotes, pas seulement à l'amont.
- File d'attente du compositeur : bouton « Envoyer maintenant » qui interrompt la réponse en cours pour envoyer le message.
- Conversation : la zone de saisie prend le focus à l'ouverture d'une session ; un indicateur vert signale que la vue suit la fin du fil ; l'état du cache affiche son délai et un clic dessus active ou coupe le maintien au chaud (le bouton « Maintenir au chaud » est retiré).
- Extensions : les marketplaces ont leur propre onglet, le formulaire d'ajout en premier.
- Option `-locations` (ou `GLD_WEB_LOCATIONS`) : restreint le navigateur de dossiers à une liste de racines, la première étant ouverte par défaut.
- Cartes `agent-message` : les champs multilignes sont rendus en Markdown.
- Bloc git d'un projet : une ligne par chemin, boutons Permissions et Espace de travail réduits à des icônes.
- README : tableau comparatif CLI, Claude.ai et Glaude Code.

### Corrigé
- Sécurité : la chaîne Go passe à 1.26.12, qui corrige cinq vulnérabilités de la bibliothèque standard (net/http, httputil, mime/multipart) signalées par govulncheck.
- Fusion de mémoires ou de snippets lancée dans un dossier non approuvé : la modale « faire confiance à ce dossier » s'affiche au lieu de laisser la session attendre dans un terminal détaché.
- Une session fermée ne réapparaît plus dans la liste des ouvertes avant que le serveur ait cessé de la lister.
- IDE : un Ctrl+S pressé très tôt n'est plus perdu.
- Conversation : défilement automatique détaché seulement en remontant, fin de conversation conservée quand la hauteur visible change, réouverture en bas quand on l'avait quittée à moins d'une page de la fin.
- Notes envoyées à une session qui répond encore : mises en file d'attente ; envoi limité aux sessions du dossier ou du projet de la note.
- Titre automatique appliqué à toute conversation sans titre après un tour livré, et reporté à la fermeture du processus pour une session ouverte.
- Mémoire : les entrées modifier et supprimer sont masquées pour les règles gld en lecture seule, les dossiers temporaires sont exclus des destinations de déplacement, la recherche parle de mémoires.
- Conversation : la question seule d'un `AskUserQuestion` s'affiche sous le rapport de Claude ; le fil reste masqué jusqu'à son placement à l'ouverture, aucune position n'est mémorisée avant ; le dernier pixel de défilement est rattrapé.
- Sessions en équipe : les membres in-process apparaissent parmi les sous-agents, leur activité et leur conversation sont lues dans leur propre transcript, et un membre récemment actif est compté comme en cours.
- Conversation : le bouton « Aller à la fin » réapparaît quand la vue a quitté le suivi de la fin.
- Menu déroulant de nouvelle session : tous les dossiers sont listés.
- Une session tiède passe en « Ouvertes » dès qu'un tour démarre depuis le navigateur.
- Une session que Claude Code affiche à tort comme occupée est montrée au repos quand son écran tmux ne bouge plus depuis 20 s, et sa file d'attente se vide.
- Code d'appairage : le compte à rebours part de l'émission du code.
- Documents écrits dont le chemin contient `&`, `<` ou `>` : reconnus.
- Les sélecteurs de projet (Extensions, Skills) n'affichent plus les dossiers jetables (`/tmp`, `$TMPDIR`).
- Conversation en modale : le suivi de la fin du fil ne s'enclenchait pas quand les messages étaient déjà en cache.
- Anneau de focus d'une ligne de session tracé à l'intérieur de la ligne.
- Icône d'alerte pour les agents et tâches en cours d'arrêt ; favicon à fond transparent.
- Le journal des instructions chargées est écrit via `rootfs` (sans suivre les liens symboliques).

### Modifié
- Règles livrées par gld : elles ne sont plus écrites dans `~/.claude/rules` (chargé par toutes les sessions) mais transmises en prompt système (`--append-system-prompt-file`) aux seules sessions lancées par gld, chat et terminal. Réglage « Règles gld » dans Configuration pour les couper ; lecture seule dans la Mémoire. Les anciennes copies marquées « Managed by gld » sont supprimées au démarrage.
- Notification quand Claude Code installé n'est pas à jour (comparé à la dernière version npm) ; `GET /v1/update` renvoie `claudeCurrent`, `claudeLatest` et `claudeNewer`.
- Liste des mots de passe courants générée depuis `@zxcvbn-ts/language-common` (49 233 entrées) ; `make check` échoue si elle est périmée.
- Suivi de la fin du fil par `use-stick-to-bottom`, comparaison de versions par `golang.org/x/mod/semver` et diff des mémoires par `jsdiff` à la place du code maison ; crédits complétés.
- Mises à jour de dépendances : doublestar, gofakeit, go-i18n, cbor, modules indirects Go, eslint, typescript-eslint, i18next, react-i18next, lucide-react, cn et shadcn.
- Tests : couverture des boucles de fond, de `runas`, du service de docs et de la plupart des composants UI de session, de barre latérale, d'accueil et de mémoire de projet ; seuil de couverture de l'interface relevé en CI.
- CI : gosec et osv-scanner ajoutés (constats gosec triés et annotés) ; gitleaks passe de `.gitleaksignore` (empreintes liées aux hashes) à `.gitleaks.toml` (exceptions par chemin et valeur).
- Interface : bouton de fermeture des toasts retiré, tailles des boutons et sélecteurs alignées sur leurs voisins.
- En-tête de la modale de conversation : bouton « Fermer la session » et badge « en cours » retirés (la fermeture reste dans le menu « … »).
- Refonte de lisibilité du code (noms explicites, constantes nommées, plus de variables d'une lettre) côté Go et interface, sans changement de comportement.

## [0.8.0] - 2026-10-30

### Ajouté
- Page Plugins dédiée (`/plugins`), avec ses entrées dans la barre latérale.
- Sauvegarde (onglet « Export » de Configuration ; `/sauvegarde` y redirige) : exporter la configuration Claude en zip (skills, commandes et snippets, plugins et marketplaces, réglages et permissions, mémoire et serveurs MCP) et l'importer par catégories, avec un aperçu avant application. Les secrets sont exclus de l'export.
- Mémoire : exporter une entrée, une sélection ou toutes les entrées de mémoire des projets en JSON, et les importer en choisissant le projet cible de chaque groupe et la résolution de chaque conflit de nom.
- Accueil (`/accueil`) : sessions ouvertes (celles qui attendent d'abord), dernières fermées encore au cache, état des serveurs MCP et mise à jour disponible.
- Palette de commandes (Ctrl+K) : aller à une page, une session, un skill ou un réglage.
- Extensions : un onglet par type (Plugins, Skills, Hooks, MCP, Éditeur) avec compteurs, et une seule recherche par onglet qui couvre les installés et le catalogue (marketplaces, npx). Les variables d'environnement des serveurs MCP sont affichées.
- Configuration : onglets regroupés en trois groupes (Claude Code, Diagnostic, Glaude Code), recherche d'un réglage par nom dans l'onglet Claude CLI, onglet « Sauvegardes » renommé « Historique ». Les onglets Hooks et MCP, doublons d'Extensions, sont retirés.
- Session partagée en invité : badge « Lecture seule » dans l'en-tête quand l'accès ne permet pas d'écrire.
- Gestes tactiles : balayer depuis le bord gauche ouvre le menu sur petit écran, ou referme la session ouverte ; balayer le menu vers la gauche le referme ; tirer une liste de sessions vers le bas la recharge.
- Réponses `/btw` affichées dans le panneau de la session, avec copie, bifurcation et fermeture ; la surcouche est fermée avant l'envoi d'un message.
- Notification quand une version plus récente est publiée sur GitHub.
- Pendant un outil en cours, libellés d'attente variés (1000 statuts par langue), tirés au hasard par créneau de 6 secondes.
- Alerte (toast) quand le cache de prompt d'une session ouverte est sur le point d'expirer.
- Règle intégrée qui range les tâches à faire dans le bloc-notes de gld.
- IDE : l'éditeur Monaco s'ouvre en lecture seule sur écran tactile.
- Notes : historique par note des éléments envoyés à une session.
- Session : modèle affiché dans l'en-tête, état du Remote control dans la fenêtre d'informations, globe vert sur les sessions liées à claude.ai, titre automatique après le premier message (un titre choisi n'est jamais écrasé).
- Accueil : bouton « Vérifier » pour interroger GitHub tout de suite (au plus une fois toutes les 30 s) ; la version courante et le lien de mise à jour s'affichent en pied de barre latérale.
- Barre latérale : sections « Projets » et « Local » repliables, sessions tièdes (fermées mais au cache chaud) séparées des sessions ouvertes, projets et dossiers triés par nom.
- Les listes de sessions se trient sur le dernier message de l'utilisateur et non sur la dernière écriture, qui bouge aussi à chaque réponse de l'agent.
- Configuration : bouton « Lancer /doctor » ; l'onglet des réglages s'appelle « Claude CLI ».
- Snippets : lancer, modifier, améliorer, renommer et supprimer depuis le menu contextuel d'une ligne.
- Police « Comic Sans (Comic Relief) » ; la taille de police choisie agrandit toute l'interface et non plus seulement les conversations.
- Tâches de fond : les sous-agents lancés en arrière-plan sont listés, et marqués terminés même sans notification, d'après leur fichier de métadonnées.

### Corrigé
- Sécurité : la chaîne Go passe à 1.26.12, qui corrige cinq vulnérabilités de la bibliothèque standard (net/http, httputil, mime/multipart) signalées par govulncheck.
- Sécurité : les chemins de code de l'IDE exigent `config_write` à la passerelle, à la suppression et à la restauration depuis la corbeille ; les clés de projet de la mémoire sont limitées aux projets connus (globs bornés, noms de correspondances masqués sans `fs_read`) ; les arguments, variables d'environnement et commandes de hooks MCP sont masqués sans `config_write`, la profondeur et la taille des JSON sont bornées ; les URL de dépôt illisibles sont masquées par défaut ; les droits de l'appelant sont transmis aux homes enfants (`fs_read`, `config_write`) et vides quand la passerelle n'a pas de magasin.
- Sécurité : le journal des fichiers chargés de la mémoire est lu en fichier ordinaire de taille bornée ; la liste des équipes est écrite par les fonctions sûres face aux liens symboliques ; les identifiants de sessions enfants sont validés ; les brouillons de l'IDE sont effacés à la déconnexion et au changement de compte.
- Équipes : une boîte de dialogue de permission tronquée est signalée et son approbation depuis le web refusée.
- Réaffectation d'une session (`/cd`) : un dossier de session déjà présent à destination (reste d'un déplacement interrompu) est fusionné au lieu de bloquer.
- iOS : icône d'écran d'accueil et de partage servie à la racine (`apple-touch-icon`, 180 px et 1024 px), manifeste à icônes opaques et couleur de thème sombre pour que l'icône ne soit plus verte, plus de rebond élastique, balayage du bord gauche qui ouvre le menu dans la PWA, contrôles de saisie de session sur deux rangées sur téléphone.
- Page de saisie du jeton : le champ respecte la largeur du conteneur.
- Deux expressions régulières de l'interface (mots avec trait d'union, images envoyées) bornées contre un retour arrière quadratique.
- Sécurité : un invité ne lit que les fichiers cités par le transcript de la session partagée ; l'arborescence n'affiche que ces fichiers, les segments `..` sont refusés et les liens symboliques résolus avant la lecture.
- Tactile : zones de clic de 44 px, texte secondaire à 12 px, cases de sélection des sessions masquées jusqu'au début d'une sélection, boutons de menus et d'info-bulles élargis, lecteur de session en plein écran seulement sur téléphone, en-tête sous la barre d'état de l'iPhone, boîtes de dialogue et tiroir pleine hauteur, lignes de plugins contenues dans la carte Extensions.
- Un retour de sous-agent quitte la file d'attente dès que son retrait aboutit.
- Les sous-sessions sont supprimées avec leur session parente.
- Les commandes de fond tuées hors `TaskStop` sont signalées d'après leur marqueur de sortie ; celles arrêtées par `TaskStop` sont marquées tuées.
- La page occupe jusqu'à 1920 px de large ; l'éditeur de skills reste dans la largeur de la page.
- Le dossier personnel (`~`) et `~/.claude` ne sont plus traités comme des projets : leurs skills, commandes et réglages apparaissaient en double sous un groupe sans nom.
- Accessibilité : contrastes relevés au niveau WCAG AA. Texte atténué du thème sombre plus clair (4,4:1 → 5,5:1 sur les panneaux), onglets inactifs du thème clair (3,9:1 → 5,2:1), bordures des champs et cases à cocher à 3:1 au moins, anneau de focus plus marqué (opacité 80 %, teinte du thème clair assombrie : 1,3:1 → 4,1:1), boutons désactivés à 70 % d'opacité au lieu de 50 %, zone de clic des cases à cocher et petits boutons portée à 24 px pour tous les pointeurs.
- Accessibilité : les onglets de la page Skills, Extensions et Plugins défilent sur petit écran au lieu d'élargir la page ; le bouton d'ouverture du menu ne référence plus un tiroir absent (`aria-controls`).
- Accessibilité : lien « Aller au contenu » en tête de page pour sauter la navigation au clavier ; bordure du filtre de fichiers de l'IDE et des zones de texte à 3:1.
- Mode sans comptes : l'interface n'interroge plus les alertes de bannissement toutes les 15 s (deux erreurs 404 en console à chaque chargement).
- Accessibilité : page de saisie du jeton, bouton « Ouvrir » (3,4:1 → 5,2:1), bordures du champ et lien du thème clair relevés à plus de 3:1.
- Sécurité : en mode multi-utilisateur, un jeton `Authorization: Bearer` faux compte désormais pour l'adresse (10 par minute, puis `429`), comme en mode ouvert ; il se devinait auparavant sans limite.
- Sécurité : `/assets/` et `/icons/` ne listent plus leur contenu (`404`) ; les fichiers restent servis.
- Sécurité : le plafond global de 60 tentatives de connexion par minute n'arrête plus un compte qui revient depuis une adresse où il s'est déjà connecté ; des noms inventés envoyés depuis de nombreuses adresses bloquaient toutes les connexions.
- Sécurité (`GLD_RUN_AS`, expérimental) : les fichiers d'agents des équipes (`agents/<id>.md`) sont écrits sans suivre de lien symbolique posé par le compte cible. Le suivi `docs/auth-followup-openroot.md` liste quatre autres sites relevés par l'audit.
- Documentation : `auto` et `keep` sur `PATCH /v1/sessions/{id}` ; remerciements à jour (dépendances Go et web, RealFaviconGenerator pour les icônes).
- Documentation : `mem_write` permet d'orienter les sessions des autres comptes du home (CLAUDE.md et règles chargés par toutes les sessions).

## [0.7.1] - 2026-10-29

### Corrigé
- Sécurité : la chaîne Go passe à 1.26.12, qui corrige cinq vulnérabilités de la bibliothèque standard (net/http, httputil, mime/multipart) signalées par govulncheck.
- Windows : la reprise d'une session avec un message fonctionne quand `claude` est un exécutable natif (`.exe`).
- Équipes d'agents : sous Windows, gld indique que tmux est requis au lieu d'afficher l'erreur de reprise.

### Documentation
- Captures d'écran rafraîchies en 1920×1080 (git, revues, notes, plugins, snippets) et ajout des vues session partagée, multi-home et multi-utilisateur.

## [0.7.0] - 2026-10-29

### Ajouté
- Workflows : le détail d'une tâche de workflow affiche ses phases, ses agents (état, tokens, durée, dernier outil) et ses totaux, relus par `GET /v1/sessions/{id}/workflows`.
- Snippets : cocher plusieurs commandes puis les fusionner dans une session Claude (`POST /v1/snippets/merges`), comme la fusion de mémoire.
- Mémoire : renommer un fichier depuis son menu contextuel.
- Notes : clic droit sur l'en-tête pour changer le dossier de notes ; le menu d'envoi se limite aux sessions de ce dossier.
- Tâches de fond et sous-agents : bouton d'arrêt dans les listes en direct ; les messages de sous-agent se replient à 5 lignes ; les messages entre sessions renvoient vers la session émettrice.

### Modifié
- **Rupture** : toute l'API passe en REST sous `/v1` (ressources au pluriel, `GET`/`POST`/`PUT`/`PATCH`/`DELETE`, identifiants en chemin, suppressions multiples par `?item=` répété). Les anciennes routes (`/api`, `/session-send`, `/fs-save`, `/auth/login`, `/admin/users`…) sont supprimées, sans alias. La correspondance complète est dans `docs/reference/openapi.yaml`.
- **Rupture** : les réponses perdent l'enveloppe `{ok, out}`. Un succès renvoie la ressource en JSON (ou `204`), un échec renvoie `{"error":{"code","message"}}` avec le vrai statut HTTP (400, 401, 403, 404, 409, 413, 415, 429, 5xx). Les flux gardent leur type (NDJSON du chat, SSE de `/v1/fs/watch`, WebSocket du terminal).
- **Rupture** : un home enfant (gld d'une version antérieure) n'est plus joignable depuis une passerelle à jour, et inversement : mettre à jour tous les gld d'un même ensemble en même temps.
- Les onglets déjà ouverts et les PWA installées doivent être rechargés (Ctrl+Maj+R) : l'ancienne interface appelle des routes qui n'existent plus.
- L'interface lève une `ApiError` (statut, code, message) au lieu de lire `{ok, out}` ; la couche de compatibilité `Result`, `HttpError` et `api.post` est supprimée.

- Les suppressions multiples (`DELETE /v1/fs/entries`, `/v1/fs/trash`, `/v1/memory/files`, `/v1/skills`, `/v1/snippets`) traitent chaque élément seul et répondent `{done, failed}` (200 dès qu'un élément a abouti, l'erreur uniforme sinon) ; le plafond d'une requête multiple passe à 100 éléments et l'interface découpe les grandes listes en lots.
- La recherche mémoire passe de `GET /v1/memory/files?q=` à `GET /v1/memory/search?q=` ; le 409 de `PUT /v1/fs/entries/content` renvoie aussi `etag` et `deleted`.
- Les actions qui demandent une réauthentification dans un corps deviennent des `POST` : `/v1/auth/factors/{factor}/removals`, `/v1/auth/sessions/{sid}/revocations`, `/v1/auth/sessions/revocations`, `/v1/admin/users/{user}/mfa-resets`, `/v1/admin/sessions/revocations` (des proxys retirent le corps des `DELETE`).

### Ajouté
- `docs/reference/openapi.yaml` : contrat OpenAPI 3 de l'API `/v1`, vérifié contre les routes enregistrées et leurs droits par un test.
- Tests de contrat : toute route hors pages est sous `/v1`, les erreurs d'un échantillon de routes ont la forme uniforme, aucun `http.Error` ne subsiste dans un handler `/v1`.

### Corrigé
- Sécurité : la chaîne Go passe à 1.26.12, qui corrige cinq vulnérabilités de la bibliothèque standard (net/http, httputil, mime/multipart) signalées par govulncheck.
- Un lien de session partagée déjà utilisé rouvre la session sur le navigateur autorisé.
- La reprise des sessions coupées en plein tour envoie un message « continue ».
- La recherche de la barre latérale ne filtre plus que ses propres entrées, indépendamment de la barre du haut.
- Les infobulles de la barre d'outils de l'IDE s'affichent sous les boutons ; l'indication de compaction se place entre la barre de session et le champ de saisie.

## [0.6.3] - 2026-10-29

### Ajouté
- Fenêtre « Nouvelle session » (et toutes les fenêtres de saisie : reprise, groupe, envoi à tous les dossiers) : pièces jointes par collage, glisser-déposer ou bouton trombone, avec vignettes.

### Corrigé
- Sécurité : la chaîne Go passe à 1.26.12, qui corrige cinq vulnérabilités de la bibliothèque standard (net/http, httputil, mime/multipart) signalées par govulncheck.
- Fenêtre « Nouvelle session » : boutons réorganisés (outils sous le champ, modèle et effort sur une ligne, Annuler et Lancer à droite).
- Messages d'agent ou de session en file d'attente : rendus en carte au lieu de la balise brute, sans coupe à 400 caractères (plafond de 64 000) ; un prompt qui commence par `<` reste du texte brut, coupé comme avant ; le cadre pointillé ne double plus celui de la carte.
- Hauteurs alignées entre listes déroulantes, champs et boutons dans le composeur, Config et Skills (nouvelle taille `xs` des listes).
- Fenêtre d'un sous-agent : la note devient « Lecture seule », en bas.
- « Reprendre les récentes » (`gld-matin`) ne rouvre plus les sessions d'équipiers, qui restent ouvrables par leur identifiant ; la sauvegarde des onglets (`--resume`, « Rouvrir les dernières ») les écarte aussi, y compris dans les sauvegardes existantes.
- Barre d'état de la session : plus collée en bas au défilement, sans espace réservé quand il n'y a rien à montrer.

## [0.6.2] - 2026-10-29

### Ajouté
- Les blocs `<agent-message>` (rapport d'un sous-agent) s'affichent en carte « Message du sous-agent ».
- Touche `Backspace` ajoutée aux touches permises de `POST /session-key`.

### Corrigé
- Sécurité : la chaîne Go passe à 1.26.12, qui corrige cinq vulnérabilités de la bibliothèque standard (net/http, httputil, mime/multipart) signalées par govulncheck.
- Question du terminal à onglets : une réponse libre déjà donnée (« 3. texte ✔ ») se modifie au retour, le curseur rejoint la ligne sans valider et le champ reprend l'ancien texte ; le chiffre revalidait la réponse et passait à l'onglet suivant.
- Question du terminal : le contexte affiché ne reprend plus le bandeau de Claude ni la saisie du tour précédent.

## [0.6.1] - 2026-10-28

### Corrigé
- Sécurité : la chaîne Go passe à 1.26.12, qui corrige cinq vulnérabilités de la bibliothèque standard (net/http, httputil, mime/multipart) signalées par govulncheck.
- Le test de la file suspendue du composeur comptait l'appel `/config` comme un envoi : la CI de release de 0.6.0 échouait, aucun binaire n'a été publié. Aucun changement de comportement.

## [0.6.0] - 2026-10-28

### Ajouté
- Partage de session avec des invités : lien d'invitation à usage unique, cookie d'invité par partage (en-tête `X-Gld-Share`, plusieurs sessions partagées dans un même navigateur), plusieurs invitations par session avec libellé, mode et file propres, accès lecture seule ou écriture. Vue `/guest` : conversation avec historique complet, navigateur de fichiers en lecture seule du dossier de la session (liste de refus des secrets élargie, évasions de chemin testées), écran brut jamais exposé. Côté hôte : entrée « Session partagée » dans la barre latérale (pastille de compteur), panneau d'invitations par session, menu « Partager… ».
- File d'envoi côté serveur : le serveur vide la file des messages (messages d'invités étiquetés pour ne jamais lancer une commande Claude, recontrôle de l'écran sans cache avant d'appuyer sur Entrée), compare-and-set persistant pour l'état « envoi en cours », file en pause pour `claude -p`, éléments « incertains ».
- Vue d'ensemble d'un projet : une carte par dossier avec totaux et dépôts git de chaque dossier ; envoi d'un même prompt à tous les dossiers d'un projet depuis son menu ; ajout d'un dossier par glisser-déposer sur les sessions locales, bouton « ajouter tous les sous-dossiers » (`POST` côté serveur) dans le sélecteur de dossier.
- Sessions : menu de dossier « Fermer les sessions ouvertes (N) » ; clic droit sur un message « Supprimer la suite de la conversation » (`POST /conv-rewind`, tronque le transcript) ; invite à ouvrir une nouvelle session quand le cache de prompt a expiré ; sous-sessions d'équipe imbriquées sous leur session parente (sessions ouvertes et favoris).
- Conversation : Markdown rendu dans les messages utilisateur, les messages d'équipe et les notifications de tâche ; messages d'équipe JSON décodés en liste de champs ; messages entre sessions rendus en carte d'expéditeur avec réponse depuis la carte ; balises `teammate` et `task` trouvées en milieu de message rendues.
- Pièces jointes nommées `<id-session>-<date>-<aléa>` et supprimées à la purge de la session.
- Revues de sécurité automatiques : vue dédiée en bas de la barre latérale, masquées des listes de sessions, exclues de la restauration des onglets et de `gld-matin`.
- Écran de connexion sur le lien local : un indice `cloudflared` remplace le QR code.
- IDE : `.git` masqué dans l'arbre de fichiers.
- Carrousel : flèches précédent et suivant dans la barre.
- Menu contextuel d'un message : copier le message, un bloc de code ou un lien.
- Images jointes : affichées dans les messages utilisateur à la place de leur chemin, servies par nom et confinées au dossier privé.
- Sélecteur de modèle : affiche le modèle par défaut effectivement utilisé.
- Chemins affichés : le dossier personnel est masqué.
- README : tunnel rapide `trycloudflare` pour essayer le partage de session.
- Documentation : installation depuis le binaire de release dans le README.
- CI : les binaires de release portent une attestation de provenance GitHub.

### Modifié
- Spinners : icône `LoaderPinwheel` partout, trait de 1 px.
- Barre latérale : l'entrée « Récents » est retirée ; la pastille de sous-sessions passe à droite de la session.
- `check-ui` vérifie les types avec `tsc -b`.
- Indice « cache froid » en bleu.

### Corrigé
- Sécurité : la chaîne Go passe à 1.26.12, qui corrige cinq vulnérabilités de la bibliothèque standard (net/http, httputil, mime/multipart) signalées par govulncheck.
- Invités : cookie effacé seulement sur refus définitif et jamais sur un fichier statique cacheable, contrôles de cookie bornés, `LastSeen` silencieux, caractères de format retirés des titres de partage, fichier de file contenant `null` rouvert sans panique, file purgée quand le partage passe en lecture seule, disparaît ou que le lien est régénéré, plafond d'éléments par invité, éléments des autres invités masqués, 503 quand un enfant ne peut pas juger, `Flush` conservé sous `no-store`, seuls les comptes avec `exec` sur le home du partage comptent comme hôte, une invitation exige un `POST`.
- Vue invité : plus d'écran blanc avec `scrollIntoView` de Chrome, fin de partage détectée sur un envoi en échec, images chargées par la poignée du partage, scroll qui ne saute plus vers la fin pendant la lecture, vue collée à la fin quand la barre d'état change de hauteur.
- Barre latérale : sessions chaudes contenues dans la largeur, bascule des sous-sessions près de l'icône, titres et icônes alignés.
- Sessions de revue de sécurité acceptées depuis les onglets sauvegardés (`isAuto`).
- Une commande slash vide d'abord la ligne de saisie du TUI avant l'envoi.
- Les sessions tmux détachées prennent une taille de 160x48.
- Un prompt déjà pris par Claude ne reste plus épinglé comme « en file ».
- Le texte des messages de la transcription est de nouveau sélectionnable.

## [0.5.0] - 2026-10-27

### Ajouté
- Équipes d'agents (page `/equipes`, [docs/teams.md](docs/teams.md)) : équipes natives de Claude Code pilotées depuis gld. Catalogue de 21 agents et 11 équipes (identifiant et libellé de rôle, sans prénom), prénoms tirés avec `gofakeit` à chaque lancement (nom d'exécution en minuscules, roster `<CLAUDE_CONFIG_DIR>/gld-teams-journal/<équipe>.roster.json` supprimé à la fermeture), affichage « Prénom · Rôle », composition par union des équipes cochées sans doublon (`GET /teams-catalog`, `POST /teams-compose`). Lancement dans tmux avec `CLAUDE_CODE_EXPERIMENTAL_AGENT_TEAMS=1` (champ `Env` de `tabSpec`, ce seul couple admis), `--teammate-mode=tmux` et `--session-id`, permissions par défaut (`POST /teams-launch`) ; suivi (`GET /teams`, `GET /team`, `GET /team-screen`), messages directs au chef ou à un coéquipier avec leur auteur, mis en file (20 par équipe) si la cible n'est pas disponible (`POST /team-send`), approbation des demandes de permission avec confirmation du texte vu côté serveur (`POST /team-key`), fermeture (`POST /team-close`). Éditeurs d'agents et d'équipes personnels (`POST /teams-agent-save`, `/teams-agent-rm`, `/teams-team-save`, `/teams-team-rm`). Droits : `sessions_read` (lecture), `exec` (lancer, envoyer, touche, fermer), `config_write` (éditeurs). En-tête `X-Gld-User` : la passerelle y pose l'auteur vers les homes enfants, toujours effacé côté client, cru par l'enfant avec son seul jeton.
- Jumelage d'un appareil : dialogue « Connecter un appareil » (QR code, liste des appareils), code à usage unique ou à huit chiffres tapé sur « Connecter cet appareil » ; l'appareil reçoit une session en mode jeton. `--public-url` / `GLD_PUBLIC_URL` fixe l'adresse portée par le QR. Un jumelage de son propre compte ouvre une alerte de sécurité dans les sessions connectées.
- PWA : page de saisie du jeton avec icône et manifeste, installable sur iPhone en plein écran (barre d'état, Dynamic Island) et reconnectable sans cookie ; service worker avec cache des ressources statiques, fichiers d'interface hachés et cachés un an.
- Notifications du navigateur quand Claude demande une réponse ou a terminé ; un clic ouvre la session.
- Options `--token` (jeton d'accès fixé) et `--tls-cert` / `--tls-key` (`GLD_WEB_TLS_CERT`, `GLD_WEB_TLS_KEY`) pour servir en HTTPS ; le cookie du jeton est alors marqué `Secure`.
- Page Skills et plugins (entrée unique de la barre latérale) : plugins, skills, hooks et MCP par portée, serveurs MCP de plugins et de claude.ai, skills et MCP du projet activables par portée. Un seul interrupteur par plugin, skill et MCP, portée d'écriture choisie à part. Installation de plugins et de marketplaces (installés, disponibles groupés par marketplace, sous-onglets). Éditeur de skills intégré, tokens par skill (description en contexte, `SKILL.md` au lancement). Plugins sur deux colonnes, skills d'un plugin repliés, sections en cartes.
- Réglages et permissions propres au projet, avec lien vers les permissions globales ; bouton Réinitialiser avec aperçu avant écriture.
- Règles utilisateur intégrées (`gld-askuser`, `gld-output-format`, `gld-long-output`) installées dans la config au démarrage ; une règle retirée n'est supprimée que si elle porte la marque « Managed by gld ».
- Mémoire : bascule chargement à chaque session ou à la demande dans le menu d'un fichier, liste en arbre, icône, libellé et couleur du type pour la mémoire de projet.
- Conversation : mode terminal sous la transcription au lieu de la remplacer ; messages en file envoyés fenêtre fermée (préfixés pour garder les questions pour la fin) ; sous-agents en cours listés au bas de la transcription ; cartes pour les balises `teammate-message` ; panneau à chasse fixe pour les aperçus de question côte à côte ; documents écrits par Claude ou cités par chemin (md, html, images, pdf) affichés dans la conversation ; spec et plan superpowers cités par un appel d'outil rendus en Markdown. Les avertissements informatifs de Claude Code (par exemple une session signalée par ses garde-fous) s'affichent comme note dans la conversation. La ligne d'outil en cours est mise en évidence dans la transcription et les tâches en cours s'affichent dans la barre d'état live.
- Pièces jointes : tout fichier se joint à un message, pas seulement une image ; bouton « joindre une image » dans les zones de saisie.
- Espaces de travail sauvegardés et libellés de navigation des extensions : renommage dans l'interface. Onglets : « tout fermer » et rouvrir le dernier jeu enregistré (les sessions de revue de sécurité automatiques sont ignorées). Notes : raccourci dans la barre latérale, compteur et icône de bloc-notes du projet. Extraits : renommage.
- Skills : prise en charge de `npx skills` (paquet `skills@1.7.4` épinglé). Les skills du fichier de verrouillage affichent leur source, leur mode (lien ou copie) et un badge « mise à jour » (comparaison du hash du dossier avec GitHub, sans jeton : 60 requêtes par heure, cache de 6 h) ; la page Skills cherche (`GET /skills-find`), installe, met à jour et retire (`POST /skill-npx`, `config_write`) après confirmation de la commande exacte. Une seule action à la fois, 5 min au plus.
  Mettre à jour et Retirer ne sont proposés que pour un skill relié au dossier `.agents/skills` (un skill écrit à la main de même nom n'est jamais touché) ; `remove` passe `-a claude-code`. Le badge « mise à jour » n'existe qu'en portée globale (le verrou de projet ne porte pas de hash de dossier) ; « vérifier » forcé au plus une fois par 30 s.
- Connexion : une adresse extérieure qui accumule 8 échecs en 15 min (tous noms confondus) est bannie 1 h ; le poste, les réseaux privés et le lien local en sont exempts.
- Connexion : un ban ouvre une alerte dans chaque session connectée (`GET /auth/alerts`).
- Mémoire : la fusion accepte jusqu'à 100 fichiers (20 auparavant) et le document de sortie se choisit parmi les fichiers sélectionnés, le `CLAUDE.md` global ou le `CLAUDE.md` / `AGENTS.md` du projet (`out` de `POST /memory-merge`).

### Modifié
- Build de l'interface : le garde de taille des chunks (`check-chunks.mjs`) et l'avertissement de vite passent de 700 à 750 ko ; l'entrée `app-*.js` pèse 700 ko.
- Fenêtre de contexte déduite du modèle (1 M pour la famille 5).
- Barre latérale : tailles disque des sessions et des revues de sécurité masquées retirées, « masquer les sessions groupées » au-dessus de la liste, icône shredder pour toute destruction de session, bouton MCP retiré de l'en-tête, widget git retiré de la fenêtre « nouvelle session » (qui s'ouvre en modale, l'en-tête de dossier n'a plus de champ de prompt).
- Mémoire de projet repliée, recherche sur la page Mémoire, ajout et tri des sections regroupés en un menu.

### Corrigé
- Sécurité : la chaîne Go passe à 1.26.12, qui corrige cinq vulnérabilités de la bibliothèque standard (net/http, httputil, mime/multipart) signalées par govulncheck.
- Sécurité : `POST /memory-merge` avec `launch` exige `exec` en plus de `mem_write` ; `POST /vgroups` exige `exec` pour ajouter un dossier enregistré (racines de l'IDE).
- Sécurité : `GLD_AUTH_KEY` n'est plus transmise aux sessions claude, au terminal web ni aux homes enfants ; le garde Bash refuse toute commande citant `GLD_AUTH_*`.
- Sécurité : écrire dans `.claude/`, `.git/`, `.mcp.json`, `.gitattributes` ou `.gitmodules` depuis l'IDE (`fs-save`, `fs-new`, `fs-rename`) exige `config_write` en plus de `fs_write` ; `GET /session-loaded-file` ne lit que les `.md` de la config Claude ou les fichiers d'un dossier connu.
- Sécurité : la liste des serveurs MCP masque les paramètres d'adresse et les valeurs des drapeaux de type clé ou jeton ; `POST /pair-code` émet au plus 5 codes en attente par compte (200 au total).
- Sécurité : un jeton opérateur faux (cookie, Bearer, `?token=`) compte dans les essais par adresse, comme le formulaire.
- Sécurité : sous Linux, un gld enfant se marque non « dumpable » (`PR_SET_DUMPABLE`) : son jeton de passerelle n'est plus lisible dans `/proc/<pid>/environ` par les sessions du même compte.
- Sécurité : quand `GLD_AUTH_KEY` vient de l'environnement, gld se marque non « dumpable » sous Linux ; le garde refuse la lecture de `/proc/*/environ`.
- Synchronisation entre homes et copie de skills : les scripts gardent leur bit exécutable.
- Sécurité : une session ouverte par code de jumelage expire au plus tard avec la session émettrice et tombe avec elle (migration `auth.db` 0009, appliquée au démarrage).
- Sécurité : une source de marketplace vers la machine, un réseau privé ou le lien local est refusée.
- Sécurité (`GLD_RUN_AS`) : les écritures de la passerelle dans la config (journal, corbeilles, réglages, sauvegardes, fichiers de données, transcripts déplacés, images, skills) ne suivent plus un lien symbolique qui sort du dossier ; temporaires à nom aléatoire, mode posé sur le descripteur.
- Sécurité (`GLD_RUN_AS`) : les lectures de la passerelle (réglages, mémoire, transcripts, corbeilles, gardes de droits) ne suivent plus un lien symbolique posé par le compte cible hors du dossier de confiance.
- Connexion : un cookie de jeton périmé est effacé à son premier refus, au lieu d'épuiser les essais de l'adresse à chaque relevé de l'interface.
- File d'envoi : un message ne quitte la file qu'une fois l'envoi confirmé ; un envoi sans réponse s'affiche « envoi incertain » avec Renvoyer.
- Connexion : les échecs de second facteur se comptent par compte et par adresse (5, remis à zéro par une connexion réussie) ; le plafond du compte toutes adresses confondues passe à 15 et n'est jamais remis à zéro.
- Mobile et iPhone : copie dans le presse-papiers en HTTP sur le réseau local, app installée hors de l'indicateur d'accueil et de l'encoche, pas de zoom au focus des champs, exports fiables sur Safari, modales en feuille basse avec zone de sécurité, Entrée va à la ligne au clavier tactile, icône PWA opaque (manifeste avec `id` et `purposes`), menus sans chevauchement, icônes masquées sur les boutons texte.
- Interface : le bloc-notes d'un dossier s'ouvre par défaut, la description des tâches de fond est réservée aux lecteurs d'écran, l'écran brut s'affiche au-dessus de son bouton, les icônes de la barre latérale sont alignées, la phrase d'aide du carrousel disparaît, la zone de sécurité du bas n'ajoute plus de marge à la racine de l'application, l'état de question du terminal n'est signalé qu'à son changement, et l'échec d'un `fetch` ne laisse plus une vue en chargement ni une promesse rejetée sans traitement.
- Conversation : une session rouverte reste ancrée au bas, plus d'aimant vers la fin de la transcription, relecture finale au repos ; la file d'envoi se synchronise entre onglets (un seul la vide) et rejoue toute la transcription au lieu d'une queue de 512 Ko ; un message finissant par `@chemin` reçoit une espace pour que le menu de fichiers n'avale pas Entrée ; erreur 429/529 de nouveau reconnue ; une session de commande seule renvoie une liste vide.
- Extensions : erreur de chargement affichée au lieu d'un squelette infini, recherche de plugin limitée à la dernière requête, MCP et confiance du projet lus dans le `.claude.json` du home actif, état MCP par dossier avec cache des échecs, seuls les serveurs du `.mcp.json` du projet courant listés.
- Skills : les skills liés par lien symbolique sont listés, leur suppression est refusée, supprimer un skill contenant des liens ou dossiers vides garde `SKILL.md`.
- Notes : quitter la vue sans éditer ne supprime plus la note ; déplacer une note sur une clé existante fusionne les éléments (refusé au-delà de la taille maximale).
- Mémoire : un fichier de mémoire ou un extrait existant mais illisible n'est jamais écrasé, `setType` ne touche que le bloc `metadata`, nom et description lus dans le front matter parsé, le contrôle d'index ignore les URL externes, le contrôle de hook ne signale plus les chemins relatifs, la troncature du journal des fichiers chargés ne panique plus.
- Synchronisation entre homes : tout est validé et sauvegardé avant écriture, un dossier de sauvegarde par exécution ; commandes, sync et mémoire suivent une racine symlinkée hors `GLD_RUN_AS`.
- Divers : purge de corbeille qui vérifie les sessions vivantes avant de restaurer (et épargne la corbeille de sessions qui exige `exec`), un tampon tmux distinct par envoi (plus de collage croisé), le watcher IDE réabonne un dossier recréé, l'index de recherche est tenu par home, les titres longs passent à la ligne dans les dialogues, les notifications restent cliquables sous une modale, le relevé de mémoire ne remplace plus le fichier ouvert entre-temps.
- Droits : les brouillons de mémoire et de skill exigent `mem_read` en plus de leur droit d'écriture ; `mem_write` et `config_write` ne s'accordent pas sans `mem_read`.
- Sécurité : l'alerte de ban ne montre l'adresse qu'aux administrateurs, une adresse de bouclage IPv6 n'est plus bannie, les alertes sont relevées par curseur de ligne (aucun événement de la même seconde n'est manqué).
- Sécurité : les actions GitHub de la CI sont épinglées par SHA et le jeton de la CI est en lecture seule ; les skills `npx` refusent un `node_modules/skills` fourni par le projet (dans tous les dossiers parents) et vident `NODE_OPTIONS`.

## [0.4.7] - 2026-10-26

### Corrigé
- Sécurité : la chaîne Go passe à 1.26.12, qui corrige cinq vulnérabilités de la bibliothèque standard (net/http, httputil, mime/multipart) signalées par govulncheck.
- Tests : `TestPanneClaudeBloque` rétablit le cache de `claude agents` de production, sinon `/api` relançait chaque relevé (environ 5 s, au-delà du seuil de 4 s).
- Tests : le test de la poignée de l'éditeur attend que l'onglet `b.txt` soit actif avant de cliquer (course en CI).

## [0.4.6] - 2026-10-26

### Corrigé
- Sécurité : la chaîne Go passe à 1.26.12, qui corrige cinq vulnérabilités de la bibliothèque standard (net/http, httputil, mime/multipart) signalées par govulncheck.
- Windows : la compilation échouait sur `syscall.Stat_t` et `syscall.O_NOFOLLOW` dans la lecture des tâches de fond. Le contrôle de propriété passe par `ownedByMe` et `O_NOFOLLOW` devient une constante par plateforme (`fsflags_unix.go`, `fsflags_windows.go`).

## [0.4.5] - 2026-10-26

### Corrigé
- Sécurité : la chaîne Go passe à 1.26.12, qui corrige cinq vulnérabilités de la bibliothèque standard (net/http, httputil, mime/multipart) signalées par govulncheck.
- Sécurité : `dompurify` est forcé en 3.4.17 (`overrides`) ; la version 3.4.15 embarquée par `monaco-editor` avait une faille critique et un audit de dépendances échouait en CI.

## [0.4.4] - 2026-10-26

### Ajouté
- **Plugins** : un bouton « Plugins » dans la page Skills ouvre une fenêtre qui liste les plugins installés (toutes portées), les active ou les désactive, les met à jour et les désinstalle, et propose les plus installés des marketplaces avec recherche, pour l'utilisateur ou pour un projet (`GET /plugins`, `POST /plugin-act`, via `claude plugin`).
- **Marketplaces** : la même fenêtre liste les marketplaces configurés, en ajoute (dépôt `owner/repo` ou URL https, jamais un chemin local), les met à jour et les retire (`GET /marketplaces`, `POST /marketplace-act`). Lecture avec le droit de lecture, modifications avec le droit d'écriture de configuration.

### Modifié
- Les dossiers de « Projets » et de « Sessions locales » reprennent le style des sessions ouvertes : trait de guidage à gauche des enfants et lignes compactes (28 px, texte discret).

### Corrigé
- Sécurité : la chaîne Go passe à 1.26.12, qui corrige cinq vulnérabilités de la bibliothèque standard (net/http, httputil, mime/multipart) signalées par govulncheck.
- CI : trois faux positifs gitleaks (deux jetons de test, `argon2.IDKey`) sont ignorés par empreinte dans `.gitleaksignore`.

## [0.4.3] - 2026-10-26

### Ajouté
- **Lecteur, en-tête en deux colonnes** : à gauche le titre puis le dossier du projet (bouton), la date du dernier message, les sous-agents (bouton grisé s'il n'y en a pas) et l'état git ; à droite « Maintenir au chaud », l'état du cache (froid en bleu glace, chaud en minutes restantes), ouverte ou fermée, puis « Stats », « Nouvelle session » et le menu « … » (« Reprendre » et « Pré-Prompt » y sont).
- **Fenêtre Stats** : réunit les informations de la session (clic droit → Infos ouvre la même fenêtre), le cache et le maintien au chaud, la consommation, le dernier appel et la liste des sous-agents, dont chacun ouvre sa conversation.
- **Pré-Prompt** : chaque fichier chargé par Claude s'ouvre dans une fenêtre au-dessus de la liste (`GET /session-loaded-file`, limité aux fichiers que le hook a vus charger dans cette session, lecture bornée à 1 Mio).
- **Outils masqués** : une ligne repliée « N outils » remplace les appels masqués ; un clic relit et déplie ces messages (`GET /conv-tools`, 1 000 messages au plus). Le bouton « Outils masqués » passe au-dessus de la saisie, à côté de « debug » (grisé tant que la session n'est pas ouverte).
- **Session ouverte** : un bouton de mode (Maj+Tab) lit le mode de permission sur l'écran tmux et passe au suivant ; rangée de commandes réordonnée (modèle et effort à gauche, commandes, fermer, arrêter, envoyer à droite).
- **File d'attente** : annuler un message en file le remet dans la saisie.
- **Compactage** : un bandeau conseille de compacter au-dessus de la saisie quand le contexte dépasse 60 % de la fenêtre (1 M de tokens si le modèle porte `[1m]` ou si le contexte a dépassé 200 k, sinon 200 k).
- **Maintien au chaud** : une session au cache froid peut être réchauffée par un premier ping avant le maintien (explicite, le menu prévient du coût ; `reheat` sur `POST /keepwarm`).
- **Tâches de fond** : pastille « tâche de fond » et arrêt par `claude stop` depuis la liste et l'en-tête du lecteur ; message dédié sous la saisie ; maintien au chaud grisé.
- **Navigation du lecteur** : « Aller au début » apparaît dès qu'on défile, comme « Aller à la fin », et les deux sont relus à l'ouverture et quand le contenu change.

### Modifié
- Recherche : la bascule « Contenu » est dans le champ de recherche ; la barre latérale ne dépend plus de la recherche et les sessions groupées restent toujours trouvées.
- Le cœur de soutien passe en haut de la barre latérale ; le menu « … » de la vue projet est retiré ; cœur, compte et menu utilisateur restent sur la première ligne de l'en-tête sur petit écran.
- Toutes les actions « Reprendre » utilisent l'icône `refresh-ccw-dot` ; « Instructions » devient « Pré-Prompt » ; l'icône du maintien au chaud est le micro-ondes dans tous ses états.

### Supprimé
- **Étiquettes de session** : l'entrée « Étiquettes… », les pastilles `#étiquette`, le filtre `#prod` et le champ `tags` du magasin. Les étiquettes déjà enregistrées sont ignorées puis effacées à la prochaine sauvegarde du magasin.

### Corrigé
- Sécurité : la chaîne Go passe à 1.26.12, qui corrige cinq vulnérabilités de la bibliothèque standard (net/http, httputil, mime/multipart) signalées par govulncheck.
- Anneau de focus du bouton dossier rogné par la troncature ; première ligne de l'en-tête non alignée sur la croix de fermeture.
- Les routes `GET /conv-tools` et `GET /session-loaded-file` sont déclarées dans la table des droits (`sessions_read`).
- Build : avertissement `debugName` du groupe de découpage Monaco.

## [0.4.2] - 2026-10-24

### Ajouté
- **Recherche** : un champ de recherche dans chaque vue de sessions, par nom, et dans le contenu en mode avancé.
- **Configuration** : les options de Claude passent dans l'onglet Réglages ; l'onglet Interface réunit les raccourcis puis l'apparence (couleurs et raccourcis en sections).

### Modifié
- Barre latérale : les groupes de sessions s'affichent sous les dossiers d'un projet ; le bouton engrenage est retiré (les réglages sont dans la page Configuration).

### Corrigé
- Sécurité : la chaîne Go passe à 1.26.12, qui corrige cinq vulnérabilités de la bibliothèque standard (net/http, httputil, mime/multipart) signalées par govulncheck.
- La CI échouait sur `TestRightsRowCopy` : la migration des droits `fs_read`/`fs_write` de la 0.4.0 avait ajouté deux colonnes à `home_acl`, et le test insérait ses lignes par position sans voir l'échec de l'insertion. Le test nomme maintenant ses colonnes et vérifie l'insertion ; la détection d'une ligne de droits copiée vers un autre utilisateur ou un autre home est vérifiée pour de bon (aucun changement du code de production).

## [0.4.1] - 2026-10-24

### Ajouté
- **Sessions ouvertes** : la barre latérale liste les sessions ouvertes « froides » avec les chaudes ; un double clic ouvre le dossier de la session, et la fenêtre du lecteur gagne un bouton dossier.
- **Bloc-notes** : « tout sélectionner » et envoi des items vers une session fermée.
- **Réglages** : les réglages du dossier sont réunis dans la fenêtre des Réglages (ils ne sont plus dans l'en-tête de page).
- **Compte** : « Révoquer les autres sessions » ferme toutes les sessions de connexion du compte sauf la courante (`POST /auth/sessions/revoke-others`, réauthentification demandée, journalisé `session_revoke`).

### Corrigé
- Sécurité : la chaîne Go passe à 1.26.12, qui corrige cinq vulnérabilités de la bibliothèque standard (net/http, httputil, mime/multipart) signalées par govulncheck.
- Le menu de poussée n'affiche que le nom du remote, plus son adresse.
- La vérification de l'interface (`make check-ui`, règle ESLint `react-hooks/refs`) échouait sur `Conversation.tsx` : l'identifiant de la session lu par le gestionnaire de défilement est mis à jour dans un effet et non plus pendant le rendu. Aucun changement de comportement.

## [0.4.0] - 2026-10-24

### Ajouté
- **Multi-utilisateur (optionnel)** : comptes locaux créés par `gld user add --admin`, connexion par mot de passe plus second facteur obligatoire (TOTP, clés de sécurité WebAuthn, codes de secours), sessions à cookie et jeton CSRF. Sans compte, gld se comporte comme avant. Guide : `docs/auth.md`.
- **Droits par home** : neuf droits indépendants (`mem_read`, `mem_write`, `mem_sync`, `usage_read`, `sessions_read`, `config_write`, `exec`, `fs_read`, `fs_write`), refus par défaut de toute route non classée, snippets et restauration de skills réservés à `config_write` (jamais de contenu exécutable avec `mem_write`), interface et API d'administration (comptes, droits, journal, sessions). `exec` et `config_write` équivalent au compte système de gld.
- **Défense contre les essais répétés** : délai progressif, verrou de compte, suite d'échecs consécutifs (30 min au 10e, 24 h au 20e), limite du second facteur (qui bloque aussi le mot de passe du compte), plafond global, journal d'événements limité et purgé à 90 jours, adresse du client via `GLD_TRUSTED_PROXIES`.
- **Base signée** : seuls les secrets TOTP sont chiffrés ; les lignes sensibles (comptes, droits, facteurs, sessions) et le marqueur des comptes sont signés avec une clé dérivée de la clé maîtresse (`GLD_AUTH_KEY`, coffre-fort de l'OS ou `auth.key`). Une ligne altérée est refusée et signalée ; des comptes supprimés ferment le service (503) au lieu de rouvrir le mode ouvert (sauf base entièrement recréée : voir `docs/auth.md`).
- **Garde-fou des sessions** : règles de refus, hook et bac à sable injectés dans les sessions lancées par gld ; `gld auth managed-settings` génère le fichier à installer par root.
- **Espace de travail** (`/espace/<dossier>`) : arborescence chargée dossier par dossier avec marqueurs git, éditeur Monaco à onglets, enregistrement atomique avec détection de conflit (recharger, écraser, voir les différences), ouverture rapide `Ctrl+P` sur un index borné (20 000 entrées, profondeur 12, 5 s ; ignore les noms en `.`, `vendor`, `node_modules` et les liens), sources TypeScript du projet données à Monaco, rafraîchissement par `fsnotify` (repli en sondage), corbeille `.gld-trash/` ignorée par git, terminal branché sur une session Claude vivante du dossier. Deux droits, `fs_read` et `fs_write`, jamais accordés par défaut ; pas de liste de refus (`fs_read` lit `.env` et les clés) ; le home, la config Claude de chaque home et le dossier d'auth de gld sont refusés comme racine ; chaque écriture réussie, sur tout home, est journalisée (`ide_write`, sans contenu) dans les événements d'administration. `fs_write` n'implique pas `fs_read`. `GET /git-changes` renvoie aussi `prefix`. Nouvelles dépendances : `monaco-editor`, `github.com/fsnotify/fsnotify`. Guide : `docs/ide.md`.
- **Espace de travail, barres d'outils** : menu (Fichier, Édition, Rechercher, Affichage, Aller à, Terminal) avec raccourcis affichés et `Alt+lettre`, barre d'actions de l'éditeur (enregistrer, tout enregistrer, annuler, rétablir, rechercher, remplacer, aller à la ligne, palette, retour à la ligne, taille du texte), barre de l'arborescence (nouveau fichier et dossier à la racine, actualiser, tout replier, ouverture rapide, filtre sur les entrées chargées, corbeille avec restauration et purge), barre d'état (position, sélection, fins de ligne, langage, indentation, encodage, branche, surveillance, index, onglets modifiés). Une action impossible est désactivée avec sa raison, jamais masquée. Préférences d'affichage par navigateur (`gld.ide.view.*`). Zone terminal toujours visible avec son état (dont l'absence du droit `sessions_read`, nécessaire avec `exec` pour lister les sessions) ; repliée jusqu'à ce que l'utilisateur l'ouvre (l'attache peut réduire la fenêtre tmux de l'hôte), puis ouverte en lecture seule et sans voler le focus, choix mémorisé. Raccourcis affichés dans la langue de l'interface. Une page qui ne se charge pas (erreur de rendu, chunk introuvable) propose « Réessayer » sans recharger, en plus de « Recharger la page ». Aucun shell libre, aucune nouvelle route serveur. Le flux de surveillance du disque se reconnecte seul (5 s, 15 s, puis 30 s) et son état s'affiche ; il ne s'arrête plus en silence. Guide : `docs/ide.md`.
- **Poids** : Monaco et ses workers ajoutent ~13 Mo non compressés à `ui/dist` (dont ~7 Mo pour le worker TypeScript), chargés seulement à l'ouverture de l'espace de travail ; le bundle principal ne change pas, mais le binaire Go, qui embarque `ui/dist`, grossit d'autant.
- **Retour arrière** : la migration qui re-signe `home_acl` (droits `fs_read`/`fs_write`) rend chaque ligne de droits « altérée » pour un binaire plus ancien, qui refuse alors l'accès (le service reste fermé) ; revenir à une version antérieure exige de restaurer `auth.db`.
- **`GLD_RUN_AS` (expérimental)** : fait tourner claude, tmux et les gld enfants sous un autre compte système. Ce n'est pas encore une frontière de sécurité (voir `docs/auth.md`) ; exige `GLD_RUN_AS_EXPERIMENTAL=1` et root.
- **Build de l'interface** : Monaco est découpé en 8 morceaux d'environ 500 ko chargés avec l'éditeur (la limite d'avertissement de 700 ko est conservée) ; `ui/scripts/check-chunks.mjs`, lancé par `npm run build`, fait échouer la construction sur un cycle entre morceaux, un morceau trop gros (hors workers) ou un `app.js` qui n'est plus l'entrée, et le Makefile reconstruit l'interface quand le garde ou la configuration change. Un découpage naïf (`maxSize`) avait produit des morceaux qui s'importent mutuellement et une page blanche à l'ouverture d'un fichier : le garde l'attrape.
- **Lecteur de session** : la transcription s'aimante à la fin en descendant (à moins d'une demi-page de la fin, y compris à la réouverture), et la position de lecture est mémorisée par session à la réouverture de la fenêtre.
- **Bloc-notes** : notes en liste d'items cochables retirés une fois envoyés (y compris après l'envoi par nouvelle session), `Ctrl+Entrée` pour envoyer, état d'enregistrement par ligne ; navigation entre les onglets des questions de Claude. Fenêtre et semaine dans l'en-tête de la fiche Compte, spinner quand les chiffres sont périmés ; mémoire affichée en blocs.
- **Sidebar** : une icône de micro-ondes orange animée remplace le feu pour une session maintenue au chaud.
- **Erreurs amont** : les 429/529 et les nouvelles tentatives de Claude s'affichent dans la conversation.

### Corrigé
- Sécurité : la chaîne Go passe à 1.26.12, qui corrige cinq vulnérabilités de la bibliothèque standard (net/http, httputil, mime/multipart) signalées par govulncheck.
- `/rename` renomme la session au lieu d'être envoyé à Claude.
- Lecteur : les lignes d'activité ne sont plus collées au bas de la fenêtre de la transcription et la zone d'activité reprend le fond de la transcription ; l'aimant n'agit qu'en fin de défilement.
- Une page qui ne se charge pas (erreur de rendu, morceau de l'interface introuvable après une mise à jour) ne laisse plus un écran blanc : un message propose « Réessayer » ou « Recharger la page ».

## [0.3.1] - 2026-10-23

### Corrigé
- Sécurité : la chaîne Go passe à 1.26.12, qui corrige cinq vulnérabilités de la bibliothèque standard (net/http, httputil, mime/multipart) signalées par govulncheck.
- Go 1.26.10 minimum (au lieu de 1.26.0) : correctifs de la bibliothèque standard (`net/http`, dont GO-2026-6617, et `crypto/x509`) signalés par `govulncheck`.

## [0.3.0] - 2026-10-23

### Ajouté
- **Deux langues** (français, anglais) : interface, textes du serveur, ligne de commande, consignes des aides à Claude et 500 verbes d'attente par langue. La langue suit le réglage `language` de Claude ; liste déroulante dans Réglages, onglet Apparence.
- **Corbeille des sessions** : supprimer déplace la session dans la corbeille (bouton Annuler), restauration, suppression définitive et purge à 30 jours ; accessible depuis « Toutes les sessions ». Avertissement 24 h avant que Claude Code n'efface des sessions (`cleanupPeriodDays`).
- **Lecteur de session** : fiche d'infos au clic droit, sous-agents ouverts en modale (lecture seule), état git du dossier avec poussée, liste des fichiers modifiés dans une fenêtre, `@` pour mentionner une autre session, identifiant de la session copiable depuis le menu (à la place de la commande `claude --resume`).
- **Sessions ouvertes** : sélecteurs de modèle et d'effort avec le modèle en cours ; les messages écrits pendant que la session travaille ou pose une question partent dès qu'elle attend ; spinner pour une session qui travaille et « i » clignotant pour une question en attente.
- **Questions et autorisations de Claude** : récapitulatif et état des onglets des questions à onglets, commande ou diff affichés avec la demande d'autorisation, réponse au dialogue de confiance d'un dossier depuis l'interface.
- **Mode carrousel** sur les sessions en attente de réponse, menu contextuel sur les dossiers du cache chaud, cache chaud rangé par dossier, une session y remonte dès qu'un prompt lui est envoyé.
- **Dossiers** : ajout d'un dossier sans session pour y lancer un prompt, bouton Permissions sur les réglages du projet, prompt lancé dans le dossier choisi parmi ceux du projet.
- **Configuration** : choix de l'emplacement (utilisateur, projet, local) puis du dossier ; l'éditeur texte des permissions montre les différences et avertissements en direct et couvre les dossiers supplémentaires ; suggestions de règles tirées aussi des sous-commandes des commandes Bash composées.
- **Mobile** : lecteur compact calé sur le clavier virtuel, barre du lecteur sur une ligne avec commandes secondaires dans le menu « … », tiroir de navigation en dialogue Radix.
- 15 palettes de couleurs (Dracula, Nord, Solarized, Gruvbox, Monokai, Tokyo Night, One, Catppuccin, Ayu, Material, GitHub, Rosé Pine, Everforest, Kanagawa, Night Owl), avec couleurs d'état contrastées.
- Mémoire : sections repliables, repliées par défaut ; les blocs repliables gardent leur état.
- Dialogue Crédits et soutien (licence, bibliothèques, adresse XMR avec QR code).
- **Pousser** : dans la vue dossier, bouton « Pousser » (commits en avance ou branche sans amont) qui propose les remotes du dépôt ; jamais de `--force`, identifiants des URL masqués (y compris un jeton placé à la place du nom), amont posé à la première poussée.
- **Bloc-notes** par projet et par dossier, enregistré automatiquement (`gld-web-notes.json`) : le texte peut partir vers une nouvelle session ou vers une session ouverte dans tmux ; la note suit le projet quand on le renomme.
- **Snippets** dans le champ de nouvelle session de la vue dossier, comme dans la fenêtre de saisie.
- `GLD_WEB_TOKEN` est aussi exigé en écoute locale quand il est fixé (machine partagée entre plusieurs comptes).

### Modifié
- **Maintenir au chaud** ne concerne plus que les sessions ouvertes dans un terminal : un ping `claude -p` ne relit pas le cache du mode interactif (mesuré : 0 token lu, tout le contexte réécrit). Le bouton est grisé sur une session fermée, et le maintien s'arrête si la session est fermée. Le coût cumulé n'est plus affiché (non mesurable par le terminal).

### Corrigé
- Sécurité : la chaîne Go passe à 1.26.12, qui corrige cinq vulnérabilités de la bibliothèque standard (net/http, httputil, mime/multipart) signalées par govulncheck.
- Une modification non enregistrée (mémoire, skill, snippet, réglages JSON) n'est plus perdue : le navigateur demande confirmation avant de quitter, et le brouillon est retrouvé après un rechargement.
- Une aide de modèle qui échoue (brouillon, lint, skill) affiche la raison donnée par `claude`, plus seulement « exit status 1 ».
- Renommer : en cas d'échec, le dialogue reste ouvert avec la saisie ; après un dialogue ouvert depuis le menu d'une session, le focus revient sur sa ligne (ou sur la voisine après une suppression).
- Accessibilité : champ de saisie nommé, erreur JSON reliée au champ, titres de section et boutons « Nouvelle entrée » nommés par section dans Mémoire, « Fermer » au lieu de « Close ».
- Suppression : « 1 session supprimée » au lieu de « 1 supprimée(s), 0 vivante(s) épargnée(s) ».
- Un message démesuré (plusieurs dizaines de Mo) ne fige plus le lecteur : la page n'en donne que les 64 premiers Ko, et « Afficher la suite » charge les morceaux suivants (`GET /conv-text`).
- Écran étroit : le menu ⋯ du lecteur reste accessible à 375 px, Mémoire, Skills et Snippets n'affichent leurs deux panneaux qu'à partir de 1024 px (plus de défilement horizontal à 768 px), dates et compteurs ne débordent plus des lignes, les onglets de Configuration signalent qu'ils défilent.
- Fermer le lecteur rend le focus clavier à la ligne de la session ; les animations respectent `prefers-reduced-motion` ; sur écran tactile, cases à cocher et petits boutons d'icône reçoivent le doigt sur 24 px.
- Les entrées de la navigation latérale sont de vrais liens : clic du milieu ou Ctrl+clic ouvrent la vue dans un autre onglet.
- La recherche ne bloque plus une minute sur un mot fréquent dans un gros transcript : l'extrait n'est calculé que pour le meilleur message de chaque session.
- Au plus 2 appels à Claude d'aide (brouillons de mémoire, explication des permissions, titres, comptage de tokens) tournent à la fois : une rafale ne lance plus autant de processus et d'appels facturés que de clics.
- Enregistrer ou copier une mémoire vers un dossier de projet absent (ou « . ») est refusé, au lieu de créer un dossier parasite dans `projects/`.
- Les jetons d'accès (`GLD_WEB_TOKEN`, jeton des gld enfants) ne sont plus transmis à `claude`, à tmux ni aux onglets lancés : un `env` exécuté par Claude ne les écrit plus dans un transcript.
- Une session dont le maintien au chaud est arrêté pendant un passage n'est plus pinguée.
- Le terminal web s'ouvre dans un dossier de configuration secondaire (l'origine du WebSocket est vérifiée par la passerelle).
- La question de confiance d'un dossier n'est détectée que dans un panneau où tourne Claude Code, pas dans un `cat` ou un éditeur qui affiche le même texte.
- « Remplacer » un skill dans la synchronisation retire de la cible les fichiers absents de la source (ils vont dans la sauvegarde).
- Un `claude` qui ne répond plus (mise à jour, invite) ne fige plus la liste des sessions : `claude agents` est abandonné au bout de 10 s, les sessions ouvertes sont alors inconnues et les suppressions refusées.
- Un serveur tmux figé ne bloque plus la question de confiance ni l'envoi à une session : chaque appel à tmux est abandonné au bout de 10 s.
- Un dépôt git qui ne répond plus (montage réseau figé) ne bloque plus la liste des remotes : les lectures de git sont abandonnées au bout de 10 s.
- Synchronisation : deux listes de permissions qui ne diffèrent que par un doublon (`[a, b]` contre `[a, a]`) ne sont plus déclarées identiques.
- Dates et compteurs aux bornes : « il y a 1 heure » au lieu de « il y a 60 minutes », « 1 M » au lieu de « 1 000 k ».
- Avec `--listen`, un client qui envoie ses en-têtes au compte-gouttes est déconnecté au bout de 10 s (slowloris), avant même la vérification du jeton.
- Les fichiers réécrits par remplacement (réglages, `history.jsonl`, transcripts réassignés, groupes, onglets) sont écrits sur disque (`fsync`) avant de remplacer l'original : une coupure de courant ne peut plus laisser un fichier vide.
- La liste des fichiers en cours de modification affiche les chemins accentués ou avec guillemet tels quels, au lieu de l'échappement de git (`"\303\251t\303\251.txt"`).
- Le focus clavier, les titres de section (`h2`) et les infobulles des boutons d'icône sont conformes (Radix) ; les fenêtres ne s'élargissent plus au contenu sur petit écran ; la corbeille ne déborde plus.
- Un échec réseau ou un serveur injoignable est signalé au lieu de squelettes muets ; les erreurs de lecture ne se glissent plus dans le texte éditable.
- La conversation reste collée à sa fin quand la bande d'état change de hauteur, ne se vide plus quand la liste se relit sans elle, et une relecture lente ne la remplace plus par une version plus ancienne.
- Le carrousel ne parcourt que les sessions actives, écarte le cache froid et passe à la suivante quand la session affichée est supprimée ; après une suppression, le focus va à la session voisine.
- Dialogue de confiance d'un dossier : bonnes touches, curseur vérifié avant Entrée, seul le bloc d'options est lu.
- Les questions longues, à cases à cocher ou à onglets s'affichent en entier avec leur description.
- Le décompte des commandes pour les suggestions de règles est gardé 60 s ; le cache du tampon des transcripts et celui des textes de recherche sont bornés (1 s, 256 Mo) ; l'index de recherche ne relit pas un transcript modifié depuis moins de 30 s.
- Un `cleanupPeriodDays` très grand n'est plus ramené à 30 jours.
- Plus d'effet de bord sur les requêtes GET : l'expiration de la corbeille tourne en tâche de fond, l'actualisation du compte se fait par `POST /account-refresh`. Les mutations de sessions (suppression, corbeille, réassignation) sont sous verrou, la réassignation est atomique, et le démarrage d'un gld enfant ne bloque plus les autres.
- Un jeton fourni par `GLD_WEB_TOKEN` n'est plus imprimé sur stderr ; l'exploration des dossiers ne descend plus dans `/proc`, `/sys`, `/dev`, `/run`, `/mnt` ni `/media`.
- `/conv` sans `limit` rend des pages de 1000 messages ; l'export Markdown parcourt les pages jusqu'au bout.
- La page d'un projet est servie par le serveur (plus de 404 au rechargement), et les dossiers d'un projet ne sont plus répétés sous « Sessions locales ».

## [0.2.0] - 2026-10-22

### Ajouté
- **Projets** : ensembles nommés de dossiers de travail, au-dessus de l'arbre renommé « Sessions locales » ; un clic droit sur un dossier l'ajoute à un projet, un clic sur un projet réunit les sessions de ses dossiers.
- **État git** : navigation compacte (changements en attente avec l'icône git, nombre de sessions avec un robot jaune quand l'une est ouverte), dépôts sous un dossier de sessions en second niveau replié, et dans la vue dossier la branche, l'avance et le retard, et la liste des fichiers en cours de modification. Relu passivement toutes les 30 s.
- **Nouvelle session depuis la vue dossier** : champ de prompt avec choix du modèle et de l'effort.
- **Plusieurs dossiers de configuration Claude** (`CLAUDE_CONFIG_DIR`, compte pro et perso) : sélecteur en haut de la barre latérale, un gld enfant par dossier derrière une passerelle protégée par un jeton interne.
- **Onglet « Synchroniser »** : compare et copie réglages, règles de permission, `CLAUDE.md`, règles, commandes et skills d'un dossier de configuration à l'autre, élément par élément (fusionner ou remplacer), sans jamais copier de secrets et avec sauvegarde de ce qui est remplacé.
- **Maintenir au chaud** : un ping automatique garde le cache des prompts quand il reste moins de 5 minutes, avec plafond, bandeau de coût toujours visible et statistiques de la session en haut à droite.
- **Permissions** : explication de chaque règle par Haiku, édition de toutes les règles en texte avec vérification de la syntaxe, et serveurs MCP utilisés proposés en suggestion.
- **File d'attente** : les messages écrits pendant une réponse partent à la suite ; bouton « Interrompre » sur une session ouverte.
- Clic droit sur les sessions de la liste « Cache chaud ».
- Licence MIT.
- Préparation d'une architecture multi-fournisseurs : interface `Provider` et capacités, la session porte son fournisseur (Claude Code reste le seul).

### Modifié
- Le bouton des réglages est une roue crantée, en haut à droite du logo.
- La vue ne descend plus qu'à l'ouverture d'une session et à l'envoi d'un message, plus à chaque mise à jour.
- Le champ de saisie garde le focus après chaque message.

### Corrigé
- Sécurité : la chaîne Go passe à 1.26.12, qui corrige cinq vulnérabilités de la bibliothèque standard (net/http, httputil, mime/multipart) signalées par govulncheck.
- Le cache chaud se calcule depuis le dernier message de la session, plus depuis la date du fichier.
- Une session lancée depuis l'interface web tourne dans tmux, quel que soit l'émulateur, donc elle accepte des messages d'ici.
- Un message non délivré est remis en file ; brouillons et files sont gardés par session, même fenêtre fermée ou page rechargée.
- Le champ d'envoi à une session ouverte ne se verrouille plus, et l'envoi s'abandonne au bout de 20 s.
- Le composeur ne bascule plus vers l'envoi tmux pendant un tour lancé depuis le web.
- La conversation ne se redessine plus à chaque seconde, ce qui gênait la saisie.
- Barre de défilement parasite sur les onglets de configuration.
- `~/.claude` et `~` ne sont plus listés comme projets de configuration.
- Reprendre une session dit pourquoi rien ne s'ouvre (déjà ouverte, introuvable) au lieu de « 0 onglet lancé ».

## [0.1.3] - 2026-10-22

### Ajouté
- Questions du terminal prises en charge dans la conversation : confirmations risquées, choix simples ou multiples avec cases et validation, écran de relecture, approbation de plan, édition de fichier, réponse libre ; détection couverte par des tests sur captures réelles et bouton « Écran brut » pour déboguer.
- Quand la session attend, la question posée par Claude s'affiche dans le bandeau, et sa dernière phrase est citée sous l'état.
- Nouvelle session dans n'importe quel dossier.
- Entrée envoie le message, Maj+Entrée va à la ligne.
- Snippets : copie du contenu, de la commande ou du chemin au clic droit.

### Corrigé
- Sécurité : la chaîne Go passe à 1.26.12, qui corrige cinq vulnérabilités de la bibliothèque standard (net/http, httputil, mime/multipart) signalées par govulncheck.
- Les messages injectés par les skills ne s'affichent plus dans la conversation ni ne servent de titre.
- La sélection du menu des commandes slash suit les flèches du clavier.
- Les boutons de réponse attendent la mise à jour de l'écran avant un nouveau clic (plus de désynchronisation).
- Le message « en attente de lecture » a la même géométrie qu'un message réel (léger décalage au survol).
- Retrait de la phrase d'explication sous le champ de saisie.

## [0.1.2] - 2026-10-22

### Ajouté
- Terminal intégré à la session, ajusté à la zone et répercuté sur tmux, saisie active par défaut ; le mode visuel ou terminal est mémorisé dans le navigateur.
- « Renommer auto » au clic droit d'une session, et titre automatique proposé dans la fenêtre de renommage.
- Mémoire : changement du type d'une entrée au clic droit, correction automatique d'un front matter invalide depuis la santé de la mémoire.
- La fusion de mémoire passe par la fenêtre de saisie du prompt.

### Corrigé
- Sécurité : la chaîne Go passe à 1.26.12, qui corrige cinq vulnérabilités de la bibliothèque standard (net/http, httputil, mime/multipart) signalées par govulncheck.
- Confirmations risquées détectées ; réponse libre aux options « Type something » et « Chat about this ».
- La vue ne défile plus d'elle-même quand Claude attend une réponse.
- La fusion de mémoire globale démarre dans `~/.claude` et non dans `~`.
- La fenêtre des instructions chargées ne déborde plus.

## [0.1.1] - 2026-10-22

### Ajouté
- Captures d'écran dans le README, avec un jeu de données fictif pour les refaire.

### Corrigé
- Sécurité : la chaîne Go passe à 1.26.12, qui corrige cinq vulnérabilités de la bibliothèque standard (net/http, httputil, mime/multipart) signalées par govulncheck.
- Le dernier outil appelé n'est plus affiché quand la session attend un message.
- Le terminal web tient 70 minutes sans saisie, au-delà du cache de prompt.
- Le rafraîchissement des limites du compte ne provoque plus de course ni de journal égaré.

## [0.1.0] - 2026-10-22

Première version : `gld`, interface web locale pour parcourir, piloter et configurer ses sessions Claude Code.

### Ajouté

**Sessions et conversations**
- Arbre des projets, lecteur de conversation en grand format, rendu Markdown, groupes, favoris, corbeille.
- Recherche plein texte indexée, tokens par session, étiquettes.
- Nouvelle session (y compris depuis une session, dans le même projet), déplacement, suppression, nettoyage.
- Chat dans le lecteur, choix du modèle et de l'effort par prompt, images collées et affichées.
- Résumé de `/compact` affiché en carte ; messages en attente de lecture visibles sous la transcription.
- Transcription qui ne saute plus à la fin d'elle-même, bouton « Aller à la fin ».

**Sessions en direct (tmux)**
- État en direct, sous-agents, dernier outil appelé, contexte et tokens, modale de statistiques.
- Envoi de messages à une session ouverte, fermeture depuis le web, réponses aux dialogues du terminal.
- Menu `/` : commandes de Claude Code, de plugins, de skills et personnelles.
- Les sessions lancées depuis le web s'ouvrent dans un terminal de la machine, avec tmux.
- Terminal intégré (xterm), désactivé par défaut, en lecture seule jusqu'à la prise de main.
- Verbes de réflexion variés (réglage `spinnerVerbs` repris), notification d'attente.
- Suivi des processus sous Linux, Windows et macOS.

**Mémoire et règles**
- Mémoires de projet : liste, édition (menu contextuel ou clic), aperçu Markdown, tri, création.
- Rédaction et amélioration par Haiku, consolidation dans `CLAUDE.md`, analyse des doublons et contradictions.
- Décompte des tokens, instructions réellement chargées par session.

**Configuration de Claude Code**
- Page dédiée : précédence, santé, hooks, MCP, permissions, réglages, sauvegardes.
- Permissions : édition, tri, transfert projet → global, import/export, dossiers supplémentaires.
- Éditeur JSON brut des réglages, avec validation, aperçu et sauvegarde.
- Skills (personnels, de projet, de plugins) avec origine et filtre ; réglages et hooks par projet.

**Compte et interface**
- Fenêtre du compte : limites rafraîchies automatiquement, graphique d'activité.
- Interface adaptée au mobile (menu en tiroir, pages liste/détail).
- Vues chargées à la demande ; écoute hors localhost possible.

**Distribution**
- Binaire unique (interface embarquée), commandes `gld`, `gld-web` et `gld-matin`.
- CI GitHub et binaires de release multi-arch (Linux, macOS, Windows) avec `SHA256SUMS`.

### Sécurité
- Écritures de réglages sérialisées, sans lien symbolique, fichiers de données en `0600`.
- Terminal intégré désactivé par défaut ; lecture bornée des fichiers de commandes.
- Refus d'agir quand les sessions ouvertes sont indéterminées.

[Non publié]: https://github.com/54tor/glaude-code/compare/v0.27.0...HEAD
[0.27.0]: https://github.com/54tor/glaude-code/compare/v0.26.0...v0.27.0
[0.26.0]: https://github.com/54tor/glaude-code/compare/v0.25.2...v0.26.0
[0.25.2]: https://github.com/54tor/glaude-code/compare/v0.25.1...v0.25.2
[0.25.1]: https://github.com/54tor/glaude-code/compare/v0.25.0...v0.25.1
[0.25.0]: https://github.com/54tor/glaude-code/compare/v0.24.2...v0.25.0
[0.24.2]: https://github.com/54tor/glaude-code/compare/v0.24.1...v0.24.2
[0.24.1]: https://github.com/54tor/glaude-code/compare/v0.24.0...v0.24.1
[0.24.0]: https://github.com/54tor/glaude-code/compare/v0.23.0...v0.24.0
[0.23.0]: https://github.com/54tor/glaude-code/compare/v0.22.0...v0.23.0
[0.22.0]: https://github.com/54tor/glaude-code/compare/v0.21.0...v0.22.0
[0.21.0]: https://github.com/54tor/glaude-code/compare/v0.20.0...v0.21.0
[0.20.0]: https://github.com/54tor/glaude-code/compare/v0.19.0...v0.20.0
[0.19.0]: https://github.com/54tor/glaude-code/compare/v0.18.1...v0.19.0
[0.18.1]: https://github.com/54tor/glaude-code/compare/v0.18.0...v0.18.1
[0.18.0]: https://github.com/54tor/glaude-code/compare/v0.17.0...v0.18.0
[0.17.0]: https://github.com/54tor/glaude-code/compare/v0.16.0...v0.17.0
[0.16.0]: https://github.com/54tor/glaude-code/compare/v0.15.1...v0.16.0
[0.15.1]: https://github.com/54tor/glaude-code/compare/v0.15.0...v0.15.1
[0.15.0]: https://github.com/54tor/glaude-code/compare/v0.14.0...v0.15.0
[0.14.0]: https://github.com/54tor/glaude-code/compare/v0.13.0...v0.14.0
[0.13.0]: https://github.com/54tor/glaude-code/compare/v0.12.0...v0.13.0
[0.12.0]: https://github.com/54tor/glaude-code/compare/v0.11.0...v0.12.0
[0.11.0]: https://github.com/54tor/glaude-code/compare/v0.10.2...v0.11.0
[0.10.2]: https://github.com/54tor/glaude-code/compare/v0.10.1...v0.10.2
[0.10.1]: https://github.com/54tor/glaude-code/compare/v0.10.0...v0.10.1
[0.10.0]: https://github.com/54tor/glaude-code/compare/v0.9.2...v0.10.0
[0.9.2]: https://github.com/54tor/glaude-code/compare/v0.9.1...v0.9.2
[0.9.1]: https://github.com/54tor/glaude-code/compare/v0.9.0...v0.9.1
[0.9.0]: https://github.com/54tor/glaude-code/compare/v0.8.0...v0.9.0
[0.8.0]: https://github.com/54tor/glaude-code/compare/v0.7.1...v0.8.0
[0.7.1]: https://github.com/54tor/glaude-code/compare/v0.7.0...v0.7.1
[0.7.0]: https://github.com/54tor/glaude-code/compare/v0.6.3...v0.7.0
[0.6.3]: https://github.com/54tor/glaude-code/compare/v0.6.2...v0.6.3
[0.6.2]: https://github.com/54tor/glaude-code/compare/v0.6.1...v0.6.2
[0.6.1]: https://github.com/54tor/glaude-code/compare/v0.6.0...v0.6.1
[0.6.0]: https://github.com/54tor/glaude-code/compare/v0.5.0...v0.6.0
[0.5.0]: https://github.com/54tor/glaude-code/compare/v0.4.7...v0.5.0
[0.4.7]: https://github.com/54tor/glaude-code/compare/v0.4.6...v0.4.7
[0.4.6]: https://github.com/54tor/glaude-code/compare/v0.4.5...v0.4.6
[0.4.5]: https://github.com/54tor/glaude-code/compare/v0.4.4...v0.4.5
[0.4.4]: https://github.com/54tor/glaude-code/compare/v0.4.3...v0.4.4
[0.4.3]: https://github.com/54tor/glaude-code/compare/v0.4.2...v0.4.3
[0.4.2]: https://github.com/54tor/glaude-code/compare/v0.4.1...v0.4.2
[0.4.1]: https://github.com/54tor/glaude-code/compare/v0.4.0...v0.4.1
[0.4.0]: https://github.com/54tor/glaude-code/compare/v0.3.1...v0.4.0
[0.3.1]: https://github.com/54tor/glaude-code/compare/v0.3.0...v0.3.1
[0.3.0]: https://github.com/54tor/glaude-code/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/54tor/glaude-code/compare/v0.1.3...v0.2.0
[0.1.3]: https://github.com/54tor/glaude-code/compare/v0.1.2...v0.1.3
[0.1.2]: https://github.com/54tor/glaude-code/compare/v0.1.1...v0.1.2
[0.1.1]: https://github.com/54tor/glaude-code/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/54tor/glaude-code/releases/tag/v0.1.0
