# Dialogue AskUserQuestion : touches relevées

Relevé sur Claude Code 2.1.357 dans tmux 3.8a. Chaque fichier `.jsonl` contient l'appel `AskUserQuestion` réel (ligne 1)
et son résultat (ligne 2), réduits aux champs lus par gld.

À l'ouverture d'un dialogue ou d'un onglet, le curseur est sur la ligne 1. La ligne « Type something else » porte le
numéro `nombre d'options + 1`.

| Forme | Fichier | Touches | Effet observé |
|---|---|---|---|
| Une question, choix unique | `single.jsonl` | `2` | L'option 2 est choisie et le dialogue se ferme |
| Une question, cases | `multi.jsonl` | `1` `3` puis `Down` × 4, `Enter` | Les chiffres cochent sans déplacer le curseur ; `Down` × (options + 1) atteint « Submit » ; `Enter` valide |
| Plusieurs questions, choix unique | `tabs.jsonl` | `2` | L'option est choisie et l'onglet suivant s'ouvre |
| Plusieurs questions, cases | `tabs.jsonl` | `1` `3` puis `Down` × 4, `Enter` | Même geste ; la ligne s'appelle « Next » et ouvre l'onglet suivant |
| Réponse libre, choix unique | `tabs.jsonl` | `Down` × (options), texte collé, `Enter` | Le texte remplace le libellé de la ligne ; `Enter` valide la question |
| Réponse libre, cases | `multi-other.jsonl` | `Down` × (options), texte collé, `Down`, `Enter` | Le texte coche la ligne ; `Down` atteint « Submit » |
| Cases sans rien de coché | `screens/submit-tab-empty.txt` (relevé 2.1.358) | `Down` × (options + 1), `Enter` | La question reste « Not answered » ; une question seule ouvre alors l'onglet final |
| Onglet final (plusieurs questions, ou question seule vide) | `tabs.jsonl` | `1` | « 1. Submit answers » envoie toutes les réponses |

Résultat enregistré : `"question"="réponse"`, les cases cochées jointes par `, `, la réponse libre telle que saisie.
Question à cases seulement (relevé 2.1.358) : un libellé ou un texte libre contenant `,` ou `"` est écrit en chaîne JSON.
Une question seule répondue n'a pas d'onglet final. Rien de répondu : `answers` vaut `{}`.

## Écrans relevés

`screens/*.txt` : le bas de l'écran tmux (depuis le dernier filet) d'un même dialogue à deux questions, à chaque étape :
ouverture d'une question à cases (`multi-fresh`), case 1 cochée (`multi-checked`), curseur descendu d'une ligne
(`multi-cursor-2`), réponse libre collée (`multi-free-typed`), curseur sur « Next » (`multi-on-next`), ouverture d'un choix
unique (`single-fresh`), réponse libre collée (`single-free-typed`), onglet final (`submit-tab`), onglet final d'une
question seule laissée vide (`submit-tab-empty`). `single-long-question` reprend la mise en page relevée en 2.1.358 pour une
question repliée sur plusieurs lignes : chaque ligne de la question est précédée d'une barre « │ ». Les gardes de
`askanswer.go` sont testées sur ces écrans.
