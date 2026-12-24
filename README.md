<p align="center"><img src="docs/logo.png" alt="Glaude Code" width="120"></p>

# Glaude Code

**Le poste de pilotage web de Claude Code** : retrouvez, relisez et reprenez vos sessions, pilotez-les depuis votre
navigateur ou votre téléphone, partagez-les avec un collègue, et gardez la main sur votre mémoire, vos règles, vos skills
et vos réglages. Tout reste sur votre machine : Glaude Code lit simplement le dossier `~/.claude`.

<p align="center">
  <img src="docs/screenshots/bureau-sessions.png" alt="Toutes les sessions, rangées par date et par projet" width="49%">
  <img src="docs/screenshots/bureau-conversation.png" alt="Relecture d'une session avec ses outils repliés et la zone de réponse" width="49%">
</p>
<p align="center">
  <img src="docs/screenshots/mobile-sessions.png" alt="La liste des sessions sur téléphone" width="22%">
  <img src="docs/screenshots/mobile-conversation.png" alt="Une session sur téléphone" width="22%">
  <img src="docs/screenshots/mobile-permissions.png" alt="Les permissions de Claude Code sur téléphone" width="22%">
</p>

Autres écrans : [permissions](docs/screenshots/bureau-permissions.png), [mémoire](docs/screenshots/bureau-memoire.png),
[extensions](docs/screenshots/bureau-extensions.png), [teams](docs/screenshots/bureau-equipes.png),
[thème sombre](docs/screenshots/bureau-sombre.png).

## Glaude Code face à la CLI et à Claude.ai (Remote Control, web, mobile)

| Besoin | CLI seule | Claude.ai (Remote Control, appli mobile, web) | Glaude Code |
|---|---|---|---|
| Piloter une session depuis le téléphone ou un autre poste | Non | Oui, mais compte claude.ai obligatoire (Pro, Max, Team, Enterprise ; pas de clé API, ni Bedrock ni Vertex) et transcript stocké chez Anthropic pendant la connexion | Oui, en direct vers votre machine : aucun compte claude.ai requis, application installable, rien ne transite par un tiers |
| Plusieurs sessions pilotées | Un terminal chacune | Une session distante par process (le mode serveur en gère plusieurs) ; le terminal local doit rester ouvert | Toutes vos sessions dans une seule page, ouvertes ou non |
| Accès aux sessions | Liste plate (`--resume`) | Liste dans la barre latérale, archivage ; pas de recherche plein texte documentée | Sessions rangées par projet, recherche dans les conversations, point vert sur celles qui tournent, cache chaud signalé |
| Redémarrage de la machine | Sessions perdues de vue | Le process s'arrête avec la machine ; reprise par `--continue` dans les 4 heures environ | Sessions ouvertes notées toutes les 2 minutes, **Tout rouvrir** en un clic |
| Montrer une session à quelqu'un | Copier-coller | Pas de partage en Remote Control ; lien en session cloud (privé, équipe ou public), instantané sans mise à jour en direct | **Lien d'invitation** à usage unique, suivi en direct, lecture seule ou écriture, révocable, file d'envoi, jusqu'à 10 invités par session |
| Mémoire, règles, `CLAUDE.md` | Fichiers à la main | Pas d'édition documentée | Page Mémoire : tokens coûtés par fichier, liens cassés, doublons, contradictions, corbeille, export/import |
| Skills, snippets, permissions, réglages | `settings.json` à la main | `/config clé=valeur` | Interface dédiée : cases à cocher, aperçu du changement, sauvegarde avant chaque écriture, skills et snippets |
| Relire et corriger le code | Éditeur externe | Vue des changements avec commentaires par ligne (cloud) ; pas d'édition manuelle | Espace de travail : arborescence git, éditeur Monaco, enregistrement, terminal lecture seule ; revue des changements d'une session avec commentaires par ligne |
| Coûts et quotas | `/usage` | `/usage` depuis le mobile et le web | Limites d'usage, consommation sur 14 jours, coût d'un envoi sur session froide annoncé |
| Équipe | Un utilisateur | Activation par un propriétaire d'organisation, appareils de confiance ; pas de droits par projet | Multi-utilisateur : neuf droits indépendants par compte et par home Claude (mémoire, sessions, chat, réglages, fichiers…), mot de passe et second facteur obligatoire (TOTP ou clé de sécurité) |
| Où vivent vos données | Chez vous | Transcript sur les serveurs Anthropic pendant la connexion | Chez vous : Glaude Code lit `~/.claude` |

Sources de la colonne Claude.ai : documentation officielle (code.claude.com/docs : Remote Control, Claude Code on the web, application mobile), consultée le 31 octobre 2026.

## Pour qui ?

Pour vous si vous utilisez Claude Code tous les jours et que :

- vous ne retrouvez plus « la session d'hier où on avait réglé ce bug » ;
- vous avez dix onglets de terminal ouverts et redémarrer la machine vous fait peur ;
- votre mémoire et vos règles ont grossi sans que vous sachiez ce qui est vraiment chargé, ni combien ça coûte en contexte ;
- vous voulez suivre ou relancer une session depuis votre téléphone, ou la montrer à quelqu'un ;
- vous préférez cocher une case plutôt que d'éditer `settings.json` à la main.

## Installation

### Sans compiler (binaire de la release)

Téléchargez le binaire de votre système sur [la dernière release](https://github.com/54tor/glaude-code/releases/latest) : `gld-linux-amd64`, `gld-linux-arm64`, `gld-darwin-arm64`, `gld-darwin-amd64`, `gld-windows-amd64.exe`… (liste complète et `SHA256SUMS` sur la page). Il embarque l'interface : ni Go, ni Node.js, ni `make`. Seul Claude Code doit déjà être installé.

```sh
curl -LO https://github.com/54tor/glaude-code/releases/latest/download/gld-linux-amd64
curl -LO https://github.com/54tor/glaude-code/releases/latest/download/SHA256SUMS
gh attestation verify gld-linux-amd64 --repo 54tor/glaude-code
sha256sum --ignore-missing -c SHA256SUMS
chmod +x gld-linux-amd64 && mv gld-linux-amd64 ~/.local/bin/gld
gld --version
```

### Debian 13

Le paquet `gld-wrapper_<version>_all.deb` de [la dernière release](https://github.com/54tor/glaude-code/releases/latest) installe la commande `gld` :

```sh
sudo apt install ./gld-wrapper_*_all.deb
gld
```

Au démarrage du serveur, elle télécharge la dernière release dans `~/.local/share/gld-wrapper/`, la contrôle avec `SHA256SUMS` et la remplace si elle a changé ; sans réseau, la version en place est lancée. `SHA256SUMS` détecte un téléchargement corrompu, pas une release compromise : pour vérifier l'attestation de provenance, utilisez le binaire ci-dessus. Claude Code s'installe à part.

### Docker

`compose.yaml` construit gld depuis les sources, avec Claude Code et tmux, sur Debian (profil `debian`) ou Alpine (profil `alpine`). Claude Code doit avoir été lancé au moins une fois sur la machine.

```sh
docker compose --profile debian up -d --build
docker compose --profile debian logs
```

Le journal donne l'adresse ; ouvrez **http://127.0.0.1:8799** et saisissez le jeton. Fixez-le avec `GLD_WEB_TOKEN`, sinon il est généré et conservé dans `~/.config/gld/web.token`. Le port n'est publié que sur la machine ; si un `gld` y tourne déjà en 8799, choisissez-en un autre avec `GLD_WEB_PORT`.

> **Tout votre dossier personnel est monté** : Claude dans le conteneur lit et écrit vos fichiers, clés SSH comprises. Les projets rangés ailleurs sont à ajouter dans `volumes`.

gld et Claude tournent sous le propriétaire de votre dossier personnel.

**Ajouter des dépendances**, sans reconstruire l'image : créez dans `docker/deps/` `packages.apt` ou `packages.apk` (un paquet par ligne, `#` pour commenter) et, au besoin, `setup.sh`. Ils sont exécutés **en root** au démarrage du conteneur (`docker compose restart`), avec `HOME=/root`. Écrivez votre version ailleurs, installez-la au nom de root, puis relisez la copie avant de redémarrer :

```sh
sudo install -m 644 mon-setup.sh docker/deps/setup.sh
cat docker/deps/setup.sh
```

Un fichier modifiable par un autre compte est refusé et le conteneur ne démarre pas : si ce dépôt est dans votre dossier personnel, Claude dans le conteneur pourrait l'écrire et obtenir root. Pour la même raison, `setup.sh` ne doit exécuter aucun autre fichier de votre dossier personnel.

Limites :

- un redémarrage ou un arrêt du conteneur **coupe toutes les sessions Claude** en cours ;
- les sessions tmux de la machine sont invisibles depuis le conteneur, et inversement : reprendre ici une session ouverte sur la machine la lance en double ;
- `~/.claude` est partagé : les hooks et serveurs MCP qui appellent des outils de la machine doivent les trouver dans le conteneur ;
- les paquets sont réinstallés à chaque recréation du conteneur, avec accès au réseau.

### Depuis les sources

Il faut [Go](https://go.dev/dl/) 1.25 ou plus récent, [Node.js](https://nodejs.org/) et Claude Code déjà installé.

```sh
git clone <adresse-du-dépôt> glaude-code
cd glaude-code
make install
```

La commande `gld` est installée dans `~/.local/bin` (ce dossier doit être dans votre `PATH`).

## Démarrer

```sh
gld
```

Puis ouvrez **http://127.0.0.1:8799** dans votre navigateur. C'est tout.

## Ce que vous pouvez faire

### Retrouver et reprendre une session

- La page d'accueil montre vos sessions des 7 derniers jours, rangées par projet. Un **point vert** signale celles qui
  sont ouvertes en ce moment.
- Une session ouverte porte son état : en cours, « attend » votre message, ou « shell de fond » quand son tour est fini
  mais qu'une commande lancée en arrière-plan tourne encore.
- La **recherche** (touche `/`) fouille les titres et le texte des conversations.
- Cliquez sur une session pour la **relire** en entier, puis **Reprendre** pour la rouvrir dans un terminal, avec un
  message de départ si vous voulez.
- Renommez, exportez en Markdown, déplacez ou supprimez une ou plusieurs sessions (clic droit, ou Maj+clic pour en
  sélectionner une série).
- La vue **En cours et cache chaud** montre les sessions actives depuis moins d'une heure : les reprendre maintenant
  coûte moins cher.

### Écrire à une session sans ouvrir de terminal

Le bouton **Changements** du lecteur ouvre la revue de la session : le diff git de son dépôt, comparé au remote, à
l'état non commité ou à un commit choisi. Un filtre, coché par défaut, garde les fichiers que la session ou ses
sous-agents ont édités ; ce qu'une commande Bash a modifié n'est pas attribué, décochez-le pour tout voir. Commentez une
ligne, puis **Envoyer la revue** : le texte arrive dans le champ de message, vous le relisez et l'envoyez. Les
commentaires en attente sont gardés sur le serveur : une revue commencée sur un poste se termine sur un autre. Les
sous-modules ne sont pas montrés, et les filtres git (git-lfs, par exemple) sont désactivés pendant la lecture. Seuls
un dépôt classique (`.git` dans le dossier) et ses worktrees liés sont revus.

L'état git affiché à côté des dossiers est lu avec la même prudence : filtres désactivés et contenu des sous-modules
ignoré. Un fichier git-lfs intact, mais dont la date a changé, peut donc y apparaître « modifié ».

Un clic droit sur un message du lecteur propose « Bifurquer d'ici » : gld crée une copie de la session arrêtée à ce
message et l'ouvre, sans toucher à l'originale, même ouverte. La copie se reprend comme toute session fermée ; son en-tête
renvoie à la session d'origine. Les fichiers modifiés par Claude après ce message ne sont pas restaurés.

Depuis le lecteur, tapez un message : Claude répond dans la page. Si la session tourne déjà dans un terminal tmux, le
bouton **Envoyer à la session** écrit directement dedans, et vous voyez en direct ce que Claude fait.

> Chaque message envoyé ainsi recharge tout le contexte : comptez environ 1 à 2 $ par message sur une session froide.

Quand Claude pose une question à choix, la page affiche toutes ses questions dans une carte : cochez, écrivez une autre
réponse si besoin, puis **Valider** envoie tout d'un coup et gld vérifie la réponse que Claude a enregistrée. Cette carte
s'appuie sur les hooks de suivi (Réglages > Claude) ; sans eux, la carte reprend le dialogue du terminal option par option.

Un message part tout de suite, même pendant que Claude travaille. Le menu du bouton d'envoi propose **Envoyer en
interrompant** (la réponse en cours s'arrête) et la case **Attendre le repos**, mémorisée par session, qui n'envoie
qu'au moment où Claude attend. Une question en attente met toujours le message en file. Le bouton **Arrière-plan**
envoie Ctrl+B à la session tmux pour passer la tâche en cours en arrière-plan.

### Partager une session avec un collègue

- Ouvrez le menu de la session (**…**) et choisissez **Partager…**, puis **Inviter quelqu'un** (nom facultatif, « Invité
  N » sinon). Le lien se copie et se colle dans la messagerie. Une session peut avoir **jusqu'à 10 invitations**, chacune
  avec son propre lien, son nom, son mode (lecture seule à la création, écriture à donner ensuite) et sa révocation ;
  **Régénérer le lien** rend l'ancien inutilisable sans toucher aux autres invités.
- Chaque lien est **à usage unique** : le premier qui l'ouvre et appuie sur le bouton le réserve. Tout autre navigateur
  ou appareil est refusé.
- Le bouton **Invitations** de l'en-tête (visible dès qu'un partage existe) ouvre l'overlay de toutes les invitations :
  état de chacune (connecté, absent depuis…, lien non utilisé), mode, lien, révocation, et les **messages d'invités en
  attente**, que vous pouvez retirer. La pastille compte les invités connectés et les messages en attente, sans
  notification. Un message d'invité attend que la session soit ouverte, au repos et sans question affichée.
- L'invité voit toute la conversation, y compris les sorties d'outils et des tâches de fond, et la suit en direct. Il
  peut écrire dans la **file d'envoi** : gld transmet ses messages quand la session est au repos et qu'aucune question
  n'est affichée à l'écran. Ils arrivent dans la session précédés de `[Invité <nom>]`. Il ne peut ni répondre aux demandes de
  permission, ni ouvrir de documents, ni voir vos autres sessions, ni lire les fichiers de configuration (`.json`, `.yaml`,
  `.toml`, `.ini`, `.xml`…). Il peut citer des fichiers du projet avec `@`. Dans ce qu'il lit, les chemins absolus de
  votre machine, le nom de votre compte Claude et votre identité git sont masqués ; sa ligne d'activité n'indique que
  l'outil en cours.
- Une session lancée sans demandes de permission (acceptation automatique, bypass) exécute les messages de l'invité
  directement : ne la partagez qu'avec quelqu'un de confiance.
- Par invité, vous pouvez **passer en lecture seule** (il ne peut plus écrire et ses messages encore en file sont
  supprimés, sauf celui en cours d'envoi ; il peut toujours retirer les siens), **redonner l'écriture** ou **révoquer** :
  il perd l'accès immédiatement et ses messages en file sont supprimés. **Mettre fin au partage** les révoque tous.
- Un navigateur peut rejoindre **plusieurs sessions partagées** (une invitation par session et par navigateur) : `/guest` les
  liste (et redirige s'il n'y en a qu'une), un menu **Autres sessions partagées** de la vue invité permet de passer de
  l'une à l'autre.
- L'invité voit le **titre** de la session : il est repris tel quel du titre de la session et donc divulgué à
  l'invité. Renommez la session avant de partager si besoin.
- La file d'envoi vit sur le serveur, pour toutes les sessions : elle survit à la fermeture de l'onglet. Un
  message en cours d'envoi au moment d'un redémarrage de gld apparaît **incertain** et n'est jamais renvoyé
  automatiquement ; vous pouvez le relancer depuis la file. Limites : 50 messages par session, 32 Ko par message,
  10 ajouts par minute par invitation.
- Limites à connaître :
  - Sans HTTPS, le cookie de l'invité n'est pas marqué `Secure` : utilisez une adresse HTTPS si vous exposez gld.
  - Le cookie de l'invité dure 30 jours. Après **Quitter**, le lien est consommé : régénérez-en un.
  - Si vous ouvrez votre propre lien avec un accès hôte (jeton, appareil jumelé, compte ayant le droit `exec` sur ce
    home), gld le refuse sans le consommer ; testez-le dans une fenêtre privée. En mode local ouvert sans jeton, ouvrir
    votre propre lien le consomme (ce navigateur reçoit un cookie d'invité) mais ne verrouille pas votre interface
    d'hôte : les pages sans l'en-tête de partage restent servies comme des requêtes d'hôte.
  - gld ne crée aucun tunnel : le collègue doit déjà atteindre gld (`--listen`, reverse proxy ou VPN).
  - Pour essayer le partage sans rien configurer, un tunnel rapide
    [trycloudflare](https://try.cloudflare.com/) (sans compte) suffit : `cloudflared tunnel --url http://127.0.0.1:8799`
    affiche une adresse `https://….trycloudflare.com`, à donner aussi à gld (`--public-url`) pour que les liens
    d'invitation la reprennent. L'adresse change à chaque lancement (les liens déjà envoyés cessent de marcher) et tout
    gld devient joignable depuis Internet : activez d'abord un jeton ou les comptes, et arrêtez le tunnel après le test.
    Cette piste est un essai, pas une installation : elle n'a pas été validée avec gld.
  - Fonctionne en mode local sans jeton, en mode jeton (un utilisateur) et en mode multi-utilisateur.

### Ne rien perdre au redémarrage

Glaude Code note toutes les 2 minutes les sessions ouvertes. Après un redémarrage, **Tout rouvrir** les relance, chacune
dans son onglet.

### Ranger la mémoire et les règles

La page **Mémoire** regroupe vos `CLAUDE.md`, vos règles et la mémoire de chaque projet :

- lire, modifier, déplacer, copier, désactiver une règle sans la supprimer ;
- voir **combien de tokens** chaque fichier ajoute à chaque session ;
- l'onglet **Santé** repère les liens cassés, les index trop longs, les doublons et les contradictions ;
- demander à Claude (modèle Haiku, quelques dixièmes de centime) de réécrire ou de fusionner des entrées ;
- **exporter** une entrée, une sélection ou toutes les entrées de mémoire des projets dans un fichier JSON, et l'**importer** chez quelqu'un d'autre : le destinataire choisit le projet qui reçoit chaque groupe, coche les entrées et tranche chaque conflit de nom (ignorer, remplacer, garder les deux).

Rien n'est perdu : tout fichier supprimé ou remplacé passe d'abord par une **corbeille** d'où il se restaure en un clic.

### Gérer skills, commandes et réglages

- **Skills** : lire, créer, modifier, copier vers un projet ; la liste signale les skills mal décrits.
- **npx skills** : les skills posés par `npx skills` sont reconnus (source, lien ou copie, mise à jour disponible) ; on peut en chercher, installer, mettre à jour et retirer depuis la page Skills. Chaque action affiche la commande exacte avant de la lancer ; elle exige `config_write`.
- **Snippets** : vos commandes `/nom` de Claude Code, à créer, modifier, importer ou exporter, et à insérer dans un message.
- **Configuration** : permissions, réglages et dossiers supplémentaires de Claude Code, en listes et cases à cocher.
  Chaque modification montre ce qui change avant d'être écrite, et une sauvegarde est faite à chaque fois.
- **Compte** (en haut à droite) : vos limites d'usage et votre consommation des 14 derniers jours.

### Espace de travail

Le bouton **Espace de travail** de la vue dossier ouvre le dossier dans le navigateur : arborescence avec marqueurs
git, éditeur à onglets (Monaco, le moteur de VS Code, servi par gld sans CDN), `Ctrl+S` pour enregistrer, `Ctrl+P`
pour ouvrir un fichier par son nom, et un bandeau qui demande quoi faire quand l'agent a modifié le fichier entre-temps
(recharger, écraser, comparer). Un menu (Fichier, Édition, Rechercher, Affichage, Aller à, Terminal), une barre d'actions
de l'éditeur, une barre d'outils de l'arborescence (filtre, corbeille avec restauration et purge) et une barre d'état
(curseur, fins de ligne, branche, état de la surveillance) donnent accès à tout sans connaître les raccourcis.
Supprimer envoie dans une corbeille `.gld-trash/` ignorée par git. gld ne propose volontairement aucun shell : la zone
terminal, toujours visible, s'attache en lecture seule à une session Claude vivante du dossier (`GLD_WEB_TERMINAL=1`),
seulement après que vous l'avez ouverte une première fois.

En multi-utilisateur, il faut les droits `fs_read` (lire) et `fs_write` (écrire), plus `exec` et `sessions_read` pour le terminal ; aucun
n'est donné par défaut. Il n'y a pas de liste de fichiers interdits : `fs_read` lit aussi `.env` et les clés. Routes,
limites et sécurité : [docs/ide.md](docs/ide.md).

### Sur téléphone

La page s'adapte aux petits écrans : le menu passe dans le bouton ☰.

**Notifications push** : le bouton 🔔 en bas de la barre latérale, à droite de la version, active, pour cet appareil, une notification quand une session pose une
question ou une demande d'autorisation, et quand elle attend votre message. Les deux types se règlent séparément. Elles arrivent
application fermée : il faut une page servie en HTTPS avec un certificat auquel l'appareil fait confiance (voir plus bas), et sur
iPhone l'application ajoutée à l'écran d'accueil. En mode multi-utilisateur, chaque abonné ne reçoit que les sessions des dossiers
où il a le droit de lecture des sessions, vérifié à chaque envoi ; l'abonnement suit la session qui l'a créé (déconnexion,
révocation, expiration ou changement de mot de passe : l'appareil ne reçoit plus rien, réactivez le bouton après reconnexion) et
un compte a au plus 10 appareils abonnés. Les clés et les abonnements sont dans `gld-web-push.json`
(permissions 0600) du dossier de configuration de la passerelle ; seuls les services push des navigateurs (Apple, Google, Mozilla,
Microsoft) sont acceptés comme destination. Limites : un dossier de configuration secondaire n'envoie qu'une fois son
processus lancé, et le clic ouvre la session dans le dossier de configuration
choisi dans le navigateur (pour une session d'un autre dossier, changez d'abord de dossier). Une notification porte les boutons
« Ouvrir » et « Ignorer » (iOS ne les affiche pas). Quand l'application est visible à l'écran, la notification n'est pas affichée,
sauf sur les appareils Apple, qui exigent une notification par message reçu. Une notification reste affichée jusqu'à l'ouverture de
l'application sur l'appareil : elle est alors retirée si la session n'attend plus. Si le navigateur renouvelle l'abonnement, le
nouvel abonnement reprend les réglages de l'ancien.

**Application installée** : la même fenêtre propose « Installer l'application » quand le navigateur le permet (Chrome, Edge) et
donne la marche à suivre sur iPhone et iPad. L'icône de l'application installée porte le nombre de sessions qui posent une question
ou attendent un message. Sans réseau, l'interface s'ouvre quand même et affiche « Hors ligne » ; les sessions reviennent avec le
réseau. Quand une nouvelle version de l'interface est installée sur la passerelle, l'application restée ouverte le signale au
retour au premier plan et propose de recharger.

## Raccourcis clavier

| Touche | Action |
|---|---|
| `/` | Rechercher |
| `j` / `k` | Session suivante / précédente |
| `Entrée` | Lire |
| `t` | Reprendre dans un terminal |
| `m` | Reprendre avec un message |
| `r` | Renommer |
| `x` | Sélectionner |
| `e` | Exporter en Markdown |
| `Suppr` | Supprimer |
| `Échap` | Vider la sélection |

## Accès depuis un autre appareil

Par défaut, la page n'est visible que depuis votre ordinateur. Pour l'ouvrir depuis un téléphone ou un autre poste :

```sh
gld --listen 0.0.0.0
```

Glaude Code affiche alors une adresse contenant un **jeton secret** : ouvrez-la telle quelle. Sans cette adresse, la page
demande le jeton ; elle porte l'icône et le manifeste, donc l'ajout à l'écran d'accueil d'un iPhone fonctionne depuis elle. La connexion n'est pas
chiffrée : passez par un tunnel (SSH, Tailscale…) et **ne l'exposez jamais directement sur Internet**, car la page peut
lire et supprimer vos sessions et lancer Claude.

Pour connecter un téléphone sans recopier le jeton, ouvrez **Connecter un appareil** (icône de téléphone en haut de la
barre latérale) sur un appareil déjà connecté : il affiche un code à huit chiffres, valable deux minutes et une seule
fois. Sur le téléphone, ouvrez Glaude Code (l'application de l'écran d'accueil ou le navigateur), touchez **Connecter cet
appareil** sous le champ du jeton ou du mot de passe, puis tapez le code : la connexion se fait là où il est tapé, donc
dans l'application. Le même code existe en QR, mais l'appareil photo ouvre alors le navigateur, pas l'application.
Le téléphone reçoit sa propre session : en mode jeton, elle dure tant qu'il revient au moins une fois tous les 90 jours,
se révoque depuis la même fenêtre, et tombe si le jeton change ; avec des comptes, c'est une session du compte qui a
affiché le code, visible dans Profil › Sessions. Dix codes faux par minute bloquent l'adresse une minute.

Le QR code reprend l'adresse de la page qui l'affiche. Si vous l'affichez depuis `127.0.0.1` ou l'IP locale alors que le
téléphone passe par un nom de domaine (proxy, tunnel), donnez cette adresse publique :

```sh
gld --listen 0.0.0.0 --public-url https://gld.exemple.org   # ou GLD_PUBLIC_URL=https://gld.exemple.org
```

Avec une adresse publique en `https://` sur un nom (ni IP, ni `localhost`), gld envoie `Strict-Transport-Security: max-age=31536000`
aux requêtes HTTPS adressées à ce nom : le navigateur refusera ensuite tout accès en HTTP clair à ce nom, quel que soit le port,
pendant un an. Ne déclarez pas comme adresse publique un nom qui sert aussi un autre service en HTTP.

Sur iPhone et iPad, l'application installée (« Sur l'écran d'accueil ») n'a ni notifications (y compris push), ni copie native, ni clé
de sécurité tant qu'elle est servie en HTTP. gld peut servir lui-même en HTTPS avec un certificat auquel l'appareil fait
confiance, par exemple créé avec [mkcert](https://github.com/FiloSottile/mkcert) (installez son autorité racine sur
l'iPhone, puis activez-la dans Réglages › Général › Informations › Réglages de confiance des certificats) :

```sh
mkcert 192.168.0.10 mon-pc.local
gld --listen 0.0.0.0 --tls-cert 192.168.0.10+1.pem --tls-key 192.168.0.10+1-key.pem
```

Les variables `GLD_WEB_TLS_CERT` et `GLD_WEB_TLS_KEY` équivalent aux deux options. Les clés de sécurité (WebAuthn)
exigent en plus un nom de domaine, pas une adresse IP.

Sur une machine partagée avec d'autres comptes, l'adresse locale est joignable par eux aussi. Fixez alors un jeton
(16 caractères au moins) : il est exigé même sans `--listen`, et gld affiche l'adresse à ouvrir avec `$GLD_WEB_TOKEN`
à la place du jeton, pour qu'il ne finisse pas dans les journaux : remplacez-le par votre valeur.

```sh
GLD_WEB_TOKEN=$(openssl rand -hex 24) gld
```

`gld --token=<jeton>` fait la même chose, mais l'argument est visible de tous dans `ps` : préférez la variable sur une machine partagée.

## Restreindre l'explorateur de dossiers

L'explorateur de dossiers (nouvelle session, « Réassigner », « Déplacer ») part de votre dossier personnel et peut parcourir tout
le disque. `--locations` (ou `GLD_WEB_LOCATIONS`) le limite à une liste de racines séparées par des virgules, chemins absolus ou `~` :

```sh
gld --locations ~/Projets,/mnt/data
```

L'explorateur s'ouvre sur la première racine et ne remonte pas au-dessus d'elle. Les liens symboliques sont résolus avant le contrôle, et un chemin
demandé hors racines (lien sortant compris) ramène à la première. Sans l'option, tout est permis. Cela borne l'explorateur, pas
les droits de Claude Code ni le reste de l'interface.

## Multi-utilisateur (optionnel)

Par défaut, un seul jeton donne accès à tout. Pour que plusieurs personnes se connectent chacune avec leur compte, créez
le premier administrateur : `gld user add --admin <nom>`. La connexion (mot de passe plus second facteur :
TOTP, clé de sécurité ou codes de secours) remplace alors le jeton pour le navigateur, et chaque compte n'a accès qu'aux homes
et aux droits que vous lui donnez (`gld user grant`, ou l'écran Utilisateurs). Sans compte, un seul jeton donne accès à tout. Avec des comptes, le jeton ne vaut qu'en en-tête `Authorization: Bearer`, et seulement s'il est fixé par `GLD_WEB_TOKEN`.

**Attention** : les droits `exec` (chat, terminal) et `config_write` (réglages, skills) équivalent au compte système qui
fait tourner gld, et les snippets (commandes slash) demandent `config_write`. Ne les donnez qu'à des personnes de confiance. Guide complet, variables, limites :
[docs/auth.md](docs/auth.md).

L'API HTTP (REST sous `/v1`, erreurs `{"error":{"code","message"}}`) est décrite dans [docs/reference/openapi.yaml](docs/reference/openapi.yaml).

## Langue

Glaude Code parle français et anglais. La langue vient du réglage `language` de `~/.claude/settings.json`, le même que
celui de Claude Code, modifiable dans Configuration. `French` ou `fr` donne le français, `English` ou `en` l'anglais.
Toute autre langue donne l'anglais pour l'interface, et les titres automatiques, explications et rédactions demandés à
Claude suivent votre réglage. Sans réglage, l'interface suit la langue du navigateur, les commandes `gld-*` suivent
`LC_ALL` puis `LANG`, et le serveur parle français. Le contenu de vos sessions, mémoires, skills et snippets n'est jamais
traduit.

## Windows

`make windows` produit `gld.exe`. Le support Windows est compilé mais pas encore testé sur une vraie machine. Sans
tmux, `gld.exe` ne peut pas écrire dans une session déjà ouverte (seule la reprise avec un message marche) et les
équipes d'agents sont refusées.

### Avec WSL2 (recommandé)

Sous WSL2, la version Linux fonctionne telle quelle, tmux compris. Tout s'installe dans la distribution Linux, pas côté
Windows :

1. Dans PowerShell : `wsl --install`, puis redémarrez.
2. Dans WSL, installez Claude Code (l'installeur natif ne demande ni Node.js ni Python) et tmux :
   `sudo apt install tmux`.
3. Installez le binaire `gld-linux-amd64` comme dans [Installation](#installation) et vérifiez que `~/.local/bin` est
   dans le `PATH`.
4. Lancez `gld` dans WSL, puis ouvrez **http://127.0.0.1:8799** dans le navigateur Windows (WSL2 redirige `localhost`).

Python, Node.js et Go ne sont pas nécessaires : Node.js et Go ne servent qu'à compiler depuis les sources.

Points d'attention :

- gld lit `~/.claude` de la distribution. Les sessions créées côté Windows (`C:\Users\<vous>\.claude`) n'y sont pas ; pour
  les voir, copiez le dossier ou lancez `CLAUDE_CONFIG_DIR=/mnt/c/Users/<vous>/.claude gld` (accès plus lent).
- « Envoyer à la session » exige que la session tourne dans un tmux de WSL ; celles lancées depuis l'interface web s'y
  ouvrent déjà.
- Si `localhost` ne répond pas, changez de port (`GLD_WEB_PORT=8800 gld`) ou activez `networkingMode=mirrored` dans
  `.wslconfig`.

## Questions fréquentes

**Est-ce que mes conversations partent quelque part ?**
Non. Glaude Code lit les fichiers locaux de Claude Code. Seules les actions qui font appel à Claude (écrire à une
session, réécrire une entrée de mémoire, compter des tokens) passent par votre propre Claude Code.

**Je peux casser ma configuration ?**
Chaque écriture est précédée d'une sauvegarde et d'un aperçu des changements. Les fichiers de mémoire supprimés vont à
la corbeille.

**Le port 8799 est déjà pris.**
Lancez `GLD_WEB_PORT=8800 gld`.

## Star History

<a href="https://www.star-history.com/?repos=54tor%2Fglaude-code&type=timeline&legend=bottom-right">
 <picture>
   <source media="(prefers-color-scheme: dark)" srcset="https://api.star-history.com/chart?repos=54tor/glaude-code&type=timeline&theme=dark&legend=bottom-right" />
   <source media="(prefers-color-scheme: light)" srcset="https://api.star-history.com/chart?repos=54tor/glaude-code&type=timeline&legend=bottom-right" />
   <img alt="Star History Chart" src="https://api.star-history.com/chart?repos=54tor/glaude-code&type=timeline&legend=bottom-right" />
 </picture>
</a>

## Licence

MIT, voir [LICENSE](LICENSE).
