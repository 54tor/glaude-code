import fc from "fast-check"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"
import type { Data, Group, Session } from "./api"
import { argAt, body } from "./commands"
import { describeKey } from "./configKeys"
import { ago, bucket, compact, size, tilde, tokTotal } from "./format"
import { modelKeyOf, withChoice } from "./models"
import { join, segs } from "./paths"
import { AUTO, buildView, cut, plural } from "./sessionsView"
import { buildTree, find, under } from "./tree"
import { href, parse } from "./route"
import {
  cmpFiles,
  home,
  movable,
  newKey,
  split,
  toMemory,
  toRules,
} from "@/components/memoryLib"

const sess = (id: string, title: string, mtime = 0, kb = 1): Session => ({
  id,
  dir: "-d",
  title,
  named: false,
  cwd: "",
  mtime,
  kb,
  tok: { in: 0, out: 0, cr: 0, cw: 0 },
})
const group = (project: string, ...sessions: Session[]): Group => ({
  project,
  missing: false,
  sessions,
})

describe("paths", () => {
  it("segs : sous le home, ailleurs, Windows (casse ignorée), inconnu", () => {
    expect(segs("/home/u", "/home/u")).toEqual(["~"])
    expect(segs("/home/u/a/b", "/home/u")).toEqual(["~", "a", "b"])
    expect(segs("/home/uu/a", "/home/u")).toEqual(["/", "home", "uu", "a"])
    expect(segs("/srv//x/", "/home/u")).toEqual(["/", "srv", "x"])
    expect(segs("c:\\Users\\U\\p", "C:\\Users\\u")).toEqual(["~", "p"])
    expect(segs("D:\\data", "C:\\Users\\u")).toEqual(["D:", "data"])
    expect(segs("relatif", "/home/u")).toEqual(["?", "relatif"])
  })
  it("segs ne renvoie jamais de segment vide, et tout chemin sous le home commence par ~", () => {
    const name = fc.stringMatching(/^[a-zA-Z0-9 ._-]{1,8}$/)
    fc.assert(
      fc.property(fc.array(name, { maxLength: 5 }), (parts) => {
        const texts = segs("/home/u/" + parts.join("/"), "/home/u")
        expect(texts[0]).toBe("~")
        expect(texts.every((input) => input !== "")).toBe(true)
      }),
      { seed: 1 }
    )
  })
  it("join", () => {
    expect(join("", "C:\\", "\\")).toBe("C:\\")
    expect(join("C:\\", "x", "\\")).toBe("C:\\x")
    expect(join("/a", "b", "/")).toBe("/a/b")
  })
})

describe("format", () => {
  const now = new Date(2026, 9, 22, 15, 0, 0)
  beforeEach(() => {
    vi.useFakeTimers()
    vi.setSystemTime(now)
  })
  afterEach(() => vi.useRealTimers())
  const t = now.getTime() / 1000

  it("ago", () => {
    expect(ago(t - 30)).toBe("à l'instant")
    expect(ago(t - 120)).toBe("il y a 2 minutes")
    expect(ago(t - 7200)).toBe("il y a 2 heures")
    expect(ago(t - 86400)).toBe("hier")
  })
  it("ago : le nombre affiché n'atteint jamais la taille de l'unité suivante", () => {
    expect(ago(t - 3570)).toBe("il y a 1 heure")
    expect(ago(t - 86399)).toBe("hier")
    fc.assert(
      fc.property(fc.integer({ min: 60, max: 400 * 86400 }), (size) => {
        const regExpExecArray = /il y a (\d+) (minute|heure|jour)/.exec(
          ago(t - size)
        )
        if (regExpExecArray)
          expect(Number(regExpExecArray[1])).toBeLessThan(
            { minute: 60, heure: 24, jour: 7 }[regExpExecArray[2]]!
          )
      }),
      { seed: 5, numRuns: 3000 }
    )
  })
  it("bucket : bornes des tranches", () => {
    const midnight = new Date(2026, 9, 22).getTime() / 1000
    expect(bucket(midnight)).toBe("Aujourd'hui")
    expect(bucket(midnight - 1)).toBe("Hier")
    expect(bucket(midnight - 86400)).toBe("Hier")
    expect(bucket(midnight - 86401)).toBe("Cette semaine")
    expect(bucket(midnight - 6 * 86400)).toBe("Cette semaine")
    expect(bucket(midnight - 29 * 86400)).toBe("Ce mois-ci")
    expect(bucket(midnight - 29 * 86400 - 1)).toBe("Plus ancien")
  })
  it("size, compact, tokTotal", () => {
    expect(size(1023)).toBe("1023 Ko")
    expect(size(1536)).toBe("1,5 Mo")
    expect(compact(999)).toBe("999")
    expect(compact(1500)).toBe("1,5 k")
    expect(compact(2_500_000)).toBe("2,5 M")
    expect(compact(999_949)).toBe("999,9 k")
    expect(compact(999_950)).toBe("1 M")
    expect(tokTotal({ in: 1, out: 2, cw: 3 })).toBe(6)
  })
  it("tilde", () => {
    expect(tilde("/home/u/x", "/home/u")).toBe("~/x")
    expect(tilde("/etc", "/home/u")).toBe("/etc")
  })
})

describe("tree", () => {
  it("regroupe sous ~, écrase les chaînes sans projet, retrouve et liste les sessions", () => {
    const localGroup = group("/home/u/Projets/a", sess("1", "un"))
    const anotherGroup = group("/home/u/Projets/a/sous/b", sess("2", "deux"))
    const extraGroup = group("/srv/c", sess("3", "trois"))
    const nodes = buildTree(
      [localGroup, anotherGroup, extraGroup].map((group) => ({
        g: group,
        ss: group.sessions,
      })),
      "/home/u"
    )
    // la racine « / » d'une chaîne écrasée n'est pas répétée : « srv/c », comme le fait buildTree
    expect(nodes.map((node) => node.name)).toEqual(["~/Projets/a", "srv/c"])
    const na = find(nodes, "~/Projets/a")!
    expect(na.g).toBe(localGroup)
    expect([...na.kids.keys()]).toEqual(["sous"])
    expect(find(nodes, "~/Projets/a/sous/b")!.g).toBe(anotherGroup)
    expect(under(na).map((record) => record.s.id)).toEqual(["1", "2"])
    expect(find(nodes, "absent")).toBeNull()
  })
})

describe("sessionsView", () => {
  const data = (groups: Group[]) => ({ groups }) as Data
  it("masque les revues automatiques, filtre par texte et résultat de recherche, trie par date", () => {
    const localGroup = group(
      "/p/Caddy",
      sess("1", "Déploie", 10, 2),
      sess("2", "Autre", 30),
      sess("3", AUTO[0] + " x", 20, 5),
      sess("4", "Rien", 5)
    )
    const record = buildView(data([localGroup]), "", null)
    expect(record.rows.map((record) => record.s.id)).toEqual(["2", "1", "4"])
    expect(record.autoItems).toEqual([{ dir: "-d", id: "3" }])
    expect(record.akb).toBe(5)
    expect(record.total).toBe(3)
    expect(
      buildView(data([localGroup]), "déploie", null).rows.map(
        (record) => record.s.id
      )
    ).toEqual(["1"])
    expect(buildView(data([localGroup]), "caddy", null).rows).toHaveLength(0) // le nom seul n'inclut pas le chemin du dossier
    expect(
      buildView(data([localGroup]), "caddy", null, true).rows
    ).toHaveLength(3)
    expect(
      buildView(
        data([localGroup]),
        "introuvable",
        new Map([["2", {} as never]]),
        true
      ).rows.map((record) => record.s.id)
    ).toEqual(["2"])
    expect(
      buildView(
        data([localGroup]),
        "introuvable",
        new Map([["2", {} as never]])
      ).rows
    ).toEqual([])
    expect(buildView(null, "", null).rows).toEqual([])
  })
  it("plural, cut", () => {
    expect(plural(1)).toBe("1 session")
    expect(plural(2, "fichier")).toBe("2 fichiers")
    expect(cut("abcdef", 3)).toBe("abc…")
    expect(cut("abc", 3)).toBe("abc")
  })
})

describe("memoryLib", () => {
  const callback = (name: string, kb: number, mtime: number) => ({
    key: "m/-p/" + name,
    name,
    kb,
    mtime,
    path: "",
    tokens: 0,
  })
  it("tri par nom (numérique), taille et date, nom en départage", () => {
    const fs = [
      callback("b10", 1, 3),
      callback("b2", 1, 1),
      callback("a", 2, 2),
    ]
    expect(
      [...fs].sort(cmpFiles("name", "asc")).map((record) => record.name)
    ).toEqual(["a", "b2", "b10"])
    expect(
      [...fs].sort(cmpFiles("size", "desc")).map((record) => record.name)
    ).toEqual(["a", "b10", "b2"])
    expect(
      [...fs].sort(cmpFiles("date", "desc")).map((record) => record.name)
    ).toEqual(["b10", "a", "b2"])
  })
  it("split du front matter", () => {
    expect(split("---\nname: x\n---\ncorps")).toEqual(["name: x", "corps"])
    expect(split("sans en-tête")).toEqual(["", "sans en-tête"])
  })
  it("destinations selon la clé", () => {
    expect([
      movable("m/-p/x.md"),
      movable("g/rules/x.md"),
      movable("r/-p/x.md"),
      movable("g/CLAUDE.md"),
    ]).toEqual([true, true, true, false])
    expect([
      home("m/-p/x.md"),
      home("r/-q/x.md"),
      home("g/rules/x.md"),
    ]).toEqual(["-p", "-q", "global"])
    expect([
      toRules("r/-p/x"),
      toRules("m/-p/x"),
      toMemory("r/-p/x"),
      toMemory("g/rules/x"),
    ]).toEqual([true, false, false, true])
  })
  it("newKey : nom simplifié, sans écraser un fichier existant", () => {
    const all = [callback("revue-ete.md", 1, 1)].map((record) => ({
      ...record,
      key: "m/-p/revue-ete.md",
    }))
    expect(newKey(all, "-p", "---\nname: Revue été\n---\n")).toBe(
      "m/-p/revue-ete-2.md"
    )
    expect(newKey([], "global", "# Mon Titre !\n")).toBe("g/rules/mon-titre.md")
    expect(newKey([], "r:-q", "!!!")).toBe("r/-q/entree.md")
  })
  it("newKey ne produit que des clés sûres", () => {
    fc.assert(
      fc.property(fc.string(), (t) => {
        expect(newKey([], "-p", "name: " + t)).toMatch(
          /^m\/-p\/[a-z0-9-]+\.md$/
        )
      }),
      { seed: 3 }
    )
  })
})

describe("divers", () => {
  it("withChoice, commandes, clés de réglages", () => {
    expect(withChoice("--x", { model: "opus", effort: "" })).toBe(
      "--x --model=opus"
    )
    expect(withChoice("", { model: "", effort: "max" })).toBe("--effort=max")
    expect(
      withChoice("--x", { model: "", effort: "", agent: "reviewer" })
    ).toBe("--x --agent=reviewer")
    expect(withChoice("", { model: "", effort: "", agent: "a b;c" })).toBe(
      "--agent=abc"
    )
    expect(body("---\ndescription: d\n---\n\n Fais $ARGUMENTS \n")).toBe(
      "Fais $ARGUMENTS"
    )
    expect(argAt("a $1 b $ARGUMENTS", 4)).toEqual({ at: 7, len: 10 })
    expect(argAt("rien")).toBeNull()
    expect(describeKey("env.FOO")).toContain("FOO")
    expect(describeKey("enabledPlugins.a@b")).toContain("a@b")
    expect(describeKey("permissions.allow[]")).toContain("autorisée")
    expect(describeKey("worktree.x")).toContain("worktree")
    expect(describeKey("inconnu.x")).toBeUndefined()
  })
})

describe("dossiers sans session", () => {
  const data = {
    groups: [
      { project: "/a/vide", missing: false, sessions: [] },
      {
        project: "/a/plein",
        missing: false,
        sessions: [
          {
            id: "s",
            title: "t",
            mtime: 1,
            kb: 1,
            dir: "d",
            cwd: "/a/plein",
            named: false,
            tok: {},
          },
        ],
      },
    ],
  } as never
  it("un dossier enregistré reste dans l'arbre, la recherche l'écarte", () => {
    expect(
      buildView(data, "", null).entries.map((entry) => entry.g.project)
    ).toEqual(["/a/vide", "/a/plein"])
    expect(
      buildView(data, "plein", null, true).entries.map(
        (entry) => entry.g.project
      )
    ).toEqual(["/a/plein"])
  })
})

import { rehypeNoBreak } from "./noBreak"
describe("tirets insécables", () => {
  it("les mots courts à tirets restent d'un bloc, les longs et le code non", () => {
    const tree = {
      type: "root",
      children: [
        {
          type: "element",
          tagName: "p",
          children: [
            {
              type: "text",
              value:
                "voir UI-01 et un-identifiant-vraiment-beaucoup-trop-long fin",
            },
          ],
        },
        {
          type: "element",
          tagName: "code",
          children: [{ type: "text", value: "a-b" }],
        },
      ],
    }
    rehypeNoBreak()(tree)
    const records = tree.children[0].children as {
      type: string
      value?: string
      tagName?: string
    }[]
    expect(records.map((record) => record.value ?? record.tagName)).toEqual([
      "voir ",
      "span",
      " et un-identifiant-vraiment-beaucoup-trop-long fin",
    ])
    expect(tree.children[1].children[0].type).toBe("text")
  })
})

describe("routes plugins et sauvegarde", () => {
  it("parse et href sont inverses", () => {
    expect(parse("/plugins")).toEqual({ kind: "extensions" })
    expect(href({ kind: "extensions" })).toBe("/extensions")
    expect(parse("/extensions/skills")).toEqual({
      kind: "extensions",
      tab: "skills",
    })
    expect(href({ kind: "extensions", tab: "skills" })).toBe(
      "/extensions/skills"
    )
    expect(href({ kind: "extensions", tab: "plugins" })).toBe("/extensions")
    expect(parse("/sauvegarde")).toEqual({ kind: "config", tab: "export" })
  })
})

describe("parseBtw", () => {
  it("extrait la réponse de la surcouche", async () => {
    const { parseBtw } = await import("./prompt")
    const scr =
      "x\n    /btw ma question\n\n      Une réponse\n      - point\n\n    ↑/↓ to scroll · c to copy · f to fork · Esc to close\n"
    expect(parseBtw(scr)).toEqual({
      question: "ma question",
      answer: "Une réponse\n- point",
    })
    expect(parseBtw("❯ \n")).toBeNull()
  })
})

describe("modelKeyOf", () => {
  it("retourneLaVersionPreciseDeLaSessionPlutotQueLaFamille", () => {
    const valeurObtenue = modelKeyOf("claude-opus-4-1-20250805")
    expect(valeurObtenue).toBe("claude-opus-4-1")
  })

  it("retourneLAliasQuandLaVersionNEstPasListee", () => {
    const valeurObtenue = modelKeyOf("claude-opus-5-5")
    expect(valeurObtenue).toBe("opus")
  })
})
