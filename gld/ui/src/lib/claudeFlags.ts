// Les « Options ajoutées à claude » sont une chaîne de drapeaux séparés par des espaces ; le serveur (flagRe) n'accepte
// que --x, -x et --x=valeur, avec des valeurs limitées à ces caractères.
const FORBIDDEN_VALUE_CHARS = /[^A-Za-z0-9._:/-]/g

const isTokenOf = (token: string, flagName: string) =>
  token === flagName || token.startsWith(`${flagName}=`)

export function sanitizeFlagValue(rawValue: string): string {
  return rawValue.replace(FORBIDDEN_VALUE_CHARS, "")
}

export function readFlagValue(args: string, flagName: string): string {
  const flagToken = args
    .split(/\s+/)
    .find((token) => token.startsWith(`${flagName}=`))
  return flagToken ? flagToken.slice(flagName.length + 1) : ""
}

export function hasFlag(args: string, flagName: string): boolean {
  return args.split(/\s+/).some((token) => token === flagName)
}

function withoutFlags(args: string, flagNames: string[]): string[] {
  return args
    .split(/\s+/)
    .filter(
      (token) =>
        token && !flagNames.some((flagName) => isTokenOf(token, flagName))
    )
}

// Remplace --nom=valeur ; une valeur vide retire l'option.
export function setFlagValue(
  args: string,
  flagName: string,
  flagValue: string
): string {
  const remaining = withoutFlags(args, [flagName])
  const cleanValue = sanitizeFlagValue(flagValue)
  if (cleanValue) remaining.push(`${flagName}=${cleanValue}`)
  return remaining.join(" ")
}

// Pose un seul drapeau parmi un groupe exclusif (ex. --chrome / --no-chrome) ; null les retire tous.
export function setExclusiveFlag(
  args: string,
  groupFlagNames: string[],
  chosenFlagName: string | null
): string {
  const remaining = withoutFlags(args, groupFlagNames)
  if (chosenFlagName) remaining.push(chosenFlagName)
  return remaining.join(" ")
}
