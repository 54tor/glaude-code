import { describe, expect, it } from "vitest"
import { modeOfScreen, parseLogin, parsePrompt } from "./prompt"

const real = {
  // Captures d'une vraie session Claude Code 2.1.307 (tmux), 2026-10-22.
  permission: `
  ⎿  · Quelle couleur préfères-tu ? → turquoise
● Tu as répondu « turquoise », une option hors liste. Je lance maintenant la commande demandée.
  Supprime le chemin de test /tmp/gldprobe-inexistant
  ⎿  $ rm -rf /tmp/gldprobe-inexistant
────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────
 Bash command
 Supprime le chemin de test /tmp/gldprobe-inexistant
╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌
 rm -rf /tmp/gldprobe-inexistant
╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌
 Ask rule Bash(rm *) overrides auto mode for this command.
 /permissions to let auto mode decide
 Do you want to proceed?
 ❯ 1. Yes
   2. No
 Esc to cancel · Tab to amend`,
  multi: `
←  ☐ Couleurs  ✔ Submit  →
Quelles couleurs veux-tu sélectionner ?
❯ 1. [ ] Rouge
         Couleur chaude, forte visibilité.
  2. [ ] Bleu
         Couleur froide, neutre et apaisante.
  3. [ ] Vert
         Couleur associée à la nature et au succès.
  4. [ ] Type something
     Submit
────────────────────────────────────────────────────────────────────────────────────────────
  5. Chat about this
Enter to select · ↑/↓ to navigate · Esc to cancel`,
  multiMid: `
←  ☒ Couleurs  ✔ Submit  →
Quelles couleurs veux-tu sélectionner ?
  1. [✔] Rouge
         Couleur chaude, forte visibilité.
❯ 2. [✔] Bleu
         Couleur froide, neutre et apaisante.
  3. [ ] Vert
         Couleur associée à la nature et au succès.
  4. [ ] Type something
     Submit
────────────────────────────────────────────────────────────────────────────────────────────
  5. Chat about this
Enter to select · ↑/↓ to navigate · Esc to cancel`,
  multiNext: `
←  ☒ Correctifs  ☐ Socket  ✔ Submit  →
Quels points veux-tu corriger ?
❯ 1. [✔] Serial SOA
         Remplacer le serial par un timestamp epoch.
  2. [✔] Parsing ACL IPv6
         Ne séparer l'action que si le suffixe est connu.
  3. [ ] Type something
     Next
────────────────────────────────────────────────────────────────────────────────────────────
  4. Chat about this
Enter to select · Tab/Arrow keys to navigate · Esc to cancel`,
  single: ` ☐ Couleur
Quelle couleur préfères-tu ?
❯ 1. Rouge
     Couleur chaude, forte visibilité.
  2. Bleu
     Couleur froide, neutre et apaisante.
  3. Vert
     Couleur associée à la nature et au succès.
  4. Type something.
────────────────────────────────────────────────────────────────────────────────────────────
  5. Chat about this
Enter to select · ↑/↓ to navigate · Esc to cancel`,
  plan: `
  ⎿  /plan to preview
▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔
  ────────────────────────────────────────
   Ready to code?
   Here is Claude's plan:
  ╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌
   Plan : créer /tmp/gldprobe-x.txt
   1. Créer le fichier vide /tmp/gldprobe-x.txt (par exemple avec touch).
   2. Vérifier son existence avec ls -l /tmp/gldprobe-x.txt.
   3. Rien d'autre : aucun autre fichier touché, aucun commit.
  ╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌
  ────────────────────────────────────────
   Claude has written up a plan and is ready to execute. Would you like to proceed?
   ❯ 1. Yes, and use auto mode
     2. Yes, manually approve edits
     3. Tell Claude what to change
        shift+tab to approve with this feedback
   ctrl+g to edit in VS Code · ~/.claude/plans/sans-explorer-le-code-groovy-pumpkin.md`,
  edit: `
────────────────────────────────────────
 Edit file
 ../../../../tmp/claude-1000/-home-u-proj/b32f1960-1cff-4384-9aa3-1ef6c92fba6a/scratchpad/probe.txt
╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌
 1  une ligne
 2 -autre ligne
 2 +ligne modifiée
╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌
 Do you want to make this edit to probe.txt?
 ❯ 1. Yes
   2. Yes, and switch to accept edits (auto-approve file edits and common file commands) for this session; Yes, and always allow access to
      /tmp/claude-1000/-home-u-proj/b32f1960-1cff-4384-9aa3-1ef6c92fba6a/scratchpad for this session (shift+tab)
   3. No
 Esc to cancel · Tab to amend`,
  tabs: `
←  ☐ Couleur  ☐ Saveur  ✔ Submit  →
Quelle couleur préférez-vous ?
❯ 1. Bleu
     Teinte froide et sobre.
  2. Vert
     Teinte naturelle.
  3. Type something.
────────────────────────────────────────────────────────────────────────────────────────────
  4. Chat about this
Enter to select · Tab/Arrow keys to navigate · Esc to cancel`,
  review: `←  ☒ Couleurs  ✔ Submit  →
Review your answers
 ● Quelles couleurs veux-tu sélectionner ?
   → Rouge, Bleu, violet
Ready to submit your answers?
❯ 1. Submit answers
  2. Cancel`,
}

const screens = {
  permission: `
 Bash command

   rm -rf build
   Remove the build folder

 Do you want to proceed?
 ❯ 1. Yes
   2. Yes, and don't ask again for rm commands
   3. No, and tell Claude what to do differently (esc)

 Esc to cancel · Tab to amend`,
  boxed: `
╭──────────────────────────────────╮
│ Do you want to make this edit?   │
│ ❯ 1. Yes                         │
│   2. No                          │
╰──────────────────────────────────╯
 Esc to cancel`,
  ask: `
 Côté guru, qui termine le HTTPS ?

 ❯ 1. Guru termine le TLS (Recommandé)
      Certificats gérés sur guru
   2. Un reverse proxy dédié
   3. Type something.
 ────────────────────────────────
   4. Chat about this

 Enter to select · ↑/↓ to navigate · Esc to cancel`,
  review: `
 Review your answers

 Ready to submit your answers?

 ❯ 1. Submit answers
   2. Cancel`,
  select: `
 Select a model

 ❯ Opus
   Sonnet
   Haiku

 Enter to confirm · Esc to exit`,
  busy: `
 ❯ 1. un exemple dans la réponse
   2. autre ligne

 ✻ Réfléchit… (esc to interrupt)`,
  prose: `
Voici une liste :
1. premier
2. second

Voilà.
 ❯ 
 ⏵⏵ auto mode on`,
}

describe("parsePrompt : curseur dans le champ libre", () => {
  const screen = `Quels libellés ?
  1. Toujours
  2. Jamais
  3. Détection
❯ 4. 1
────────────────────────────────────────
  5. Chat about this

Enter to select · ↑/↓ to navigate · Esc to cancel`
  it("rejoint une autre option aux flèches, un chiffre serait tapé dans le champ", () => {
    const prompt = parsePrompt(screen)!
    expect(prompt.options[1].keys).toEqual(["Up", "Up", "Enter"])
    expect(prompt.options[4].keys).toEqual(["Down", "Enter"])
  })
  it("garde le chiffre quand le curseur est sur une autre option", () => {
    const prompt = parsePrompt(
      screen
        .replace("❯ 4. 1", "  4. 1")
        .replace("  1. Toujours", "❯ 1. Toujours")
    )!
    expect(prompt.options[1].keys).toEqual(["2"])
  })
})

describe("parsePrompt : captures réelles", () => {
  it("permission d'une commande risquée", () => {
    const prompt = parsePrompt(real.permission)!
    expect(prompt.question).toBe("Do you want to proceed?")
    expect(prompt.options.map((opt) => opt.keys)).toEqual([["1"], ["2"]])
    expect(prompt.submit).toBeUndefined()
  })
  it("choix multiples : cases, accès au champ libre, validation", () => {
    const prompt = parsePrompt(real.multi)!
    expect(prompt.question).toBe("Quelles couleurs veux-tu sélectionner ?")
    expect(
      prompt.options
        .filter((opt) => opt.checked !== undefined)
        .map((opt) => [opt.label, opt.checked, opt.keys[0]])
    ).toEqual([
      ["Rouge", false, "1"],
      ["Bleu", false, "2"],
      ["Vert", false, "3"],
      ["Type something", false, "4"],
    ])
    const free = prompt.options.find(
      (opt) => opt.text && opt.checked !== undefined
    )!
    expect(free.reach).toEqual(["Down", "Down", "Down"])
    expect(prompt.submit).toEqual(["Down", "Down", "Down", "Down", "Enter"])
    expect(prompt.options.at(-1)).toMatchObject({
      chat: true,
      keys: ["5", "Enter"],
    })
  })
  it("choix multiples : curseur dans la saisie libre, les options sortent par les flèches au lieu d'envoyer un chiffre", () => {
    const ecranCurseurSurSaisieLibre = real.multi
      .replace("❯ 1. [ ] Rouge", "  1. [ ] Rouge")
      .replace("  4. [ ] Type something", "❯ 4. [ ] Type something")
    const prompt = parsePrompt(ecranCurseurSurSaisieLibre)!
    const touchesObtenues = Object.fromEntries(
      prompt.options.map((opt) => [opt.label, opt.keys])
    )
    expect(touchesObtenues["Rouge"]).toEqual(["Up", "Up", "Up", "Enter"])
    expect(touchesObtenues["Vert"]).toEqual(["Up", "Enter"])
    expect(touchesObtenues["5. Chat about this"]).toEqual([
      "Down",
      "Down",
      "Enter",
    ])
    expect(prompt.submit).toEqual(["Down", "Enter"])
  })
  it("choix multiples : du texte avant l'en-tête ne remplace pas la question", () => {
    const prompt = parsePrompt(
      "Récapitulatif de Claude :\n- UI-04 : focus ;\n" + real.multi
    )!
    expect(prompt.question).toBe("Quelles couleurs veux-tu sélectionner ?")
    expect(prompt.context).toBe("Récapitulatif de Claude :\n- UI-04 : focus ;")
  })
  it("capture réelle à onglets : récapitulatif, question, descriptions, Submit", () => {
    const screen = [
      "● Voici les défauts :",
      "  UI-02, barre d'outils du lecteur",
      "  - A : autoriser le retour à la ligne.",
      "",
      "  Limites de l'audit",
      "  - Pas de test au lecteur d'écran.",
      "────────────────────────────────────────",
      "←  ☒ UI-01  ☒ UI-02  ☐ Périmètre  ✔ Submit  →",
      "",
      "Quel périmètre pour le premier lot ?",
      "",
      "❯ 1. [ ] UI-01, UI-02",
      "         Les défauts confirmés.",
      "  2. [ ] UI-04 et UI-05",
      "         Accessibilité.",
      "  3. [ ] Type something",
      "     Submit",
      "────────────────────────────────────────",
      "  4. Chat about this",
      "",
      "Enter to select · Tab/Arrow keys to navigate · Esc to cancel",
    ].join("\n")
    const prompt = parsePrompt(screen)!
    expect(prompt.question).toBe("Quel périmètre pour le premier lot ?")
    expect(prompt.context).toBe(
      "● Voici les défauts :\n  UI-02, barre d'outils du lecteur\n  - A : autoriser le retour à la ligne.\n  Limites de l'audit\n  - Pas de test au lecteur d'écran."
    )
    expect(prompt.options.map((opt) => opt.detail)).toEqual([
      "Les défauts confirmés.",
      "Accessibilité.",
      undefined,
      undefined,
    ])
    expect(prompt.submit).toEqual(["Down", "Down", "Down", "Enter"])
    expect(prompt.tabs).toEqual([
      { label: "UI-01", done: true },
      { label: "UI-02", done: true },
      { label: "Périmètre", done: false },
    ])
  })
  it("question à onglets à choix unique : récapitulatif et onglets", () => {
    const screen = [
      "● Deux décisions vous reviennent.",
      "────────────────────────────────────────",
      "←  ☐ Périmètre  ☐ Langage  ✔ Submit  →",
      "",
      "Quel périmètre pour le portage ?",
      "",
      "❯ 1. Tout le module",
      "     Plus long mais complet.",
      "  2. Le noyau seulement",
      "  3. Type something.",
      "────────────────────────────────────────",
      "  4. Chat about this",
      "",
      "Enter to select · Tab/Arrow keys to navigate · Esc to cancel",
    ].join("\n")
    const prompt = parsePrompt(screen)!
    expect(prompt.question).toBe("Quel périmètre pour le portage ?")
    expect(prompt.context).toBe("● Deux décisions vous reviennent.")
    expect(prompt.tabs).toEqual([
      { label: "Périmètre", done: false },
      { label: "Langage", done: false },
    ])
    expect(prompt.options[0].keys).toEqual(["1"])
  })
  it("choix multiples : la description de chaque case est conservée", () => {
    const opts = parsePrompt(real.multi)!.options
    expect(opts[0].detail).toBe("Couleur chaude, forte visibilité.")
    expect(opts[3].detail).toBeUndefined()
  })
  it("choix multiples : curseur au milieu, cases cochées", () => {
    const prompt = parsePrompt(real.multiMid)!
    expect(prompt.options.slice(0, 2).map((opt) => opt.checked)).toEqual([
      true,
      true,
    ])
    expect(prompt.submit).toEqual(["Down", "Down", "Down", "Enter"])
    expect(prompt.options[3].reach).toEqual(["Down", "Down"])
    expect(prompt.options[0].reach).toEqual(["Up"])
  })
  it("choix multiples : l'en-tête à onglets remonté hors écran n'empêche pas le bouton Submit", () => {
    const screenSansEntete = real.multiMid
      .replace(/^←.*\n/m, "")
      .replace(/^Enter to select/m, " ↑ 4 more lines\nEnter to select")
    const prompt = parsePrompt(screenSansEntete)!
    expect(prompt.submit).toEqual(["Down", "Down", "Down", "Enter"])
    expect(prompt.options).toHaveLength(5)
    expect(prompt.options[3].detail).toBeUndefined()
  })
  it("choix multiples : la ligne « Next » d'un onglet intermédiaire valide comme « Submit »", () => {
    const prompt = parsePrompt(real.multiNext)!
    expect(
      prompt.options
        .filter((opt) => opt.checked !== undefined)
        .map((opt) => [opt.label, opt.checked])
    ).toEqual([
      ["Serial SOA", true],
      ["Parsing ACL IPv6", true],
      ["Type something", false],
    ])
    expect(prompt.submit).toEqual(["Down", "Down", "Down", "Enter"])
    expect(prompt.tabs).toEqual([
      { label: "Correctifs", done: true },
      { label: "Socket", done: false },
    ])
  })
  it("choix unique avec champ libre et discussion", () => {
    const prompt = parsePrompt(real.single)!
    expect(prompt.question).toBe("Quelle couleur préfères-tu ?")
    expect(
      prompt.options.map((opt) => [opt.keys, !!opt.text, !!opt.chat])
    ).toEqual([
      [["1"], false, false],
      [["2"], false, false],
      [["3"], false, false],
      [["4"], true, false],
      [["5", "Enter"], true, true],
    ])
    expect(prompt.submit).toBeUndefined()
  })
  it("relecture des réponses", () => {
    const prompt = parsePrompt(real.review)!
    expect(prompt.options.map((opt) => opt.keys[0])).toEqual(["1", "2"])
  })
  it("relecture sans la ligne « Ready to submit » (version récente du terminal)", () => {
    const screen = `←  ☒ F3  ☒ Suite  ✔ Submit  →

Review your answers

 │ ● F1 corrigé. Pour F3, quelle voie ?
   → Exclure les empreintes avec pair
 │ ● Commiter le tracker ?
   → Commiter puis répondre (Recommended)

❯ 1. Submit answers
  2. Cancel
──────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────── nom-de-session ─`
    const prompt = parsePrompt(screen)!
    expect(prompt.options.map((opt) => opt.keys[0])).toEqual(["1", "2"])
  })
})

describe("parsePrompt : autres dialogues réels", () => {
  it("approbation d'un plan : la 3e option est une réponse libre", () => {
    const prompt = parsePrompt(real.plan)!
    expect(prompt.question).toMatch(/Would you like to proceed/)
    expect(prompt.options.map((opt) => [opt.keys[0], !!opt.text])).toEqual([
      ["1", false],
      ["2", false],
      ["3", true],
    ])
  })
  it("édition d'un fichier : l'option 2 tient sur deux lignes", () => {
    const prompt = parsePrompt(real.edit)!
    expect(prompt.question).toBe("Do you want to make this edit to probe.txt?")
    expect(prompt.options).toHaveLength(3)
    expect(prompt.options[1].label).toMatch(/always allow access/)
    expect(prompt.options[1].detail).toMatch(/scratchpad for this session/)
  })
  it("plusieurs questions : un onglet à la fois, la touche chiffre répond et passe à la suivante", () => {
    const prompt = parsePrompt(real.tabs)!
    expect(prompt.question).toBe("Quelle couleur préférez-vous ?")
    expect(prompt.submit).toBeUndefined()
    expect(prompt.options.map((opt) => opt.keys[0])).toEqual([
      "1",
      "2",
      "3",
      "4",
    ])
  })
})

describe("parsePrompt : faux dialogues", () => {
  it("des cases imitées dans du texte, au-dessus d'une permission, ne donnent pas de « Valider »", () => {
    const fake = `Voici une liste :
1. [ ] a
2. [ ] b
   Submit
${real.permission}`
    const prompt = parsePrompt(fake)
    expect(prompt?.submit).toBeUndefined()
  })
  it("des cases sans l'en-tête de la vraie question sont ignorées", () => {
    const noHead = real.multi
      .split("\n")
      .filter((line) => !line.includes("←"))
      .join("\n")
    expect(parsePrompt(noHead)?.submit).toBeUndefined()
  })
})

describe("parsePrompt", () => {
  it("permission : question et trois options numérotées, la dernière à réponse libre", () => {
    const prompt = parsePrompt(screens.permission)!
    expect(prompt.question).toBe("Do you want to proceed?")
    expect(prompt.options.map((opt) => opt.keys)).toEqual([["1"], ["2"], ["3"]])
    expect(prompt.options[2].text).toBe(true)
  })
  it("question d'un onglet : tout le paragraphe, même s'il ne finit pas par un point d'interrogation", () => {
    const screen = [
      "←  ☐ Code mort  ☐ shadcn  ✔ Submit  →",
      "",
      "│ Code mort confirmé par deadcode (aucun appelant en production, vérifié sur linux, windows et darwin, ni appel dynamique ni route) :",
      "│ que faire de recentSessions (open.go) et de memMove (memory.go) ? providerByID est gardée dans tous les cas : elle sert au",
      "│ multi-fournisseur prévu dans todo.local.md.",
      "",
      "❯ 1. Supprimer les deux (Recommandé)",
      "     recentSessions et son test partent.",
      "  2. Supprimer recentSessions seule",
      "  3. Tout garder",
      "  4. Type something.",
      "─────────────────────────────",
      "  5. Chat about this",
      "",
      "Enter to select · Tab/Arrow keys to navigate",
    ].join("\n")
    const prompt = parsePrompt(screen)!
    expect(prompt.question).toMatch(/^Code mort confirmé/)
    expect(prompt.question).toMatch(/todo\.local\.md\.$/)
  })
  it("une question longue repliée sur plusieurs lignes est lue en entier", () => {
    const screen = [
      "│ CODE-A4-1 (High) — À chaque item servi, Torznab fait tourner le jeton de téléchargement (ApiKeySnatchAuthorizer.php:37,58 :",
      "│ rotate). Tout lien déjà émis répond donc 404 dès qu'une autre recherche ressert le même torrent sur la même clé (Sonarr +",
      "│ Prowlarr, grab différé). Le même chemin coûte un SELECT et un flush par item (PERF-A4-1). Quelle correction ?",
      "",
      "❯ 1. Jeton déterministe HMAC (Recommandé)",
      "     Le clair dérive de HMAC(secret, id du jeton).",
      "  2. Plusieurs jetons par triplet",
      "  3. Laisser",
      "",
      "Enter to select · ↑/↓ to navigate · Esc to cancel",
    ].join("\n")
    const prompt = parsePrompt(screen)!
    expect(prompt.question).toContain("CODE-A4-1")
    expect(prompt.question).toContain("rotate). Tout lien")
    expect(prompt.question).toMatch(/Quelle correction \?$/)
  })
  it("question dont une ligne contient une flèche ou une coche : le paragraphe n'est pas tronqué", () => {
    const screen = [
      "│ Le Visiteur envoie le signal → le tracker compte les empreintes ✔ réclamées par le pool, tandis que le reste est ignoré",
      "│ et une empreinte publique est comptée pour le Visiteur, alors qu'un autre n'est attaché à personne.",
      "",
      "❯ 1. Seuils par invitation (Recommandé)",
      "  2. Le tracker juge tout",
      "  3. Type something.",
      "",
      "Enter to select · ↑/↓ to navigate · Esc to cancel",
    ].join("\n")
    const prompt = parsePrompt(screen)!
    expect(prompt.question).toMatch(/^Le Visiteur envoie le signal → /)
    expect(prompt.question).toMatch(/personne\.$/)
  })
  it("onglets sans symboles ni flèches : la question reste celle au-dessus des options", () => {
    const screen = [
      "         pub peer_id: PeerId,",
      "",
      "● D-801 nécessite un choix de conception. · summary",
      "",
      "──────────────────────────────────────────────",
      "  Ask  Canari   Coordination   Submit",
      "",
      "  │ D-801 : comment rebrancher le canari ? Le Visiteur séparé compte les appels (réglages et registre).",
      "  ❯ 1. Seuils par invitation (Recommandé)",
      "       Le tracker joint les seuils à chaque invitation. Pour : petit changement.",
      "    2. Le tracker juge tout",
      "       Le Visiteur remonte les observations brutes.",
      "    3. Seuils + liste publique",
      "       Seuils par invitation, plus une liste.",
      "    4. Type something else",
      "",
      "  ↑/↓ to navigate · ←/→ to switch · Enter to select · Esc to cancel",
    ].join("\n")
    const prompt = parsePrompt(screen)!
    expect(prompt.question).toMatch(/^D-801 : comment rebrancher/)
    expect(prompt.options).toHaveLength(4)
  })
  it("autorisation : la commande et son titre accompagnent la question", () => {
    const sep = "╌".repeat(60)
    const screen = [
      " Bash command · from the general-purpose agent                                  1 of 2",
      " Clean temp file and verify commits",
      sep,
      " │ cd /home/u/cap-tortuga; rm /tmp/x/upload-full.php; git log --format='%h %s' -1 6e17c34",
      sep,
      " Ask rule Bash(rm *) overrides auto mode for this command.",
      " /permissions to let auto mode decide",
      "",
      " Do you want to proceed?",
      " ❯ 1. Yes",
      "   2. No",
      "",
      " Esc to cancel · Tab to amend",
    ].join("\n")
    const prompt = parsePrompt(screen)!
    expect(prompt.question).toBe("Do you want to proceed?")
    expect(prompt.context).toContain("rm /tmp/x/upload-full.php")
    expect(prompt.context).toContain("Clean temp file and verify commits")
    expect(prompt.context).toContain("Bash command")
    expect(prompt.context).toContain("Ask rule Bash(rm *)")
  })
  it("dialogue encadré", () => {
    const prompt = parsePrompt(screens.boxed)!
    expect(prompt.options).toHaveLength(2)
    expect(prompt.options[0].label).toBe("1. Yes")
  })
  it("question à choix : « Type something » et « Chat about this » sont des réponses libres", () => {
    const prompt = parsePrompt(screens.ask)!
    expect(prompt.question).toMatch(/HTTPS/)
    expect(
      prompt.options.filter((opt) => opt.text).map((opt) => opt.keys[0])
    ).toEqual(["3", "4"])
  })
  it("écran de relecture des réponses", () => {
    const prompt = parsePrompt(screens.review)!
    expect(prompt.question).toBe("Ready to submit your answers?")
    expect(prompt.options.map((opt) => opt.keys[0])).toEqual(["1", "2"])
  })
  it("aperçu côte à côte : le cadre ne se mêle pas aux options", () => {
    const screen = [
      "←  ☐ C2-1 High  ☐ C2-2 Disque  ✔ Submit  →",
      "",
      "C2-1 (High) : un master illisible fait servir le pool sans passkey. Que faire ?",
      "",
      "❯ 1. Invalide = fermé             ┌───────────────────────────────┐",
      "    (Recommended)                 │ Chaîne confirmée :            │",
      "  2. Refuser le snapshot          │   pool.rs:105  Invalid(None)  │",
      "  3. Laisser en l'état            └───────────────────────────────┘",
      "",
      "Enter to select · ↑/↓ to navigate · Esc to cancel",
    ].join("\n")
    const prompt = parsePrompt(screen)!
    expect(prompt.options.map((opt) => opt.label)).toEqual([
      "1. Invalide = fermé",
      "2. Refuser le snapshot",
      "3. Laisser en l'état",
    ])
    expect(prompt.preview).toBe(
      "Chaîne confirmée :\n  pool.rs:105  Invalid(None)"
    )
  })
  it("aperçu : « Notes: » ignoré et « Chat about this » sans numéro atteint aux flèches", () => {
    const screen = [
      " ☐ Disposition",
      "",
      "Comment ranger la page ?",
      "",
      "❯ 1. Une page                     ┌──────────────┐",
      "  2. Deux onglets                 │ Tunnels      │",
      "  3. Deux colonnes                └──────────────┘",
      "",
      "                                  Notes: press n to add notes",
      "",
      "──────────────────────────────────────────────────",
      "  Chat about this",
      "",
      "Enter to select · ↑/↓ to navigate · n to add notes · Esc to cancel",
    ].join("\n")
    const prompt = parsePrompt(screen)!
    expect(prompt.options[2].detail).toBeUndefined()
    expect(prompt.options).toHaveLength(4)
    expect(prompt.options[3]).toMatchObject({
      label: "Chat about this",
      chat: true,
      keys: ["Down", "Down", "Down", "Enter"],
    })
  })
  it("aperçu : la touche chiffre ne valide pas, on se déplace puis Entrée", () => {
    const screen = [
      " ☐ Plan",
      "",
      "Quel plan ?",
      "",
      "❯ 1. De haut en bas               ┌──────────────┐",
      "  2. À plat                       │ profil       │",
      "  3. Diagonale                    └──────────────┘",
      "",
      "Enter to select · ↑/↓ to navigate · n to add notes · Esc to cancel",
    ].join("\n")
    const prompt = parsePrompt(screen)!
    expect(prompt.options.map((option) => option.keys)).toEqual([
      ["Enter"],
      ["Down", "Enter"],
      ["Down", "Down", "Enter"],
    ])
  })
  it("liste à sélection : flèches puis Entrée", () => {
    const prompt = parsePrompt(screens.select)!
    expect(prompt.options.map((opt) => opt.keys)).toEqual([
      ["Enter"],
      ["Down", "Enter"],
      ["Down", "Down", "Enter"],
    ])
  })
  it("rien en pleine réflexion ni sur du texte ordinaire", () => {
    expect(parsePrompt(screens.busy)).toBeNull()
    expect(parsePrompt(screens.prose)).toBeNull()
  })
})

describe("modeOfScreen", () => {
  it("lit le mode dans le pied de l'écran", () => {
    expect(modeOfScreen("…\n  ⏸ plan mode on (shift+tab to cycle)")).toBe(
      "plan"
    )
    expect(modeOfScreen("…\n  ⏵⏵ accept edits on (shift+tab to cycle)")).toBe(
      "acceptEdits"
    )
    expect(
      modeOfScreen("…\n  ⏵⏵ bypass permissions on (shift+tab to cycle)")
    ).toBe("bypass")
    expect(modeOfScreen("…\n  ? for shortcuts")).toBe("default")
    expect(modeOfScreen("  ")).toBeNull()
  })

  describe("question à onglets déjà répondue (captures réelles Claude Code 2.1.312)", () => {
    const sep = "─".repeat(60)
    const body = (cursor: 1 | 3) =>
      [
        "❯ Use the AskUserQuestion tool once.",
        sep,
        "←  ☒ Q1  ☐ Q2  ✔ Submit  →",
        "Quelle suite donner à cette demande ?",
        `${cursor === 1 ? "❯" : " "} 1. Continuer (Recommandé)`,
        "     Poursuivre avec l'option la plus directe.",
        "  2. Arrêter ici",
        "     Ne rien modifier.",
        cursor === 3 ? "❯ 3. abc  ✔" : "  3. abc ✔",
        sep,
        "  4. Chat about this",
        "Enter to select · Tab/Arrow keys to navigate · Esc to cancel",
      ].join("\n")
    it("la réponse libre donnée est éditable : le curseur la rejoint sans valider", () => {
      const opt = parsePrompt(body(1))!.options[2]
      expect(opt).toMatchObject({
        label: "3. abc ✔",
        text: true,
        edit: "abc",
        reach: ["Down", "Down"],
      })
    })
    it("le libellé ne change pas quand le curseur arrive sur la ligne", () => {
      expect(parsePrompt(body(3))!.options[2]).toMatchObject({
        label: "3. abc ✔",
        edit: "abc",
        reach: [],
      })
    })
    it("le contexte ne reprend pas la saisie ni le tour d'avant", () => {
      expect(parsePrompt(body(1))!.context).toBeUndefined()
    })
  })
})

describe("question seule précédée d'un rapport de Claude", () => {
  const sep = "─".repeat(60)
  const screen = [
    "❯ Audit des dépendances",
    "● Audit en lecture seule.",
    "  Plan d'exécution proposé",
    "  1. Go patchs directs.",
    sep,
    " ☐ Audit",
    "Valides-tu ce plan ?",
    "❯ 1. Valider",
    "     Go patchs directs.",
    "  2. Modifier le plan",
    sep,
    "  3. Chat about this",
    "Enter to select · ↑/↓ to navigate · Esc to cancel",
  ].join("\n")
  it("le rapport au-dessus de la question devient le contexte", () => {
    const prompt = parsePrompt(screen)!
    expect(prompt.context).toBe(
      "● Audit en lecture seule.\n  Plan d'exécution proposé\n  1. Go patchs directs."
    )
    expect(prompt.question).toBe("Valides-tu ce plan ?")
  })
})

describe("écran de connexion", () => {
  const screen = [
    "   Login",
    "   Browser didn't open? Use the URL below to sign in (c to copy)",
    "",
    "https://claude.com/oauth/authorize?code=true&client_id=abc&scope=org%3Acreate_api_k",
    "ey+user%3Aprofile&state=xyz",
    "",
    "   Paste code here if prompted",
    "   ╭──────╮",
    "   │      │",
    "   ╰──────╯",
    "   Esc to cancel",
  ].join("\n")
  it("reconstitue le lien replié sur deux lignes", () => {
    expect(parseLogin(screen)?.url).toBe(
      "https://claude.com/oauth/authorize?code=true&client_id=abc&scope=org%3Acreate_api_key+user%3Aprofile&state=xyz"
    )
  })
  it("ignore un écran sans champ de code", () => {
    expect(parseLogin("https://example.com/x\n\nEsc to cancel")).toBeNull()
  })
  it("refuse un lien hors des hôtes officiels", () => {
    expect(parseLogin(screen.replace("claude.com", "evil.example"))).toBeNull()
    expect(
      parseLogin(screen.replace("claude.com", "claude.com@evil.example"))
    ).toBeNull()
  })
  it("refuse un écran sans l'en-tête Login", () => {
    expect(parseLogin(screen.replace("   Login\n", ""))).toBeNull()
  })
})

describe("parsePrompt : en-tête d'onglets sans flèches (« Ask  Q1 ✔   Q2   Submit »)", () => {
  const screen = `  Ask  D25 Adulte ✔   D26 Objets   Submit

D26 : le plancher de don se contourne par les objets. Comment fermer ça ?
❯ 1. Plancher sur objets offerts ou misés (Recommandé)
     Offrir ou miser un objet est refusé sous le plancher.
  2. Plancher à l'achat au Bazar
     Simple.
  3. Type something.
────────────────────────────────────────────────────────────────────────────────────────────
  4. Chat about this
Enter to select · ↑/↓ to navigate · Esc to cancel`
  it("expose les onglets et garde la question complète", () => {
    const prompt = parsePrompt(screen)!
    const valeurObtenue = prompt.tabs
    const valeurAttendue = [
      { label: "D25 Adulte", done: true },
      { label: "D26 Objets", done: false },
    ]
    expect(valeurObtenue).toEqual(valeurAttendue)
    expect(prompt.question).toMatch(/^D26 : le plancher/)
  })
})

describe("parsePrompt : question à cases avec en-tête « Ask · Reste » et pied « enter to confirm »", () => {
  const screen = `  Ask · Reste

  │ Il reste des points ouverts. Lesquels dois-je traiter ?
    1. [ ] Outils de démo (Recommandé)
           UI-18 : rapide.
    2. [✔] Contraste des dégradés
           Revue des fonds.
    3. [✔] tu peux faire un vrai centre ?
  ❯    Submit

  ↑/↓ to navigate · enter to confirm · esc to cancel`
  it("expose le bouton de validation qui descend sur Submit puis Entrée", () => {
    const valeurObtenue = parsePrompt(screen)?.submit
    const valeurAttendue = ["Enter"]
    expect(valeurObtenue).toEqual(valeurAttendue)
  })
})

describe("parsePrompt : question à cases dont « Submit » est sous la saisie libre et pied « space to toggle »", () => {
  const screen = `  Ask · Écarts

  Quels écarts veux-tu combler dans le forum ?
  ❯ 1. [✔] Carte auteur enrichie (Recommended)
           Pour: effet visuel immédiat.
    2. [✔] Recherche dans le sujet
           Pour: utile.
    3. [ ] Type something else
       Submit

  ↑/↓ to navigate · space to toggle · esc to cancel`
  it("expose le bouton de validation", () => {
    const valeurObtenue = parsePrompt(screen)?.submit
    const valeurAttendue = ["Down", "Down", "Down", "Enter"]
    expect(valeurObtenue).toEqual(valeurAttendue)
  })
})

describe("parsePrompt : question sans en-tête", () => {
  const screen = [
    "❯ Mais fait le j'ai 180 000 choses a faire",
    "",
    "● Voici le même jeu de cinq releases passé dans les deux implémentations.",
    "",
    "  Release       Maquette",
    "  CD 16/44.1    Daft Punk - Discovery",
    "  WEB 24/96     Daft Punk - Discovery [FLAC 24-96]",
    "",
    "  Ce que chaque format garde ou perd",
    "  - Lisibilité : la maquette est nettement plus lisible.",
    "",
    "Après ce comparatif, quel format de titre d'album ?",
    "",
    "❯ 1. Garder le standard scène (Recommended)",
    "     Pour : respecte la charte.",
    "  2. Adopter le format de la maquette",
    "     Pour : titre lisible.",
    "  3. Type something else",
    "",
    "Enter to select · ↑/↓ to navigate · Esc to cancel",
  ].join("\n")
  it("garde le message de Claude, tableau compris, comme texte avant la carte", () => {
    const prompt = parsePrompt(screen)
    expect(prompt?.question).toBe(
      "Après ce comparatif, quel format de titre d'album ?"
    )
    expect(prompt?.contextIsMessage).toBe(true)
    expect(prompt?.context).toContain("Voici le même jeu de cinq releases")
    expect(prompt?.context).toContain("WEB 24/96")
    expect(prompt?.context).not.toContain("Mais fait le j'ai")
    expect(prompt?.context).not.toContain("Après ce comparatif")
  })
})
